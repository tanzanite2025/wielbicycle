package repository

import (
	"commerce-platform/internal/domain/loyalty"
	"time"
)

// CreateCheckIn 创建签到记录
func (r *LoyaltyRepository) CreateCheckIn(c *loyalty.CheckIn) error {
	return r.db.Create(c).Error
}

// FindCheckInByUserAndDate 查找用户某天的签到记录
func (r *LoyaltyRepository) FindCheckInByUserAndDate(userID uint, date time.Time) (*loyalty.CheckIn, error) {
	var checkIn loyalty.CheckIn
	checkInDate := date.Format("2006-01-02")

	err := r.db.Where("user_id = ? AND check_in_date = ? AND is_canonical = ?",
		userID, checkInDate, true).First(&checkIn).Error
	if err != nil {
		return nil, err
	}
	return &checkIn, nil
}

func (r *LoyaltyRepository) FindConsecutiveCheckInDaysBeforeDate(userID uint, date time.Time) (int, error) {
	dates, err := r.db.Model(&loyalty.CheckIn{}).Select("check_in_date").
		Where("user_id = ? AND is_canonical = ? AND check_in_date < ?", userID, true, date.Format("2006-01-02")).
		Order("check_in_date DESC").Rows()
	if err != nil {
		return 0, err
	}
	defer func() { _ = dates.Close() }()

	consecutiveDays := 0
	expectedDate := date.AddDate(0, 0, -1)
	for dates.Next() {
		var checkInDate string
		if err := dates.Scan(&checkInDate); err != nil {
			return 0, err
		}
		if checkInDate != expectedDate.Format("2006-01-02") {
			break
		}
		consecutiveDays++
		expectedDate = expectedDate.AddDate(0, 0, -1)
	}
	return consecutiveDays, dates.Err()
}

// FindCheckInsByUserID 查找用户的签到记录
func (r *LoyaltyRepository) FindCheckInsByUserID(userID uint, page, pageSize int) ([]loyalty.CheckIn, int64, error) {
	var checkIns []loyalty.CheckIn
	var total int64

	query := r.db.Model(&loyalty.CheckIn{}).Where("user_id = ? AND is_canonical = ?", userID, true)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	err := query.Order("check_in_date DESC").Offset(offset).Limit(pageSize).Find(&checkIns).Error

	return checkIns, total, err
}
