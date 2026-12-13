package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/BeeTimeClock/BeeTimeClock-Server/auth"
	"github.com/BeeTimeClock/BeeTimeClock-Server/core"
	"github.com/BeeTimeClock/BeeTimeClock-Server/database"
	"github.com/BeeTimeClock/BeeTimeClock-Server/handler"
	"github.com/BeeTimeClock/BeeTimeClock-Server/microsoft"
	"github.com/BeeTimeClock/BeeTimeClock-Server/middleware"
	"github.com/BeeTimeClock/BeeTimeClock-Server/migrations"
	"github.com/BeeTimeClock/BeeTimeClock-Server/model"
	"github.com/BeeTimeClock/BeeTimeClock-Server/repository"
	"github.com/BeeTimeClock/BeeTimeClock-Server/worker"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

var (
	GitCommit    string
	IsUiEmbedded bool
)

const (
	MIGRATION_HOMEOFFICE_GOING        = "HOMEOFFICE_GOING"
	MIGRATION_EXTERNAL_CALENDAR       = "EXTERNAL_CALENDAR"
	MIGRATION_EXTERNAL_CALENDAR_MULTI = "EXTERNAL_CALENDAR_MULTI"
	MIGRATION_ABSENCE_APPROVAL        = "ABSENCE_APPROVAL"
)

