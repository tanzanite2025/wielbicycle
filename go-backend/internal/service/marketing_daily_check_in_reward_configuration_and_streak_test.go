package service

import (
	"testing"
	"time"

	"commerce-platform/internal/domain/loyalty"
	"commerce-platform/internal/repository"

	"github.com/stretchr/testify/require"
)

func TestDailyCheckInRewardsUseConfiguredConsecutiveCalendarDays(t *testing.T) {
	db, marketing := newTestMarketingService(t)
	require.NoError(t, db.AutoMigrate(&loyalty.CheckIn{}, &loyalty.UserLoyalty{}, &loyalty.LoyaltyTransaction{}))
	program := NewLoyaltyProgramService(repository.NewLoyaltyProgramRepository(db))
	marketing.ConfigureLoyaltyProgram(program)
	config := LoyaltyProgramConfigInput{
		Enabled: true, Currency: "USD",
		CheckInBasePoints: 10, CheckInStreakIntervalDays: 2,
		CheckInStreakBonusPoints: 5, CheckInMaxPoints: 14,
	}
	_, err := program.Update(config)
	require.NoError(t, err)
	today := time.Now()
	yesterday := today.AddDate(0, 0, -1).Format("2006-01-02")
	threeDaysAgo := today.AddDate(0, 0, -3).Format("2006-01-02")
	require.NoError(t, db.Create(&[]loyalty.CheckIn{
		{UserID: 1, CheckInDate: yesterday, PointsEarned: 10, ConsecutiveDays: 1},
		{UserID: 2, CheckInDate: threeDaysAgo, PointsEarned: 10, ConsecutiveDays: 9},
		{UserID: 3, CheckInDate: yesterday, PointsEarned: 10, ConsecutiveDays: 9},
		{UserID: 3, CheckInDate: threeDaysAgo, PointsEarned: 10, ConsecutiveDays: 8},
	}).Error)

	for _, checkIn := range []struct {
		userID uint
		points int
		days   int
	}{{1, 14, 2}, {2, 10, 1}, {3, 14, 2}} {
		points, err := marketing.CheckIn(checkIn.userID)
		require.NoError(t, err)
		require.Equal(t, checkIn.points, points)
		record, err := repository.NewLoyaltyRepository(db).FindCheckInByUserAndDate(checkIn.userID, today)
		require.NoError(t, err)
		require.Equal(t, checkIn.days, record.ConsecutiveDays)
	}
	_, err = marketing.CheckIn(1)
	require.ErrorContains(t, err, "already checked in")

	config.CheckInBasePoints = 0
	_, err = program.Update(config)
	require.NoError(t, err)
	points, err := marketing.CheckIn(4)
	require.NoError(t, err)
	require.Zero(t, points)
	record, err := repository.NewLoyaltyRepository(db).FindCheckInByUserAndDate(4, today)
	require.NoError(t, err)
	require.Equal(t, 1, record.ConsecutiveDays)
	var transactions int64
	require.NoError(t, db.Model(&loyalty.LoyaltyTransaction{}).Where("user_id = ?", 4).Count(&transactions).Error)
	require.Zero(t, transactions)

	config.Enabled = false
	_, err = program.Update(config)
	require.NoError(t, err)
	_, err = marketing.CheckIn(5)
	require.ErrorContains(t, err, "daily check-in rewards are not enabled")
	_, err = repository.NewLoyaltyRepository(db).FindCheckInByUserAndDate(5, today)
	require.True(t, repository.IsRecordNotFound(err))
}

func TestPublicMemberLevelReadDoesNotCreateDefaultDiscounts(t *testing.T) {
	db, marketing := newTestMarketingService(t)

	levels, err := marketing.ListConfiguredMemberLevels()
	require.NoError(t, err)
	require.Empty(t, levels)
	var levelCount int64
	require.NoError(t, db.Model(&loyalty.MemberLevel{}).Count(&levelCount).Error)
	require.Zero(t, levelCount)
}
