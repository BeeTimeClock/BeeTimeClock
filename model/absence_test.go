package model

import (
	"testing"
	"time"
)

func TestAbsenceDaysCalculation(t *testing.T) {
	type AbsenceTestData struct {
		From     time.Time
		Till     time.Time
		Holidays Holidays
		Wanted   float64
	}

	halfDays := Holidays{
		{Date: time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC), DayFactor: 0.5},
		{Date: time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC), DayFactor: 1},
		{Date: time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)},
		{Date: time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC), DayFactor: 0.5},
	}

	testData := []AbsenceTestData{
		{
			From:   time.Date(2024, 1, 8, 0, 0, 0, 0, time.UTC),
			Till:   time.Date(2024, 1, 8, 0, 0, 0, 0, time.UTC),
			Wanted: 1,
		},
		{
			From:   time.Date(2024, 1, 8, 0, 0, 0, 0, time.UTC),
			Till:   time.Date(2024, 1, 17, 0, 0, 0, 0, time.UTC),
			Wanted: 8,
		},
		{
			From:   time.Date(2024, 1, 8, 0, 0, 0, 0, time.UTC),
			Till:   time.Date(2024, 1, 12, 0, 0, 0, 0, time.UTC),
			Wanted: 5,
		},
		{
			From:   time.Date(2024, 07, 15, 0, 0, 0, 0, time.UTC),
			Till:   time.Date(2024, 07, 30, 0, 0, 0, 0, time.UTC),
			Wanted: 12,
		},
		{
			From:     time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC),
			Till:     time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC),
			Holidays: halfDays,
			Wanted:   0.5,
		},
		{
			From:     time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC),
			Till:     time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC),
			Holidays: halfDays,
			Wanted:   8,
		},
	}

	for _, item := range testData {
		absence := Absence{
			AbsenceFrom: item.From,
			AbsenceTill: item.Till,
		}

		absence.CalculateNettoDays(item.Holidays)
		if *absence.NettoDays != item.Wanted {
			t.Fatalf("From: %s, Till: %s, Want: %v, Got: %v\n", item.From, item.Till, item.Wanted, *absence.NettoDays)
		}
	}
}

func TestNeededHoursWithHalfDayHoliday(t *testing.T) {
	workTimeModel := &WorkTimeModel{
		WorkingHoursPerWeekday: 8,
	}
	holidays := Holidays{
		{Date: time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC), DayFactor: 0.5},
		{Date: time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC)},
	}

	hours := GetNeededHoursForTimespan(workTimeModel, holidays, time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC), time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC))
	if hours != 4 {
		t.Fatalf("Want: 4, Got: %v", hours)
	}
}

func TestHalfDayHolidayOnWeekend(t *testing.T) {
	holidays := Holidays{
		{Date: time.Date(2022, 12, 24, 0, 0, 0, 0, time.UTC), DayFactor: 0.5},
		{Date: time.Date(2022, 12, 31, 0, 0, 0, 0, time.UTC), DayFactor: 0.5},
	}

	absence := Absence{
		AbsenceFrom: time.Date(2022, 12, 24, 0, 0, 0, 0, time.UTC),
		AbsenceTill: time.Date(2022, 12, 31, 0, 0, 0, 0, time.UTC),
	}
	absence.CalculateNettoDays(holidays)
	if *absence.NettoDays != 5 {
		t.Fatalf("NettoDays Want: 5, Got: %v", *absence.NettoDays)
	}

	workTimeModel := &WorkTimeModel{WorkingHoursPerWeekday: 8}
	hours := GetNeededHoursForTimespan(workTimeModel, holidays, absence.AbsenceFrom, absence.AbsenceTill)
	if hours != 40 {
		t.Fatalf("Hours Want: 40, Got: %v", hours)
	}
}
