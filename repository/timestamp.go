package repository

import (
	"errors"
	"time"

	"github.com/BeeTimeClock/BeeTimeClock-Server/core"
	"github.com/BeeTimeClock/BeeTimeClock-Server/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Timestamp struct {
	env *core.Environment
}

var ErrTimestampNotFound = errors.New("timestamp not found")

func NewTimestamp(env *core.Environment) *Timestamp {
	return &Timestamp{
		env: env,
	}
}

func (r *Timestamp) Migrate() error {
	db, err := r.env.DatabaseManager.GetConnection()
	if err != nil {
		return err
	}
	defer r.env.DatabaseManager.CloseConnection(db)

	err = db.AutoMigrate(&model.Timestamp{})
	if err != nil {
		return err
	}

	err = db.AutoMigrate(&model.TimestampCorrection{})
	if err != nil {
		return err
	}

	return nil
}

func (r *Timestamp) FindAll() ([]model.Timestamp, error) {
	db, err := r.env.DatabaseManager.GetConnection()
	if err != nil {
		return nil, err
	}
	defer r.env.DatabaseManager.CloseConnection(db)

	var items []model.Timestamp

	result := db.Find(&items)
	return items, result.Error
}

func (r *Timestamp) FindByID(id uint) (model.Timestamp, error) {
	db, err := r.env.DatabaseManager.GetConnection()
	if err != nil {
		return model.Timestamp{}, err
	}
	defer r.env.DatabaseManager.CloseConnection(db)

	var item model.Timestamp
	result := db.Find(&item, "id = ?", id)

	if result.RowsAffected == 0 {
		return model.Timestamp{}, ErrTimestampNotFound
	}

	return item, result.Error
}

func (r *Timestamp) FindByUserID(userID uint) ([]model.Timestamp, error) {
	db, err := r.env.DatabaseManager.GetConnection()
	if err != nil {
		return nil, err
	}
	defer r.env.DatabaseManager.CloseConnection(db)

	var items []model.Timestamp
	result := db.Find(&items, "user_id = ?", userID)

	return items, result.Error
}

func (r *Timestamp) FindLastByUserID(userID uint) (model.Timestamp, error) {
	db, err := r.env.DatabaseManager.GetConnection()
	if err != nil {
		return model.Timestamp{}, err
	}
	defer r.env.DatabaseManager.CloseConnection(db)

	var item model.Timestamp

	result := db.Order("coming_timestamp DESC").Last(&item, "user_id = ?", userID)

	if result.RowsAffected == 0 || errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return model.Timestamp{}, ErrTimestampNotFound
	}

	return item, result.Error
}

func (r *Timestamp) FindSuspiciousTimestampsByUserID(userId uint, maxDurationHours int64) ([]model.Timestamp, error) {
	var items []model.Timestamp
	db, err := r.env.DatabaseManager.GetConnection()
	if err != nil {
		return items, err
	}
	defer r.env.DatabaseManager.CloseConnection(db)

	conditionsQuery := db.Or("(date_part('year', coming_timestamp) < 1999 or date_part('year', going_timestamp) < 1999)").
		Or("(needs_correction = true)")

	if maxDurationHours > 0 {
		conditionsQuery = conditionsQuery.Or("EXTRACT(EPOCH FROM (going_timestamp - coming_timestamp)) / 3600 > ? and overtime_reason is null", maxDurationHours)
	}

	result := db.Debug().Preload(clause.Associations).Where("user_id = ?", userId).Where(conditionsQuery)

	result = result.Find(&items)

	if result.Error != nil {
		return items, result.Error
	}
	return items, result.Error
}

func (r *Timestamp) FindByUserIDAndDate(userID uint, from, till time.Time) ([]model.Timestamp, error) {
	db, err := r.env.DatabaseManager.GetConnection()
	if err != nil {
		return nil, err
	}
	defer r.env.DatabaseManager.CloseConnection(db)

	var items []model.Timestamp
	result := db.Preload(clause.Associations).Order("coming_timestamp DESC").Find(&items, "user_id = ? AND coming_timestamp BETWEEN ? AND ?", userID, from, till)

	return items, result.Error
}

func (r *Timestamp) CountByUserID(userID uint) (int64, error) {
	db, err := r.env.DatabaseManager.GetConnection()
	if err != nil {
		return 0, err
	}
	defer r.env.DatabaseManager.CloseConnection(db)

	var count int64
	result := db.Model(&model.Timestamp{}).Where("user_id = ?", userID).Count(&count)
	return count, result.Error
}

func (r *Timestamp) Insert(timestamp *model.Timestamp) error {
	db, err := r.env.DatabaseManager.GetConnection()
	if err != nil {
		return err
	}
	defer r.env.DatabaseManager.CloseConnection(db)

	result := db.Create(&timestamp)
	return result.Error
}

func (r *Timestamp) Update(timestamp *model.Timestamp) error {
	db, err := r.env.DatabaseManager.GetConnection()
	if err != nil {
		return err
	}
	defer r.env.DatabaseManager.CloseConnection(db)

	result := db.Updates(&timestamp)
	return result.Error
}

func (r *Timestamp) Delete(timestamp *model.Timestamp) error {
	db, err := r.env.DatabaseManager.GetConnection()
	if err != nil {
		return err
	}
	defer r.env.DatabaseManager.CloseConnection(db)

	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Debug().
			Unscoped().
			Where("timestamp_id = ?", timestamp.ID).
			Delete(&model.TimestampCorrection{}).Error; err != nil {
			return err
		}

		if err := tx.Debug().Unscoped().Delete(&timestamp).Error; err != nil {
			return err
		}
		return nil
	})
}