func main() {
	env := core.NewEnvironment()

	db := database.NewDatabaseManager("beetc")
	env.DatabaseManager = db

	userRepo := repository.NewUser(env)
	err := userRepo.Migrate()
	if err != nil {
		panic(err)
	}

	teamRepo := repository.NewTeam(env)
	err = teamRepo.Migrate()
	if err != nil {
		panic(err)
	}

	timestampRepo := repository.NewTimestamp(env)
	err = timestampRepo.Migrate()
	if err != nil {
		panic(err)
	}

	fuelRepo := repository.NewFuel(env)
	err = fuelRepo.Migrate()
	if err != nil {
		panic(err)
	}

	absenceRepo := repository.NewAbsence(env)
	err = absenceRepo.Migrate()
	if err != nil {
		panic(err)
	}

	migrationRepo := repository.NewMigration(env)
	err = migrationRepo.Migrate()
	if err != nil {
		panic(err)
	}

	settingsRepo := repository.NewSettings(env)
	err = settingsRepo.Migrate()
	if err != nil {
		panic(err)
	}

	externalWorkRepo := repository.NewExternalWork(env)
	err = externalWorkRepo.Migrate()
	if err != nil {
		panic(err)
	}

	overtimeRepo := repository.NewOvertime(env)
	err = overtimeRepo.Migrate()
	if err != nil {
		panic(err)
	}

	holidayRepo := repository.NewHoliday(env)
	err = holidayRepo.Migrate()
	if err != nil {
		panic(err)
	}

	workTimeModelRepo := repository.NewWorkTimeModel(env)
	err = workTimeModelRepo.Migrate()
	if err != nil {
		panic(err)
	}

	terminalRepo := repository.NewTerminal(env)
	err = terminalRepo.Migrate()
	if err != nil {
		panic(err)
	}

	timestampWorker := worker.NewTimestamp(env, userRepo, externalWorkRepo, timestampRepo, holidayRepo, absenceRepo)
	overtimeWorker := worker.NewOvertime(env, userRepo, externalWorkRepo, timestampRepo, holidayRepo, overtimeRepo, timestampWorker, absenceRepo)

	userHandler := handler.NewUser(env, userRepo, teamRepo)
	timestampHandler := handler.NewTimestamp(env, userRepo, timestampRepo, absenceRepo, settingsRepo, holidayRepo, timestampWorker, teamRepo)
	fuelHandler := handler.NewFuel(env, userRepo, fuelRepo)
	absenceHandler := handler.NewAbsence(env, userRepo, absenceRepo, teamRepo, holidayRepo)
	migrationHandler := handler.NewMigration(env, migrationRepo)
	administrationHandler := handler.NewAdministration(env, settingsRepo, absenceRepo, holidayRepo)
	externalWorkHandler := handler.NewExternalWork(env, userRepo, externalWorkRepo, holidayRepo)
	overtimeHandler := handler.NewOvertime(env, userRepo, overtimeRepo, overtimeWorker, teamRepo)
	holidayHandler := handler.NewHoliday(env, holidayRepo)
	workTimeModelHandler := handler.NewWorkTimeModel(env, userRepo, workTimeModelRepo)
	terminalHandler := handler.NewTerminal(env, userRepo, terminalRepo, timestampRepo)
	exportHandler := handler.NewExport(env, userRepo, teamRepo, absenceRepo, overtimeRepo, holidayRepo)

	authProvider := auth.NewAuthProvider(env, userRepo, terminalRepo)

	go importHolidays(holidayRepo)
	go overtimeWorker.CalculateMissingMonths()

	_, err = migrationRepo.MigrationFindByTitle(MIGRATION_HOMEOFFICE_GOING)
	homeofficeGoingMigrationExists := true
	if err != nil {
		if err == repository.ErrMigrationNotFound {
			homeofficeGoingMigrationExists = false
		} else {
			panic(err)
		}
	}

	if !homeofficeGoingMigrationExists {
		log.Println("Migration: HOMEOFFICE_GOING started")
		timestamps, err := timestampRepo.FindAll()
		if err != nil {
			panic(err)
		}

		for _, timestamp := range timestamps {
			timestamp.IsHomeofficeGoing = timestamp.IsHomeoffice
			err = timestampRepo.Update(&timestamp)

			if err != nil {
				homeofficeGoingMigration := model.Migration{
					Title:      MIGRATION_HOMEOFFICE_GOING,
					Result:     err.Error(),
					FinishedAt: time.Now(),
					Success:    true,
				}
				migrationRepo.MigrationInsert(&homeofficeGoingMigration)

				panic(err)
			}
		}

		homeofficeGoingMigration := model.Migration{
			Title:      MIGRATION_HOMEOFFICE_GOING,
			Result:     fmt.Sprintf("%d timestamps were migrated", len(timestamps)),
			FinishedAt: time.Now(),
			Success:    true,
		}
		migrationRepo.MigrationInsert(&homeofficeGoingMigration)
		log.Println("Migration: HOMEOFFICE_GOING finished")
	} else {
		log.Println("Migration: HOMEOFFICE_GOING already finished")
	}

	err = migrateExternalCalendar(migrationRepo, absenceRepo)
	if err != nil {
		panic(err)
	}

	err = migrateExternalCalendarMulti(migrationRepo, absenceRepo)
	if err != nil {
		panic(err)
	}

	err = migrateAbsenceApproval(migrationRepo, absenceRepo)
	if err != nil {
		panic(err)
	}

	err = migrations.MigrateAbsenceNettoDays(migrationRepo, absenceRepo, holidayRepo)
	if err != nil {
		panic(err)
	}

	err = migrations.MigrateTimestampCorrectionApproval(migrationRepo, timestampRepo)
	if err != nil {
		panic(err)
	}

	r := gin.Default()
	r.Use(middleware.AcceptCors)

	r.NoRoute(func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, "/api/") {
			c.Next()
			return
		}

		if IsUiEmbedded {
			c.Redirect(http.StatusTemporaryRedirect, "/ui/")
		}
	})

	if IsUiEmbedded {
		uiFSSub, _ := fs.Sub(uiFS, "ui/dist/spa")
		r.StaticFS("/ui/", &uiWrapper{FileSystem: http.FS(uiFSSub)})
	}

	v1 := r.Group("api/v1")
	{
		v1.GET("logo", administrationHandler.GetLogo)
		v1.GET("auth", authProvider.Auth)
		v1.GET("auth/providers", authProvider.AuthProviders)
		v1.GET("auth/microsoft", authProvider.MicrosoftAuthSettings)

		v1.GET("status", func(c *gin.Context) {
			commit := GitCommit
			if commit == "" {
				commit = "dirty"
			}

			c.JSON(http.StatusOK, model.NewSuccessResponse(gin.H{
				"Commit": commit,
			}))
		})

		terminal := v1.Group("terminal")
		{
			terminal.Use(authProvider.TerminalAuthRequired)
			{

				terminal.POST("checkin", terminalHandler.TerminalCheckin)
				terminal.POST("checkout", terminalHandler.TerminalCheckout)
			}
		}

		v1.Use(authProvider.AuthRequired)
		{
			administration := v1.Group("administration")
			{
				administration.Use(auth.AdministratorAccessRequired)
				administrationTeam := administration.Group("team")
				{
					administrationTeam.GET("", userHandler.AdministrationTeamGetAll)
					administrationTeam.POST("", userHandler.AdministrationTeamCreate)
					administrationTeam.PUT(":teamID", userHandler.AdministrationTeamUpdate)
					administrationTeam.GET(":teamID", userHandler.AdministrationTeamGetByID)
					administrationTeam.DELETE(":teamID", userHandler.AdministrationTeamDelete)
					administrationTeam.GET(":teamID/member", userHandler.AdministrationTeamMemberGetByTeamID)
					administrationTeam.POST(":teamID/member", userHandler.AdministrationTeamMemberCreate)
					administrationTeam.DELETE(":teamID/member/:teamMemberID", userHandler.AdministrationTeamMemberDelete)
				}
				administrationUser := administration.Group("user")
				{
					administrationUser.GET("", userHandler.AdministrationUserGetAll)
					administrationUser.POST("", userHandler.AdministrationUserCreate)
					administrationUser.PUT(":userID", userHandler.AdministrationUserUpdate)
					administrationUser.GET(":userID", userHandler.AdministrationUserGetByUserID)
					administrationUser.DELETE(":userID", userHandler.AdministrationUserDelete)

					administrationUser.GET(":userID/absence/year/:year/summary", absenceHandler.AbsenceQueryUserSummaryYear)
					administrationUser.GET(":userID/absence/year/:year", absenceHandler.AbsenceQueryUserYear)
					administrationUser.GET(":userID/absence/years", absenceHandler.AbsenceQueryUserYears)

					administrationUser.GET(":userID/timestamp/year/:year/month/:month/grouped", timestampHandler.TimestampUserQueryMonthGrouped)
					administrationUser.GET(":userID/timestamp/year/:year/month/:month/overtime", timestampHandler.TimestampUserQueryMonthOvertime)
					administrationUser.GET(":userID/timestamp/months", timestampHandler.TimestampUserQueryMonths)
					administrationUser.DELETE(":userID/timestamp/:timestampID", timestampHandler.TimestampUserDelete)

					administrationUser.GET(":userID/overtime", overtimeHandler.OvertimeUserGetAll)
					administrationUser.GET(":userID/overtime/total", overtimeHandler.OvertimeUserTotal)
					administrationUser.POST(":userID/overtime/action/calculate/:year/:month", overtimeHandler.OvertimeUserCalculateMonth)

					administrationUser.GET(":userID/query/missing", timestampHandler.TimestampUserMissingEntries)

					administrationUser.GET(":userID/worktime", workTimeModelHandler.AdministrationUserWorktimeGet)
					administrationUser.POST(":userID/worktime", workTimeModelHandler.AdministrationUserWorktimeCreate)
					administrationUser.PUT(":userID/worktime/:userWorktimeID", workTimeModelHandler.AdministrationUserWorktimeUpdate)
					administrationUser.DELETE(":userID/worktime/:userWorktimeID", workTimeModelHandler.AdministrationUserWorktimeDelete)

					administrationUser.GET(":userID/token", terminalHandler.AdministrationUserList)
					administrationUser.POST(":userID/token", terminalHandler.AdministrationUserCreate)
					administrationUser.DELETE(":userID/token/:tokenId", terminalHandler.AdministrationUserTokenDelete)
				}
				administrationAbsence := administration.Group("absence")
				{
					administrationAbsence.POST("recalculate", absenceHandler.AbsenceRecalculate)
					administrationAbsence.GET("reasons", absenceHandler.AbsenceReasonsGetAll)
					administrationAbsence.POST("reasons", absenceHandler.AdministrationAbsenceReasonCreate)
					administrationAbsence.PUT("reasons/:absenceReasonID", absenceHandler.AdministrationAbsenceReasonUpdate)
					administrationAbsence.DELETE("reasons/:absenceReasonID", absenceHandler.AdministrationAbsenceReasonDelete)
				}

				administrationExternalWork := administration.Group("external_work")
				{
					administrationExternalWork.GET("compensation", externalWorkHandler.AdministrationExternalWorkCompensationGetAll)
					administrationExternalWork.POST("compensation", externalWorkHandler.AdministrationExternalWorkCompensationCreate)
					administrationExternalWork.PUT("compensation/:externalWorkCompensationId", externalWorkHandler.AdministrationExternalWorkCompensationUpdate)
				}

				administrationMigrations := administration.Group("migration")
				{
					administrationMigrations.GET("", migrationHandler.AdministrationMigrationGetAll)
				}
				administrationSettings := administration.Group("settings")
				{
					administrationSettings.GET("", administrationHandler.AdministrationGetSettings)
					administrationSettings.PUT("", administrationHandler.AdministrationUpdateSettings)
					administrationSettings.POST("logo", administrationHandler.AdministrationUploadLogo)
				}
				administrationNotify := administration.Group("notify")
				{
					administrationNotify.POST("absence/week", administrationHandler.AdministrationNotifyAbsenceWeek)
				}

				administrationHolidays := administration.Group("holidays")
				{
					administrationHolidays.GET("custom", administrationHandler.AdministrationGetHolidaysCustom)
					administrationHolidays.POST("custom", administrationHandler.AdministrationCreateHolidaysCustom)
					administrationHolidays.DELETE("custom/:id", administrationHandler.AdministrationDeleteHolidaysCustom)
				}

				administrationWorktime := administration.Group("worktime")
				{
					administrationWorktime.GET("", workTimeModelHandler.AdministrationWorkTimeModelGet)
					administrationWorktime.POST("", workTimeModelHandler.AdministrationWorkTimeModelCreate)
					administrationWorktime.PUT(":workTimeModelID", workTimeModelHandler.AdministrationWorkTimeModelUpdate)
				}

				administrationExport := administration.Group("export")
				{
					administrationExport.GET("overview/year/:year", exportHandler.AdministrationExportYearOverview)
				}

				administrationTerminal := administration.Group("terminal")
				{
					administrationTerminal.GET("", terminalHandler.AdministrationTerminalList)
					administrationTerminal.POST("", terminalHandler.AdministrationTerminalCreate)

					administrationTerminal.GET(":terminalId", terminalHandler.AdministrationTerminalGet)
					administrationTerminal.DELETE(":terminalId", terminalHandler.AdministrationTerminalDelete)
					administrationTerminal.POST(":terminalId/regenerate", terminalHandler.AdministrationTerminalRegenerate)
				}
			}

			timestamp := v1.Group("timestamp")
			{
				timestamp.GET("", timestampHandler.TimestampGetAll)
				timestamp.GET("query/last", timestampHandler.TimestampQueryLast)
				timestamp.GET("query/suspicious", timestampHandler.TimestampQuerySuspicious)
				timestamp.GET("query/suspicious/count", timestampHandler.TimestampQuerySuspiciousCount)
				timestamp.GET("query/missing", timestampHandler.TimestampMissingEntries)
				timestamp.GET("query/missing/count", timestampHandler.TimestampMissingEntriesCount)
				timestamp.GET("query/current_month/grouped", timestampHandler.TimestampCurrentUserQueryCurrentMonthGrouped)
				timestamp.GET("query/current_month/overtime", timestampHandler.TimestampCurrentUserQueryCurrentMonthOvertime)
				timestamp.GET("query/year/:year/month/:month/grouped", timestampHandler.TimestampQueryMonthGrouped)
				timestamp.GET("query/year/:year/month/:month/overtime", timestampHandler.TimestampQueryMonthOvertime)
				timestamp.GET("query/year/:year/month/:month/missing", timestampHandler.TimestampMissingEntriesMonth)
				timestamp.GET("query/timestamp/months", timestampHandler.TimestampQueryMonths)
				timestamp.GET("query/me/correction/open", timestampHandler.TimestampCorrectionCurrentUserOpen)
				timestamp.POST("action/checkin", timestampHandler.TimestampActionCheckIn)
				timestamp.POST("action/checkout", timestampHandler.TimestampActionCheckOut)
				timestamp.POST(":timestampID/correction", timestampHandler.TimestampCorrectionCreate)
				timestamp.POST(":timestampID/overtime", timestampHandler.TimestampOvertimeSet)
				timestamp.POST("", timestampHandler.TimestampCreate)
			}

			overtime := v1.Group("overtime")
			{
				overtime.GET("", overtimeHandler.OvertimeCurrentUserGetAll)
				overtime.GET("total", overtimeHandler.OvertimeCurrentUserTotal)
				overtime.POST("action/calculate/:year/:month", overtimeHandler.OvertimeCurrentUserCalculateMonth)
			}

			fuel := v1.Group("fuel")
			{
				fuel.GET("", fuelHandler.FuelGetAll)
				fuel.GET(":fuelID", fuelHandler.FuelGet)
				fuel.PUT(":fuelID", fuelHandler.FuelUpdate)
				fuel.POST("action/prepare", fuelHandler.FuelActionPrepare)
			}

			absence := v1.Group("absence")
			{
				absence.GET("", absenceHandler.AbsenceGetAll)
				absence.POST("", absenceHandler.AbsenceCreate)
				absence.DELETE(":id", absenceHandler.AbsenceDelete)
				absence.GET("query/me/summary", absenceHandler.AbsenceQueryCurrentUserSummary)
				absence.GET("query/me/open", absenceHandler.AbsenceGetAllOpen)
				absence.GET("query/users/summary", absenceHandler.AbsenceQueryUsersSummary)
				absence.GET("query/users/summary/current_year", absenceHandler.AbsenceQueryUsersSummaryCurrentYear)
				absence.GET("query/users/summary/current_week", absenceHandler.AbsenceQueryUsersSummaryCurrentWeek)
				absence.GET("reasons", absenceHandler.AbsenceReasonsGetAll)
			}

			externalWork := v1.Group("external_work")
			{
				externalWork.GET("compensation", externalWorkHandler.ExternalWorkCompensationGetAll)
				externalWork.GET("", externalWorkHandler.ExternalWorkGetAll)
				externalWork.POST("", externalWorkHandler.ExternalWorkCreate)
				externalWork.GET("invoiced", externalWorkHandler.ExternalWorkGetInvoiced)
				externalWork.GET("action/export/pdf", externalWorkHandler.ExternalWorkExportPdf)
				externalWork.GET("action/export/pdf/:invoiceIdentifier", externalWorkHandler.ExternalWorkDownloadPdf)

				externalWorkDetail := externalWork.Group(":externalWorkId")
				{
					externalWorkDetail.GET("", externalWorkHandler.ExternalWorkGetById)
					externalWorkDetail.DELETE("", externalWorkHandler.ExternalWorkDelete)
					externalWorkDetail.POST("expanse", externalWorkHandler.ExternalWorkExpanseCreate)
					externalWorkDetail.PUT("expanse/:externalWorkExpanseId", externalWorkHandler.ExternalWorkExpanseUpdate)
					externalWorkDetail.POST("action/submit", externalWorkHandler.ExternalWorkSubmit)
				}
			}

			team := v1.Group("team")
			{
				team.GET("", userHandler.CurrentUserTeams)
				team.GET(":teamID/user/:userID", userHandler.TeamUserById)
				team.POST(":teamID/user/:userID/absence", absenceHandler.TeamUserAbsenceCreate)

				team.GET(":teamID/user/:userID/timestamp/months", timestampHandler.TeamUserTimestampQueryMonths)
				team.DELETE(":teamID/user/:userID/timestamp/:timestampID", timestampHandler.TeamUserTimestampDelete)
				team.GET(":teamID/user/:userID/timestamp/year/:year/month/:month/grouped", timestampHandler.TimestampUserQueryMonthGrouped)
				team.GET(":teamID/user/:userID/timestamp/year/:year/month/:month/overtime", timestampHandler.TimestampUserQueryMonthOvertime)

				team.GET(":teamID/absence/query/users/summary", absenceHandler.AbsenceQueryTeamUsersSummary)
				team.GET(":teamID/absence/open", absenceHandler.AbsenceTeamOpen)
				team.POST(":teamID/absence/:absenceID/sign", absenceHandler.AbsenceSign)

				team.GET(":teamID/timestamp/correction/open", timestampHandler.TimestampCorrectionTeamOpen)
				team.POST(":teamID/timestamp/correction/:timestampCorrectionId/sign", timestampHandler.TimestampCorrectionSign)

				team.GET(":teamID/export/overview/year/:year", exportHandler.TeamExportYearOverview)

				team.GET(":teamID/user/:userID/overtime", overtimeHandler.TeamUserOvertimeGetAll)
				team.GET(":teamID/user/:userID/overtime/total", overtimeHandler.TeamUserOvertimeTotal)
				team.POST(":teamID/user/:userID/overtime/action/calculate/:year/:month", overtimeHandler.TeamUserOvertimeCalculateMonth)
			}

			user := v1.Group("user")
			{
				user.GET("me", userHandler.CurrentUserGet)
				user.PUT("me", userHandler.CurrentUserUpdate)
				user.GET("me/apikey", userHandler.CurrentUserApikeyGet)
				user.POST("me/apikey", userHandler.CurrentUserApikeyCreate)
			}

			holiday := v1.Group("holidays")
			{
				holiday.GET("year/:year", holidayHandler.HolidayYearGet)
			}
		}

	}

	notify(env, absenceRepo)
	retryFailedCalendarEntries(absenceRepo)

	r.Run()
}

