package handler

import (
	"bytes"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/BeeTimeClock/BeeTimeClock-Server/model"
	"github.com/xuri/excelize/v2"
)

func TestBuildYearOverviewXlsx(t *testing.T) {
	ptrF := func(f float64) *float64 { return &f }
	ptrU := func(u uint) *uint { return &u }
	accepted := model.SIGNED_STATUS_ACCEPTED
	needsApproval := true

	user := model.User{FirstName: "Max", LastName: "Mustermann", Username: "max", StaffNumber: 42}
	user.ID = 1
	sameName := model.User{FirstName: "Max", LastName: "Mustermann", Username: "max2"}
	sameName.ID = 2
	reason := model.AbsenceReason{Description: "Urlaub", NeedsApproval: &needsApproval}
	reason.ID = 3

	now := time.Date(2025, 6, 15, 0, 0, 0, 0, time.UTC)

	rows := []model.UserYearOverviewRow{
		{
			User:                     user,
			OvertimeTotal:            12.25,
			OvertimeYear:             4,
			AbsenceDaysReason:        map[uint]float64{3: 10, 7: 2},
			PlannedAbsenceDaysReason: map[uint]float64{3: 5},
			Absences: []model.Absence{
				{UserID: ptrU(1), AbsenceReasonID: ptrU(3), NettoDays: ptrF(10), SignedStatus: &accepted,
					AbsenceFrom: time.Date(2025, 3, 3, 0, 0, 0, 0, time.UTC), AbsenceTill: time.Date(2025, 3, 14, 0, 0, 0, 0, time.UTC)},
				{UserID: ptrU(1), AbsenceReasonID: ptrU(3), NettoDays: ptrF(5),
					AbsenceFrom: time.Date(2025, 8, 4, 0, 0, 0, 0, time.UTC), AbsenceTill: time.Date(2025, 8, 8, 0, 0, 0, 0, time.UTC)},
			},
		},
		{
			User:              sameName,
			AbsenceDaysReason: map[uint]float64{},
		},
	}

	holidays := model.Holidays{{Date: time.Date(2025, 3, 5, 0, 0, 0, 0, time.UTC)}}

	data, err := buildYearOverviewXlsx(rows, []model.AbsenceReason{reason}, holidays, 2025, now)
	if err != nil {
		t.Fatal(err)
	}

	f, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	wantSheets := []string{"Übersicht 2025", "Mustermann, Max", "Mustermann, Max (2)"}
	if !slices.Equal(f.GetSheetList(), wantSheets) {
		t.Fatalf("sheets = %v, want %v", f.GetSheetList(), wantSheets)
	}

	got, err := f.GetRows("Übersicht 2025")
	if err != nil {
		t.Fatal(err)
	}

	wantHeader := []string{"Personalnummer", "Nachname", "Vorname", "Benutzername", "Überstunden aktuell (h)", "Überstunden 2025 (h)", "Urlaub genommen (Tage)", "Urlaub geplant (Tage)", "Abwesenheitsgrund #7 genommen (Tage)"}
	if len(got) != 3 || len(got[0]) != len(wantHeader) {
		t.Fatalf("unexpected rows: %v", got)
	}
	for i, h := range wantHeader {
		if got[0][i] != h {
			t.Errorf("header %d = %q, want %q", i, got[0][i], h)
		}
	}
	wantRow := []string{"42", "Mustermann", "Max", "max", "12.25", "4.00", "10.00", "5.00", "2.00"}
	for i, v := range wantRow {
		if got[1][i] != v {
			t.Errorf("cell %d = %q, want %q", i, got[1][i], v)
		}
	}

	if ok, _, _ := f.GetCellHyperLink("Übersicht 2025", "B2"); ok {
		t.Errorf("unexpected hyperlink on last name")
	}

	userRows, err := f.GetRows("Mustermann, Max")
	if err != nil {
		t.Fatal(err)
	}
	content := make([]string, 0, len(userRows))
	for _, r := range userRows {
		content = append(content, strings.Join(r, "|"))
	}
	all := strings.Join(content, "\n")

	if content[0] != "Datum|Wochentag|Abwesenheitsgrund|Status|Genehmigung" {
		t.Errorf("header = %q", content[0])
	}
	dayRows := content[1:]
	if len(dayRows) != 14 {
		t.Fatalf("expected 14 day rows, got %d:\n%s", len(dayRows), strings.Join(dayRows, "\n"))
	}
	if dayRows[0] != "03.03.2025|Montag|Urlaub|genommen|genehmigt" {
		t.Errorf("first day row = %q", dayRows[0])
	}
	if strings.Contains(all, "05.03.2025") || strings.Contains(all, "08.03.2025") {
		t.Errorf("holiday or weekend listed as absence day:\n%s", all)
	}
	if dayRows[13] != "08.08.2025|Freitag|Urlaub|geplant|offen" {
		t.Errorf("last day row = %q", dayRows[13])
	}

	emptyRows, err := f.GetRows("Mustermann, Max (2)")
	if err != nil {
		t.Fatal(err)
	}
	if len(emptyRows) != 2 || emptyRows[1][0] != "keine Abwesenheiten" {
		t.Errorf("unexpected rows for user without absences: %v", emptyRows)
	}
}

func TestUniqueSheetName(t *testing.T) {
	used := map[string]bool{}
	long := strings.Repeat("ä", 40)

	tests := []struct{ in, want string }{
		{"Müller, Hans", "Müller, Hans"},
		{"müller, hans", "müller, hans (2)"},
		{"a/b:c*d?[e]\\", "a_b_c_d__e__"},
		{"'quoted'", "quoted"},
		{long, strings.Repeat("ä", 31)},
		{long, strings.Repeat("ä", 27) + " (2)"},
	}
	for _, tt := range tests {
		got := uniqueSheetName(tt.in, used)
		if got != tt.want {
			t.Errorf("uniqueSheetName(%q) = %q, want %q", tt.in, got, tt.want)
		}
		if utf8.RuneCountInString(got) > 31 {
			t.Errorf("sheet name %q too long", got)
		}
	}
}

func TestExportFileName(t *testing.T) {
	tests := []struct{ in, want string }{
		{"Entwicklung", "Entwicklung"},
		{" Vertrieb Süd ", "Vertrieb_Süd"},
		{"A/B:C*?\"<>|\\", "A_B_C_______"},
		{"", "Team"},
	}
	for _, tt := range tests {
		if got := fileNamePart(tt.in); got != tt.want {
			t.Errorf("fileNamePart(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}

	if got := asciiFileName("Uebersicht_Vertrieb_Süd_2025.xlsx"); got != "Uebersicht_Vertrieb_S_d_2025.xlsx" {
		t.Errorf("asciiFileName = %q", got)
	}
}
