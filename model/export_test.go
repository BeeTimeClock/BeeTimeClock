package model

import (
	"testing"
	"time"
)

func TestBuildUserYearOverview(t *testing.T) {
	ptrF := func(f float64) *float64 { return &f }
	ptrU := func(u uint) *uint { return &u }
	declined := SIGNED_STATUS_DECLINED
	accepted := SIGNED_STATUS_ACCEPTED

	alice := User{FirstName: "Alice", LastName: "Zeta"}
	alice.ID = 1
	bob := User{FirstName: "Bob", LastName: "Alpha"}
	bob.ID = 2

	now := time.Date(2025, 6, 15, 0, 0, 0, 0, time.UTC)

	quotas := []OvertimeMonthQuota{
		{UserID: 1, Year: 2024, Month: 12, Hours: ptrF(10)},
		{UserID: 1, Year: 2025, Month: 1, Hours: ptrF(2.5)},
		{UserID: 1, Year: 2025, Month: 2, Hours: ptrF(-1)},
		{UserID: 1, Year: 2025, Month: 3, Hours: nil},
		{UserID: 99, Year: 2025, Month: 1, Hours: ptrF(100)},
	}

	absences := []Absence{
		{UserID: ptrU(1), AbsenceReasonID: ptrU(5), NettoDays: ptrF(3), AbsenceFrom: time.Date(2025, 2, 1, 0, 0, 0, 0, time.UTC), SignedStatus: &accepted},
		{UserID: ptrU(1), AbsenceReasonID: ptrU(5), NettoDays: ptrF(2), AbsenceFrom: time.Date(2025, 3, 1, 0, 0, 0, 0, time.UTC)},
		{UserID: ptrU(1), AbsenceReasonID: ptrU(5), NettoDays: ptrF(4), AbsenceFrom: time.Date(2025, 4, 1, 0, 0, 0, 0, time.UTC), SignedStatus: &declined},
		{UserID: ptrU(1), AbsenceReasonID: ptrU(5), NettoDays: ptrF(7), AbsenceFrom: time.Date(2025, 8, 1, 0, 0, 0, 0, time.UTC)},
		{UserID: ptrU(1), AbsenceReasonID: ptrU(5), NettoDays: ptrF(9), AbsenceFrom: time.Date(2024, 8, 1, 0, 0, 0, 0, time.UTC)},
		{UserID: ptrU(2), AbsenceReasonID: ptrU(6), NettoDays: ptrF(1), AbsenceFrom: time.Date(2025, 1, 2, 0, 0, 0, 0, time.UTC)},
	}

	rows := BuildUserYearOverview([]User{alice, bob}, quotas, absences, 2025, now)

	if len(rows) != 2 {
		t.Fatalf("expected 2 rows, got %d", len(rows))
	}
	if rows[0].User.ID != 2 || rows[1].User.ID != 1 {
		t.Fatalf("expected rows sorted by last name, got %d, %d", rows[0].User.ID, rows[1].User.ID)
	}

	a := rows[1]
	if a.OvertimeTotal != 11.5 {
		t.Errorf("OvertimeTotal = %v, want 11.5", a.OvertimeTotal)
	}
	if a.OvertimeYear != 1.5 {
		t.Errorf("OvertimeYear = %v, want 1.5", a.OvertimeYear)
	}
	if a.AbsenceDaysReason[5] != 5 {
		t.Errorf("AbsenceDaysReason[5] = %v, want 5", a.AbsenceDaysReason[5])
	}
	if a.PlannedAbsenceDaysReason[5] != 7 {
		t.Errorf("PlannedAbsenceDaysReason[5] = %v, want 7", a.PlannedAbsenceDaysReason[5])
	}
	if len(a.Absences) != 3 || a.Absences[0].AbsenceFrom.Month() != 2 || a.Absences[2].AbsenceFrom.Month() != 8 {
		t.Errorf("unexpected absences: %+v", a.Absences)
	}

	b := rows[0]
	if b.OvertimeTotal != 0 || b.AbsenceDaysReason[6] != 1 {
		t.Errorf("unexpected row for bob: %+v", b)
	}
}