func migrateAbsenceApproval(migrationRepo *repository.Migration, absenceRepo *repository.Absence) error {
	_, err := migrationRepo.MigrationFindByTitle(MIGRATION_ABSENCE_APPROVAL)
	migrationExists := true

	if err != nil {
		if err == repository.ErrMigrationNotFound {
			migrationExists = false
		} else {
			return err
		}
	}

	if migrationExists {
		log.Println("Migration: MIGRATION_ABSENCE_APPROVAL already finished")
		return nil
	}

	log.Println("Migration: MIGRATION_ABSENCE_APPROVAL started")
	absences, err := absenceRepo.FindAll(true)
	if err != nil {
		panic(err)
	}

	for _, absence := range absences {
		if absence.SignedUserID == nil && absence.AbsenceFrom.Before(time.Now()) {
			absence.Sign(absence.User, model.SIGNED_STATUS_ACCEPTED, nil)
			err = absenceRepo.Update(&absence)
			if err != nil {
				panic(err)
			}
		}
	}

	migration := model.Migration{
		Title:      MIGRATION_ABSENCE_APPROVAL,
		Result:     "absences migrated",
		FinishedAt: time.Now(),
		Success:    true,
	}
	migrationRepo.MigrationInsert(&migration)

	log.Println("Migration: MIGRATION_ABSENCE_APPROVAL finished")
	return nil
}

