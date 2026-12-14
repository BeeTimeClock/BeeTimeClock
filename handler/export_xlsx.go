package handler

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/BeeTimeClock/BeeTimeClock-Server/model"
	"github.com/xuri/excelize/v2"
)

const (
	xlsxContentType       = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	xlsxMaxSheetNameRunes = 31
)

var germanWeekdays = []string{
	"Sonntag", "Montag", "Dienstag", "Mittwoch", "Donnerstag", "Freitag", "Samstag",
}

type yearOverviewStyles struct {
	header int
	number int
	date   int
}

func buildYearOverviewXlsx(rows []model.UserYearOverviewRow, absenceReasons []model.AbsenceReason, holidays model.Holidays, year int, now time.Time) ([]byte, error) {
	f := excelize.NewFile()
	defer f.Close()

	styles, err := newYearOverviewStyles(f)
	if err != nil {
		return nil, err
	}

	overviewSheet := fmt.Sprintf("Übersicht %d", year)
	if err := f.SetSheetName("Sheet1", overviewSheet); err != nil {
		return nil, err
	}

	reasons := collectAbsenceReasons(rows, absenceReasons)

	usedNames := map[string]bool{strings.ToLower(overviewSheet): true}
	userSheets := make([]string, len(rows))
	for i, row := range rows {
		userSheets[i] = uniqueSheetName(userSheetBaseName(row.User), usedNames)
	}

	if err := writeOverviewSheet(f, overviewSheet, rows, reasons, year, styles); err != nil {
		return nil, err
	}

	for i, row := range rows {
		if _, err := f.NewSheet(userSheets[i]); err != nil {
			return nil, err
		}
		if err := writeUserSheet(f, userSheets[i], row, reasons, holidays, now, styles); err != nil {
			return nil, err
		}
	}

	f.SetActiveSheet(0)

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func newYearOverviewStyles(f *excelize.File) (yearOverviewStyles, error) {
	var s yearOverviewStyles
	var err error

	s.header, err = f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true},
		Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"#D9D9D9"}},
	})
	if err != nil {
		return s, err
	}

	numberFormat := "0.00"
	s.number, err = f.NewStyle(&excelize.Style{CustomNumFmt: &numberFormat})
	if err != nil {
		return s, err
	}

	dateFormat := "dd.mm.yyyy"
	s.date, err = f.NewStyle(&excelize.Style{CustomNumFmt: &dateFormat})
	return s, err
}

func collectAbsenceReasons(rows []model.UserYearOverviewRow, absenceReasons []model.AbsenceReason) []model.AbsenceReason {
	reasons := slices.Clone(absenceReasons)
	addMissing := func(reasonId uint) {
		if !slices.ContainsFunc(reasons, func(r model.AbsenceReason) bool { return r.ID == reasonId }) {
			reason := model.AbsenceReason{Description: fmt.Sprintf("Abwesenheitsgrund #%d", reasonId)}
			reason.ID = reasonId
			reasons = append(reasons, reason)
		}
	}

	for _, row := range rows {
		for _, absence := range row.Absences {
			addMissing(*absence.AbsenceReasonID)
		}
		for reasonId := range row.AbsenceDaysReason {
			addMissing(reasonId)
		}
		for reasonId := range row.PlannedAbsenceDaysReason {
			addMissing(reasonId)
		}
	}
	return reasons
}

func writeOverviewSheet(f *excelize.File, sheet string, rows []model.UserYearOverviewRow, reasons []model.AbsenceReason, year int, styles yearOverviewStyles) error {
	headers := []any{
		"Personalnummer",
		"Nachname",
		"Vorname",
		"Benutzername",
		"Überstunden aktuell (h)",
		fmt.Sprintf("Überstunden %d (h)", year),
	}
	hasPlanned := make(map[uint]bool, len(reasons))
	for _, row := range rows {
		for reasonId, days := range row.PlannedAbsenceDaysReason {
			if days != 0 {
				hasPlanned[reasonId] = true
			}
		}
	}

	for _, reason := range reasons {
		headers = append(headers, fmt.Sprintf("%s genommen (Tage)", reason.Description))
		if hasPlanned[reason.ID] {
			headers = append(headers, fmt.Sprintf("%s geplant (Tage)", reason.Description))
		}
	}

	if err := setRow(f, sheet, 1, headers...); err != nil {
		return err
	}

	for i, row := range rows {
		values := []any{
			row.User.StaffNumber,
			row.User.LastName,
			row.User.FirstName,
			row.User.Username,
			row.OvertimeTotal,
			row.OvertimeYear,
		}
		for _, reason := range reasons {
			values = append(values, row.AbsenceDaysReason[reason.ID])
			if hasPlanned[reason.ID] {
				values = append(values, row.PlannedAbsenceDaysReason[reason.ID])
			}
		}

		if err := setRow(f, sheet, i+2, values...); err != nil {
			return err
		}
	}

	lastCol, err := excelize.ColumnNumberToName(len(headers))
	if err != nil {
		return err
	}
	lastRow := len(rows) + 1

	if err := f.SetCellStyle(sheet, "A1", lastCol+"1", styles.header); err != nil {
		return err
	}
	if lastRow >= 2 {
		if err := f.SetCellStyle(sheet, "E2", fmt.Sprintf("%s%d", lastCol, lastRow), styles.number); err != nil {
			return err
		}
	}
	if err := f.SetColWidth(sheet, "A", "D", 18); err != nil {
		return err
	}
	if err := f.SetColWidth(sheet, "E", lastCol, 22); err != nil {
		return err
	}
	if err := f.SetPanes(sheet, &excelize.Panes{
		Freeze:      true,
		XSplit:      4,
		YSplit:      1,
		TopLeftCell: "E2",
		ActivePane:  "bottomRight",
	}); err != nil {
		return err
	}
	return f.AutoFilter(sheet, fmt.Sprintf("A1:%s%d", lastCol, lastRow), nil)
}

