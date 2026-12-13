package model

import (
	"time"

	"github.com/BeeTimeClock/BeeTimeClock-Server/helper"
	"gorm.io/gorm"
)

const (
	HOLIDAY_SOURCE_IMPORTED HolidaySource = "imported"
	HOLIDAY_SOURCE_CUSTOM   HolidaySource = "custom"
)

type HolidaySource string

type Holiday struct {
	gorm.Model
	Name                    string
	Date                    time.Time `gorm:"uniqueIndex"`
	State                   string
	Source                  HolidaySource `gorm:"default: imported"`
	EmployeeDaySubstraction int
	DayFactor               float64
}

func (h Holiday) EffectiveDayFactor() float64 {
	if h.DayFactor <= 0 || h.DayFactor > 1 {
		return 1
	}
	return h.DayFactor
}

type HolidayCustom struct {
	gorm.Model
	Name                    string `gorm:"uniqueIndex"`
	Date                    *time.Time
	Month                   *int
	Day                     *int
	Yearly                  *bool `gorm:"default: true"`
	EmployeeDaySubstraction int
	DayFactor               float64
}

func (h HolidayCustom) EffectiveDayFactor() float64 {
	if h.DayFactor <= 0 || h.DayFactor > 1 {
		return 1
	}
	return h.DayFactor
}

func (h HolidayCustom) DateForYear(year int) *time.Time {
	if h.Day != nil && h.Month != nil {
		date := time.Date(year, time.Month(*h.Month), *h.Day, 0, 0, 0, 0, time.UTC)
		return &date
	}

	if h.Date != nil && h.Date.Year() == year {
		date := helper.GetDayDate(*h.Date)
		return &date
	}

	return nil
}

type HolidayCustomCreateRequest struct {
	Name      string `binding:"required"`
	Date      *time.Time
	Month     *int
	Day       *int
	Yearly    bool
	DayFactor float64
}

type Holidays []Holiday

type HolidayImport struct {
	Datum   string `json:"datum"`
	Hinweis string `json:"hinweis"`
}

func (hi HolidayImport) GetDate() (time.Time, error) {
	return time.Parse("2006-01-02", hi.Datum)
}

func (h Holidays) DayFactor(date time.Time) float64 {
	factor := 0.0
	for _, holiday := range h {
		if helper.GetDayDate(holiday.Date) == helper.GetDayDate(date) {
			factor = max(factor, holiday.EffectiveDayFactor())
		}
	}

	return factor
}

func (h Holidays) IsFullHoliday(date time.Time) bool {
	return h.DayFactor(date) >= 1
}

func GetNeededHoursForMonth(workTimeModel *WorkTimeModel, holidays Holidays, year int, month int) float64 {
	firstOfMonth := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.Local)
	lastOfMonth := firstOfMonth.AddDate(0, 1, -1)

	return GetNeededHoursForTimespan(workTimeModel, holidays, firstOfMonth, lastOfMonth)
}

func GetNeededHoursForTimespan(workTimeModel *WorkTimeModel, holidays Holidays, start time.Time, end time.Time) float64 {
	hours := 0.0

	currentDay := start

	for !currentDay.After(end) {
		if currentDay.Weekday() != time.Saturday && currentDay.Weekday() != time.Sunday {
			dayHours := workTimeModel.WorkingHoursPerWeekday
			if worktime, exists := workTimeModel.HoursPerWeekdayException[currentDay.Weekday()]; exists {
				dayHours = worktime
			}

			hours += dayHours * (1 - holidays.DayFactor(currentDay))
		}
		currentDay = currentDay.AddDate(0, 0, 1)
	}

	return hours
}