func migrateExternalCalendarMulti(migrationRepo *repository.Migration, absenceRepo *repository.Absence) error {
	_, err := migrationRepo.MigrationFindByTitle(MIGRATION_EXTERNAL_CALENDAR_MULTI)
	migrationExists := true

	if err != nil {
		if err == repository.ErrMigrationNotFound {
			migrationExists = false
		} else {
			return err
		}
	}

	if migrationExists {
		log.Println("Migration: MIGRATION_EXTERNAL_CALENDAR_MULTI already finished")
		return nil
	}

	log.Println("Migration: MIGRATION_EXTERNAL_CALENDAR_MULTI started")
	absences, err := absenceRepo.FindAll(true)
	if err != nil {
		panic(err)
	}

	for _, absence := range absences {
		if absence.ExternalEventID == "" {
			continue
		}

		eventExists := false
		for _, event := range absence.ExternalEvents {
			if event.ExternalEventID == absence.ExternalEventID {
				eventExists = true
				break
			}
		}

		if eventExists {
			continue
		}

		absenceExternalEvent := model.AbsenceExternalEvent{
			Absence:               absence,
			ExternalEventProvider: absence.ExternalEventProvider,

			ExternalEventID: absence.ExternalEventID,
		}

		err = absenceRepo.AbsenceExternalEventInsert(&absenceExternalEvent)
		if err != nil {
			migration := model.Migration{
				Title:      MIGRATION_EXTERNAL_CALENDAR_MULTI,
				Result:     err.Error(),
				FinishedAt: time.Now(),
				Success:    false,
			}
			migrationRepo.MigrationInsert(&migration)

			return err
		}

		absence.ExternalEventID = "<migrated>"
		absence.ExternalEventProvider = ""

		err = absenceRepo.Update(&absence)
		if err != nil {
			migration := model.Migration{
				Title:      MIGRATION_EXTERNAL_CALENDAR_MULTI,
				Result:     err.Error(),
				FinishedAt: time.Now(),
				Success:    false,
			}
			migrationRepo.MigrationInsert(&migration)

			return err
		}
	}

	migration := model.Migration{
		Title:      MIGRATION_EXTERNAL_CALENDAR_MULTI,
		Result:     "events migrated",
		FinishedAt: time.Now(),
		Success:    true,
	}
	migrationRepo.MigrationInsert(&migration)

	log.Println("Migration: MIGRATION_EXTERNAL_CALENDAR_MULTI finished")
	return nil
}

