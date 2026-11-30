package worker

import (
	"log"

	"github.com/BeeTimeClock/BeeTimeClock-Server/microsoft"
	"github.com/BeeTimeClock/BeeTimeClock-Server/model"
	"github.com/BeeTimeClock/BeeTimeClock-Server/repository"
)

const MaxAbsenceCalendarAttempts = 10

func RetryFailedAbsenceCalendarEntries(absenceRepo *repository.Absence) error {
	if !microsoft.IsMicrosoftConnected() {
		return nil
	}

	absenceExternalEvents, err := absenceRepo.AbsenceExternalEventFindFailed(MaxAbsenceCalendarAttempts)
	if err != nil {
		return err
	}

	for _, absenceExternalEvent := range absenceExternalEvents {
		if absenceExternalEvent.ExternalEventProvider != model.EXTERNAL_EVENT_PROVIDER_MICROSOFT {
			continue
		}

		if absenceExternalEvent.Absence.User == nil {
			log.Printf("calendar entry %d has no user, skipping", absenceExternalEvent.ID)
			continue
		}

		eventId, err := microsoft.CreateCalendarEntryFromAbsence(absenceExternalEvent.Absence.User.Username, &absenceExternalEvent.Absence)
		if err != nil {
			absenceExternalEvent.MarkFailed(err)
			log.Printf("retry %d of calendar entry for absence %d failed: %s",
				absenceExternalEvent.Attempts, absenceExternalEvent.AbsenceID, err)
		} else {
			absenceExternalEvent.MarkCreated(eventId)
			log.Printf("calendar entry for absence %d created on retry %d",
				absenceExternalEvent.AbsenceID, absenceExternalEvent.Attempts)
		}

		err = absenceRepo.AbsenceExternalEventUpdate(&absenceExternalEvent)
		if err != nil {
			return err
		}
	}

	return nil
}
