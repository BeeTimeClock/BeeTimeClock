package migrations

import (
	"log"
	"time"

	"github.com/BeeTimeClock/BeeTimeClock-Server/model"
	"github.com/BeeTimeClock/BeeTimeClock-Server/repository"
)

const MIGRATION_TIMESTAMP_CORRECTION_APPROVAL = "TIMESTAMP_CORRECTION_APPROVAL"

func MigrateTimestampCorrectionApproval(migrationRepo *repository.Migration, timestampRepo *repository.Timestamp) error {
	_, err := migrationRepo.MigrationFindByTitle(MIGRATION_TIMESTAMP_CORRECTION_APPROVAL)
	migrationExists := true

	if err != nil {
		if err == repository.ErrMigrationNotFound {
			migrationExists = false
		} else {
			return err
		}
	}

	if migrationExists {
		log.Printf("Migration: %s already finished", MIGRATION_TIMESTAMP_CORRECTION_APPROVAL)
		return nil
	}

	log.Printf("Migration: %s started", MIGRATION_TIMESTAMP_CORRECTION_APPROVAL)
	timestampCorrections, err := timestampRepo.TimestampCorrectionFindAll(true)
	if err != nil {
		panic(err)
	}

	for _, timestampCorrection := range timestampCorrections {
		if timestampCorrection.SignedStatus != nil {
			continue
		}

		// corrections created before the approval workflow were applied right
		// away, so they are accepted by the user who created them
		timestampCorrection.Sign(timestampCorrection.Timestamp.User, model.TIMESSTAMP_CORRECTION_SIGNED_STATUS_ACCEPTED, nil)

		err = timestampRepo.TimestampCorrectionUpdate(&timestampCorrection)
		if err != nil {
			migration := model.Migration{
				Title:      MIGRATION_TIMESTAMP_CORRECTION_APPROVAL,
				Result:     err.Error(),
				FinishedAt: time.Now(),
				Success:    false,
			}
			migrationRepo.MigrationInsert(&migration)

			return err
		}
	}

	migration := model.Migration{
		Title:      MIGRATION_TIMESTAMP_CORRECTION_APPROVAL,
		Result:     "timestamp corrections migrated",
		FinishedAt: time.Now(),
		Success:    true,
	}
	migrationRepo.MigrationInsert(&migration)

	log.Printf("Migration: %s finished", MIGRATION_TIMESTAMP_CORRECTION_APPROVAL)
	return nil
}