func migrateExternalCalendar(migrationRepo *repository.Migration, absenceRepo *repository.Absence) error {
	if !microsoft.IsMicrosoftConnected() {
		log.Println("Migration: MIGRATION_EXTERNAL_CALENDAR skipped (no microsoft connection)")
		return nil
	}

	_, err := migrationRepo.MigrationFindByTitle(MIGRATION_EXTERNAL_CALENDAR)
	migrationExists := true

	if err != nil {
		if err == repository.ErrMigrationNotFound {
			migrationExists = false
		} else {
			return err
		}
	}

	if migrationExists {
		log.Println("Migration: MIGRATION_EXTERNAL_CALENDAR already finished")
		return nil
	}

	log.Println("Migration: MIGRATION_EXTERNAL_CALENDAR started")
	absences, err := absenceRepo.FindAll(true)
	if err != nil {
		panic(err)
	}

	for _, absence := range absences {
		if absence.AbsenceFrom.Year() < 2025 {
			continue
		}

		if absence.ExternalEventID != "" {
			continue
		}

		if absence.Identifier == uuid.Nil {
			absence.Identifier = uuid.New()
			absenceRepo.Update(&absence)
		}

		eventId, err := microsoft.CreateCalendarEntryFromAbsence(absence.User.Username, &absence)
		if err != nil {
			return err
		}

		absence.ExternalEventID = eventId
		absence.ExternalEventProvider = model.EXTERNAL_EVENT_PROVIDER_MICROSOFT

		err = absenceRepo.Update(&absence)
		if err != nil {
			migration := model.Migration{
				Title:      MIGRATION_EXTERNAL_CALENDAR,
				Result:     err.Error(),
				FinishedAt: time.Now(),
				Success:    false,
			}
			migrationRepo.MigrationInsert(&migration)

			return err
		}
	}
	migration := model.Migration{
		Title:      MIGRATION_EXTERNAL_CALENDAR,
		Result:     "events migrated",
		FinishedAt: time.Now(),
		Success:    true,
	}
	migrationRepo.MigrationInsert(&migration)

	log.Println("Migration: MIGRATION_EXTERNAL_CALENDAR finished")

	return nil
}