var ErrTimestampCorrectionNotFound = errors.New("timestamp correction not found")

func (r *Timestamp) TimestampCorrectionInsert(timestampCorrection *model.TimestampCorrection) error {
	db, err := r.env.DatabaseManager.GetConnection()
	if err != nil {
		return err
	}
	defer r.env.DatabaseManager.CloseConnection(db)

	result := db.Create(&timestampCorrection)
	return result.Error
}

func (r *Timestamp) TimestampCorrectionUpdate(timestampCorrection *model.TimestampCorrection) error {
	db, err := r.env.DatabaseManager.GetConnection()
	if err != nil {
		return err
	}
	defer r.env.DatabaseManager.CloseConnection(db)

	result := db.Omit(clause.Associations).Updates(&timestampCorrection)
	return result.Error
}

func (r *Timestamp) TimestampCorrectionFindAll(withUser bool) ([]model.TimestampCorrection, error) {
	db, err := r.env.DatabaseManager.GetConnection()
	if err != nil {
		return nil, err
	}
	defer r.env.DatabaseManager.CloseConnection(db)

	var items []model.TimestampCorrection

	if withUser {
		db = db.Preload("Timestamp.User").Preload(clause.Associations)
	}

	result := db.Find(&items)
	return items, result.Error
}

func (r *Timestamp) TimestampCorrectionFindByID(timestampCorrectionID uint) (model.TimestampCorrection, error) {
	db, err := r.env.DatabaseManager.GetConnection()
	if err != nil {
		return model.TimestampCorrection{}, err
	}
	defer r.env.DatabaseManager.CloseConnection(db)

	var item model.TimestampCorrection
	result := db.Find(&item, "id = ?", timestampCorrectionID)

	if result.RowsAffected == 0 {
		return model.TimestampCorrection{}, ErrTimestampNotFound
	}

	return item, result.Error
}

func (r *Timestamp) TimestampCorrectionFindByTimestampID(timestampID uint) ([]model.TimestampCorrection, error) {
	db, err := r.env.DatabaseManager.GetConnection()
	if err != nil {
		return nil, err
	}
	defer r.env.DatabaseManager.CloseConnection(db)

	var items []model.TimestampCorrection
	result := db.Find(&items, "timestamp_id = ?", timestampID)

	return items, result.Error
}

func (r *Timestamp) FindYearMonthsWithTimestampsByUserId(userID uint) ([]model.TimestampYearMonthGrouped, error) {
	db, err := r.env.DatabaseManager.GetConnection()
	if err != nil {
		return nil, err
	}
	defer r.env.DatabaseManager.CloseConnection(db)

	var items []model.TimestampYearMonthGrouped

	var count int64
	result := db.Model(&model.Timestamp{}).Where("user_id = ?", userID).Count(&count)

	if count == 0 {
		return items, result.Error
	}

	result = db.Model(&model.Timestamp{}).
		Select("distinct extract(year from coming_timestamp) as year, extract(month from coming_timestamp) as month").
		Where("user_id = ?", userID).
		Scan(&items)

	return items, result.Error
}

func (r *Timestamp) FindYearMonthsWithTimestamps() ([]model.TimestampYearMonthGrouped, error) {
	db, err := r.env.DatabaseManager.GetConnection()
	if err != nil {
		return nil, err
	}
	defer r.env.DatabaseManager.CloseConnection(db)

	var items []model.TimestampYearMonthGrouped

	var count int64
	result := db.Model(&model.Timestamp{}).Count(&count)

	if count == 0 {
		return items, result.Error
	}

	result = db.Model(&model.Timestamp{}).
		Select("distinct extract(year from coming_timestamp) as year, extract(month from coming_timestamp) as month, user_id").
		Scan(&items)

	return items, result.Error
}

func (r *Timestamp) TimestampCorrectionFindByQuery(withUser bool, query string, args ...any) ([]model.TimestampCorrection, error) {
	db, err := r.env.DatabaseManager.GetConnection()
	if err != nil {
		return nil, err
	}
	defer r.env.DatabaseManager.CloseConnection(db)

	var items []model.TimestampCorrection

	result := db
	if withUser {
		result = result.Debug().Preload(clause.Associations)
	}
	result = result.Where(query, args...).Find(&items)
	return items, result.Error
}

func (r *Timestamp) TimestampCorrectionFindOpenByUserIDs(userIDs []uint) ([]model.TimestampCorrection, error) {
	db, err := r.env.DatabaseManager.GetConnection()
	if err != nil {
		return nil, err
	}
	defer r.env.DatabaseManager.CloseConnection(db)

	var items []model.TimestampCorrection

	timestampIDs := db.Model(&model.Timestamp{}).Select("id").Where("user_id IN ?", userIDs)

	result := db.
		Preload(clause.Associations).
		Where("timestamp_id IN (?)", timestampIDs).
		Where("signed_status IS NULL").
		Find(&items)

	return items, result.Error
}

func (r *Timestamp) TimestampCorrectionFindOpenByUserID(userID uint) ([]model.TimestampCorrection, error) {
	return r.TimestampCorrectionFindOpenByUserIDs([]uint{userID})
}