func writeUserSheet(f *excelize.File, sheet string, row model.UserYearOverviewRow, reasons []model.AbsenceReason, holidays model.Holidays, now time.Time, styles yearOverviewStyles) error {
	reasonById := make(map[uint]model.AbsenceReason, len(reasons))
	for _, reason := range reasons {
		reasonById[reason.ID] = reason
	}

	if err := setHeader(f, sheet, 1, styles, "Datum", "Wochentag", "Abwesenheitsgrund", "Status", "Genehmigung"); err != nil {
		return err
	}

	days := absenceDays(row.Absences, holidays)
	if len(days) == 0 {
		if err := setRow(f, sheet, 2, "keine Abwesenheiten"); err != nil {
			return err
		}
	}

	r := 2
	for _, day := range days {
		reason := reasonById[*day.absence.AbsenceReasonID]

		status := "genommen"
		if !day.absence.AbsenceFrom.Before(now) {
			status = "geplant"
		}

		if err := setRow(f, sheet, r,
			day.date,
			germanWeekdays[day.date.Weekday()],
			reason.Description,
			status,
			absenceApprovalLabel(day.absence, reason),
		); err != nil {
			return err
		}
		r++
	}
	if len(days) > 0 {
		if err := f.SetCellStyle(sheet, "A2", cellName(1, r-1), styles.date); err != nil {
			return err
		}
	}

	if err := f.SetColWidth(sheet, "A", "B", 14); err != nil {
		return err
	}
	if err := f.SetColWidth(sheet, "C", "E", 22); err != nil {
		return err
	}
	return f.SetPanes(sheet, &excelize.Panes{
		Freeze:      true,
		YSplit:      1,
		TopLeftCell: "A2",
		ActivePane:  "bottomLeft",
	})
}

type absenceDay struct {
	date    time.Time
	absence model.Absence
}

func absenceDays(absences []model.Absence, holidays model.Holidays) []absenceDay {
	days := []absenceDay{}
	for _, absence := range absences {
		for _, date := range absence.WorkDays(holidays) {
			days = append(days, absenceDay{date: date, absence: absence})
		}
	}

	slices.SortStableFunc(days, func(a, b absenceDay) int {
		return a.date.Compare(b.date)
	})
	return days
}

func absenceApprovalLabel(absence model.Absence, reason model.AbsenceReason) string {
	if absence.SignedStatus != nil && *absence.SignedStatus == model.SIGNED_STATUS_ACCEPTED {
		return "genehmigt"
	}
	if reason.NeedsApproval != nil && *reason.NeedsApproval {
		return "offen"
	}
	return "nicht erforderlich"
}

func setRow(f *excelize.File, sheet string, row int, values ...any) error {
	return f.SetSheetRow(sheet, cellName(1, row), &values)
}

func setHeader(f *excelize.File, sheet string, row int, styles yearOverviewStyles, values ...any) error {
	if err := setRow(f, sheet, row, values...); err != nil {
		return err
	}
	return f.SetCellStyle(sheet, cellName(1, row), cellName(len(values), row), styles.header)
}

func cellName(col, row int) string {
	name, _ := excelize.CoordinatesToCellName(col, row)
	return name
}

func userSheetBaseName(user model.User) string {
	name := strings.TrimSpace(user.LastName)
	if first := strings.TrimSpace(user.FirstName); first != "" {
		if name != "" {
			name += ", "
		}
		name += first
	}
	if name == "" {
		name = strings.TrimSpace(user.Username)
	}
	if name == "" {
		name = fmt.Sprintf("Benutzer %d", user.ID)
	}
	return name
}

func uniqueSheetName(name string, used map[string]bool) string {
	name = strings.Map(func(r rune) rune {
		if strings.ContainsRune(`[]:*?/\`, r) {
			return '_'
		}
		return r
	}, name)
	name = strings.Trim(name, "' ")
	if name == "" {
		name = "Benutzer"
	}

	candidate := strings.TrimRight(truncateRunes(name, xlsxMaxSheetNameRunes), "' ")
	for i := 2; used[strings.ToLower(candidate)]; i++ {
		suffix := fmt.Sprintf(" (%d)", i)
		candidate = strings.TrimRight(truncateRunes(name, xlsxMaxSheetNameRunes-utf8.RuneCountInString(suffix)), "' ") + suffix
	}

	used[strings.ToLower(candidate)] = true
	return candidate
}

func truncateRunes(s string, max int) string {
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	return string([]rune(s)[:max])
}