func importHolidays(holiday *repository.Holiday) {
	importHolidaysCurrentYear(holiday)
	importHolidaysNextYear(holiday)

	for range time.Tick(time.Hour * 24) {
		importHolidaysCurrentYear(holiday)
		importHolidaysNextYear(holiday)
	}
}

func importHolidaysCurrentYear(holiday *repository.Holiday) {
	year := time.Now().Year()

	log.Printf("Holiday Import: %d", year)
	err := importHolidaysByYear(holiday, year)
	if err != nil {
		log.Println(err)
	}
}

func importHolidaysNextYear(holiday *repository.Holiday) {
	year := time.Now().Year() + 1

	log.Printf("Holiday Import: %d", year)
	err := importHolidaysByYear(holiday, year)
	if err != nil {
		log.Println(err)
	}
}

func importHolidaysByYear(holiday *repository.Holiday, year int) error {
	holidays, err := holiday.HolidayFindByYear(year)
	if err != nil {
		panic(err)
	}
	if len(holidays) > 0 {
		return nil
	}

	request, err := http.NewRequest(http.MethodGet, fmt.Sprintf("https://feiertage-api.de/api/?jahr=%d&nur_land=NI", year), nil)
	if err != nil {
		return err
	}

	request.Header.Set("Content-Type", "application/json; charset=UTF-8")

	client := &http.Client{}
	response, err := client.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()

	result := make(map[string]model.HolidayImport)

	body, _ := io.ReadAll(response.Body)

	err = json.Unmarshal(body, &result)
	if err != nil {
		return err
	}

	for name, info := range result {
		date, err := info.GetDate()
		if err != nil {
			return err
		}

		exists, err := holiday.HolidayIsByDate(date)
		if err != nil {
			return err
		}

		if !exists {
			err = holiday.HolidayInsert(&model.Holiday{
				Name: name,
				Date: date,
			})
			if err != nil {
				return err
			}
		}
	}

	customHolidays, err := holiday.HolidayCustomFindAll()
	if err != nil {
		return err
	}

	for _, custom := range customHolidays {
		var newDate *time.Time
		if custom.Date != nil && custom.Date.Year() == year {
			newDate = custom.Date
		}

		if custom.Day != nil && custom.Month != nil {
			month := time.Month(*custom.Month)
			generatedDate := time.Date(year, month, *custom.Day, 0, 0, 0, 0, time.Local)
			newDate = &generatedDate
		}

		if newDate == nil {
			continue
		}

		exists, err := holiday.HolidayIsByDate(*newDate)
		if err != nil {
			return err
		}

		if !exists {
			err = holiday.HolidayInsert(&model.Holiday{
				Name:                    custom.Name,
				Date:                    *newDate,
				EmployeeDaySubstraction: custom.EmployeeDaySubstraction,
			})
			if err != nil {
				return err
			}
		}
	}

	return nil
}

