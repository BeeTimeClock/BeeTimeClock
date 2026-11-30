package model

import (
	"time"

	"gorm.io/gorm"
)

const (
	TIMESSTAMP_CORRECTION_SIGNED_STATUS_ACCEPTED TimestampCorrectionSignedStatus = "accepted"
	TIMESSTAMP_CORRECTION_SIGNED_STATUS_DECLINED TimestampCorrectionSignedStatus = "declined"
)

type TimestampCorrectionSignedStatus string

type Timestamp struct {
	gorm.Model
	UserID            uint  `gorm:"not null"`
	User              *User `json:"-"`
	ComingTimestamp   time.Time
	CominigDevice     *string
	GoingTimestamp    time.Time
	GoingDevice       *string
	IsHomeoffice      bool
	IsHomeofficeGoing bool
	Corrections       []TimestampCorrection
	OvertimeReason    *string
	NeedsCorrection   bool
	CorrectionReason  *string
}

type TimestampCorrection struct {
	gorm.Model
	TimestampID        uint `gorm:"not null"`
	Timestamp          Timestamp
	ChangeReason       string `binding:"required,min=20"`
	NewComingTimestamp time.Time
	NewGoingTimestamp  time.Time
	OldComingTimestamp time.Time
	OldGoingTimestamp  time.Time
	Homeoffice         bool
	NeededCorrection   bool
	CorrectionReason   *string
	OvertimeReason     *string
	SignedUserID       *uint
	SignedUser         *User
	SignedMessage      *string
	SignedStatus       *TimestampCorrectionSignedStatus
	SignedTimestamp    *time.Time
}

func (tc *TimestampCorrection) Sign(signingUser *User, status TimestampCorrectionSignedStatus, message *string) {
	now := time.Now()

	tc.SignedUser = signingUser
	if signingUser != nil {
		tc.SignedUserID = &signingUser.ID
	}
	tc.SignedTimestamp = &now
	tc.SignedStatus = &status
	tc.SignedMessage = message
}

type TimestampCreateRequest struct {
	ComingTimestamp time.Time `binding:"required"`
	GoingTimestamp  time.Time
	IsHomeoffice    bool
	ChangeReason    string `binding:"required"`
}

type TimestampActionCheckInRequest struct {
	IsHomeoffice bool
}

type TimestampActionCheckoutRequest struct {
	IsHomeoffice bool
}

type TimestampCorrectionCreateRequest struct {
	ChangeReason       string    `binding:"required"`
	NewComingTimestamp time.Time `binding:"required"`
	NewGoingTimestamp  time.Time
	IsHomeoffice       bool
}

type TimestampGroup struct {
	Date            time.Time
	IsHomeoffice    bool
	Timestamps      []Timestamp
	WorkingHours    float64
	SubtractedHours float64
	OvertimeHours   float64
}

type TimestampMonthCalculated struct {
	TimestampGroups []TimestampGroup
	OvertimeHours   float64
	WorkingHours    float64
	SubtractedHours float64
}

type TimestampYearMonthGrouped struct {
	Year   int
	Month  int
	UserID uint
}

type TimestampCorrectionSignRequest struct {
	Status  TimestampCorrectionSignedStatus `binding:"required"`
	Message *string
}

func (t *Timestamp) SuspiciousReason(maxTimestampDuration float64) string {
	if t.ComingTimestamp.Year() < 1999 || t.GoingTimestamp.Year() < 1999 {
		return "broken_timestamp"
	}

	if t.NeedsCorrection {
		return "correction"
	}

	netto, _ := t.CalculateWorkingHours()
	if netto > maxTimestampDuration && t.OvertimeReason == nil {
		return "overtime"
	}

	return ""
}

func (t *Timestamp) IsComplete() bool {
	return !t.GoingTimestamp.IsZero()
}

func (t *Timestamp) IsToday() bool {
	now := time.Now()

	return t.ComingTimestamp.Day() == now.Day() &&
		t.ComingTimestamp.Month() == now.Month() &&
		t.ComingTimestamp.Year() == now.Year()
}

func (t *Timestamp) CalculateWorkingHours() (float64, float64) {
	goingTimestamp := t.GoingTimestamp

	if goingTimestamp.IsZero() {
		goingTimestamp = time.Now()
	}

	completeTime := goingTimestamp.Sub(t.ComingTimestamp).Hours()
	calculatedTime := completeTime

	if completeTime > 6.0 {
		calculatedTime = calculatedTime - 0.5
		if calculatedTime < 6.0 {
			calculatedTime = calculatedTime + (6.0 - calculatedTime)
		}
	}

	if calculatedTime > 9.0 {
		calculatedTime = calculatedTime - 0.25
		if calculatedTime < 9.0 {
			calculatedTime = calculatedTime + (9.0 - calculatedTime)
		}
	}
	return calculatedTime, completeTime - calculatedTime
}

type WorkTimeModelOld struct {
	DefaultHoursPerWeekday   float64
	HoursPerWeekdayException map[time.Weekday]float64
}

func (w *WorkTimeModelOld) GetWorkingHoursForDay(input time.Time, holidays Holidays) float64 {
	if holidays.Contains(input) {
		return 0.0
	}

	neededHours := w.DefaultHoursPerWeekday

	if hours, exists := w.HoursPerWeekdayException[input.Weekday()]; exists {
		neededHours = hours
	}

	return neededHours
}

func DefaultWorkTimeModel() WorkTimeModelOld {
	return WorkTimeModelOld{
		DefaultHoursPerWeekday: 8.0,
		HoursPerWeekdayException: map[time.Weekday]float64{
			time.Friday:   6.0,
			time.Saturday: 0.0,
			time.Sunday:   0.0,
		},
	}
}

type TimestampCorrectionRequest struct {
	CorrectionReason string `binding:"required"`
}

type TimestampSuspiciousResponse struct {
	Timestamp
	SuspiciousReason string
}

type TimestampOvertimeReasonUpdateRequest struct {
	OvertimeReason string `binding:"required"`
}

type TerminalTimestampResponse struct {
	Timestamp
	User User
}
