package model

import (
	"cmp"
	"slices"
	"time"
)

type UserYearOverviewRow struct {
	User                     User
	OvertimeTotal            float64
	OvertimeYear             float64
	AbsenceDaysReason        map[uint]float64
	PlannedAbsenceDaysReason map[uint]float64
	Absences                 []Absence
}

func BuildUserYearOverview(users []User, quotas []OvertimeMonthQuota, absences []Absence, year int, now time.Time) []UserYearOverviewRow {
	rows := make(map[uint]*UserYearOverviewRow, len(users))
	for _, user := range users {
		rows[user.ID] = &UserYearOverviewRow{
			User:                     user,
			AbsenceDaysReason:        make(map[uint]float64),
			PlannedAbsenceDaysReason: make(map[uint]float64),
		}
	}

	for _, quota := range quotas {
		row, ok := rows[quota.UserID]
		if !ok || quota.Hours == nil {
			continue
		}
		row.OvertimeTotal += *quota.Hours
		if quota.Year == year {
			row.OvertimeYear += *quota.Hours
		}
	}

	for _, absence := range absences {
		if absence.UserID == nil || absence.AbsenceReasonID == nil || absence.NettoDays == nil {
			continue
		}
		row, ok := rows[*absence.UserID]
		if !ok {
			continue
		}
		if absence.SignedStatus != nil && *absence.SignedStatus == SIGNED_STATUS_DECLINED {
			continue
		}
		if absence.AbsenceFrom.Year() != year {
			continue
		}
		row.Absences = append(row.Absences, absence)
		if absence.AbsenceFrom.Before(now) {
			row.AbsenceDaysReason[*absence.AbsenceReasonID] += *absence.NettoDays
		} else {
			row.PlannedAbsenceDaysReason[*absence.AbsenceReasonID] += *absence.NettoDays
		}
	}

	result := make([]UserYearOverviewRow, 0, len(rows))
	for _, user := range users {
		row := rows[user.ID]
		slices.SortFunc(row.Absences, func(a, b Absence) int {
			return a.AbsenceFrom.Compare(b.AbsenceFrom)
		})
		result = append(result, *row)
	}

	slices.SortFunc(result, func(a, b UserYearOverviewRow) int {
		return cmp.Or(
			cmp.Compare(a.User.LastName, b.User.LastName),
			cmp.Compare(a.User.FirstName, b.User.FirstName),
			cmp.Compare(a.User.Username, b.User.Username),
		)
	})

	return result
}
