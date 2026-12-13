package handler

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/BeeTimeClock/BeeTimeClock-Server/auth"
	"github.com/BeeTimeClock/BeeTimeClock-Server/core"
	"github.com/BeeTimeClock/BeeTimeClock-Server/model"
	"github.com/BeeTimeClock/BeeTimeClock-Server/repository"
	"github.com/gin-gonic/gin"
)

type Export struct {
	env      *core.Environment
	user     *repository.User
	team     *repository.Team
	absence  *repository.Absence
	overtime *repository.Overtime
	holiday  *repository.Holiday
}

func NewExport(env *core.Environment, user *repository.User, team *repository.Team, absence *repository.Absence, overtime *repository.Overtime, holiday *repository.Holiday) *Export {
	return &Export{
		env:      env,
		user:     user,
		team:     team,
		absence:  absence,
		overtime: overtime,
		holiday:  holiday,
	}
}

func (h *Export) AdministrationExportYearOverview(c *gin.Context) {
	year, success := getYearFromParam(c)
	if !success {
		return
	}

	users, err := h.user.FindAll()
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, model.NewErrorResponse(err))
		return
	}

	h.writeYearOverview(c, users, year, fmt.Sprintf("Uebersicht_%d.xlsx", year))
}

func (h *Export) TeamExportYearOverview(c *gin.Context) {
	team, success := getTeamFromParam(c, h.team)
	if !success {
		return
	}

	year, success := getYearFromParam(c)
	if !success {
		return
	}

	executingUser, err := auth.GetUserFromSession(c)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusUnauthorized, model.NewErrorResponse(err))
		return
	}

	isLead := slices.ContainsFunc(team.Members, func(member model.TeamMember) bool {
		return member.UserID == executingUser.ID && (member.Level == model.TeamLevel_Lead || member.Level == model.TeamLevel_LeadSurrogate)
	})
	if !isLead {
		c.AbortWithStatusJSON(http.StatusForbidden, model.NewErrorResponse(errors.New("you're not lead of the team")))
		return
	}

	userIds := make([]uint, 0, len(team.Members))
	for _, member := range team.Members {
		userIds = append(userIds, member.UserID)
	}

	users, err := h.user.FindByIDs(userIds)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, model.NewErrorResponse(err))
		return
	}

	h.writeYearOverview(c, users, year, fmt.Sprintf("Uebersicht_%s_%d.xlsx", fileNamePart(team.Teamname), year))
}

func (h *Export) writeYearOverview(c *gin.Context, users []model.User, year int, filename string) {
	userIds := make([]uint, 0, len(users))
	for _, user := range users {
		userIds = append(userIds, user.ID)
	}

	quotas, err := h.overtime.OvertimeMonthQuotaFindByUserIDs(userIds)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, model.NewErrorResponse(err))
		return
	}

	absences, err := h.absence.FindByUserIDsAndYear(userIds, year)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, model.NewErrorResponse(err))
		return
	}

	absenceReasons, err := h.absence.FindAllAbsenceReasons()
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, model.NewErrorResponse(err))
		return
	}

	holidays := model.Holidays{}
	for _, holidayYear := range []int{year, year + 1} {
		yearHolidays, err := h.holiday.HolidayFindByYear(holidayYear)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, model.NewErrorResponse(err))
			return
		}
		holidays = append(holidays, yearHolidays...)
	}

	now := time.Now()
	rows := model.BuildUserYearOverview(users, quotas, absences, year, now)

	file, err := buildYearOverviewXlsx(rows, absenceReasons, holidays, year, now)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, model.NewErrorResponse(err))
		return
	}

	executingUser, _ := auth.GetUserFromSession(c)
	log.Printf("Export: user %d exported year overview %d (%d users)", executingUser.ID, year, len(users))

	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"; filename*=UTF-8''%s`, asciiFileName(filename), url.PathEscape(filename)))
	c.Data(http.StatusOK, xlsxContentType, file)
}

func fileNamePart(name string) string {
	name = strings.Map(func(r rune) rune {
		if strings.ContainsRune(`/\:*?"<>|`, r) || unicode.IsSpace(r) || unicode.IsControl(r) {
			return '_'
		}
		return r
	}, strings.TrimSpace(name))
	if name == "" {
		return "Team"
	}
	return name
}

func asciiFileName(name string) string {
	return strings.Map(func(r rune) rune {
		if r > unicode.MaxASCII || r == '"' || r == '\\' {
			return '_'
		}
		return r
	}, name)
}