type uiWrapper struct {
	FileSystem http.FileSystem
}

func (w *uiWrapper) Open(name string) (http.File, error) {
	// return file if it exists
	file, err := w.FileSystem.Open(name)
	if err == nil {
		return file, nil
	}

	// redirect non-existing files to index.html
	// required for spa ui to work correctly
	if errors.Is(err, fs.ErrNotExist) {
		file, err := w.FileSystem.Open("index.html")
		return file, err
	}

	return nil, err
}

func retryFailedCalendarEntries(absenceRepo *repository.Absence) {
	if !microsoft.IsMicrosoftConnected() {
		return
	}

	retryIntervalTicker := time.NewTicker(5 * time.Minute)
	go func() {
		retry := func() {
			err := worker.RetryFailedAbsenceCalendarEntries(absenceRepo)
			if err != nil {
				log.Printf("retrying failed calendar entries: %s", err)
			}
		}

		retry()
		for range retryIntervalTicker.C {
			retry()
		}
	}()
}

func notify(env *core.Environment, absenceRepo *repository.Absence) {
	checkIntervalTicker := time.NewTicker(30 * time.Second)
	send := false
	go func() {
		for {
			select {
			case <-checkIntervalTicker.C:
				now := time.Now()
				if now.Weekday() == time.Monday && now.Hour() == 8 && now.Minute() == 0 {
					if !send {
						worker.NotifyAbsenceWeek(env, absenceRepo)
					}
					send = true
				} else {
					send = false
				}
			}
		}
	}()
}
