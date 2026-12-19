package repository

import (
	"testing"
	"time"

	"commerce-platform/internal/domain/auth"
	"commerce-platform/internal/domain/user"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestAuthRefreshTokenSessionRepositoryAtomicallyRotatesEachRefreshTokenOnce(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&user.User{}, &AuthRefreshTokenSession{}))

	account := user.User{Email: "rotation@example.test", Username: "rotation-user", Role: string(auth.RoleUser), Status: "active"}
	require.NoError(t, account.HashPassword("synthetic-test-password"))
	require.NoError(t, db.Create(&account).Error)

	repository := NewAuthRefreshTokenSessionRepository(db)
	issuedAt := time.Now().UTC()
	expiresAt := issuedAt.Add(time.Hour)
	require.NoError(t, repository.CreateRefreshTokenSession(account.ID, account.AuthVersion, "old-token-id", "old-token-hash", auth.TokenAudienceStorefront, issuedAt, expiresAt))

	require.NoError(t, repository.RotateRefreshTokenSession(
		"old-token-id", "old-token-hash", auth.TokenAudienceStorefront, account.ID, account.AuthVersion,
		"new-token-id", "new-token-hash", issuedAt.Add(time.Second), expiresAt,
	))
	require.ErrorIs(t, repository.RotateRefreshTokenSession(
		"old-token-id", "old-token-hash", auth.TokenAudienceStorefront, account.ID, account.AuthVersion,
		"replayed-token-id", "replayed-token-hash", issuedAt.Add(2*time.Second), expiresAt,
	), auth.ErrRefreshTokenSessionInvalid)

	var oldSession AuthRefreshTokenSession
	require.NoError(t, db.Where("token_id = ?", "old-token-id").First(&oldSession).Error)
	require.NotNil(t, oldSession.ConsumedAt)
	require.Equal(t, "new-token-id", oldSession.ReplacedByTokenID)
	var newSession AuthRefreshTokenSession
	require.NoError(t, db.Where("token_id = ?", "new-token-id").First(&newSession).Error)
	require.Nil(t, newSession.ConsumedAt)
}

func TestAuthRefreshTokenSessionRepositoryRevokesRefreshAndAccessTokensTogether(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&user.User{}, &AuthRefreshTokenSession{}))

	account := user.User{Email: "revocation@example.test", Username: "revocation-user", Role: string(auth.RoleUser), Status: "active"}
	require.NoError(t, account.HashPassword("synthetic-test-password"))
	require.NoError(t, db.Create(&account).Error)

	repository := NewAuthRefreshTokenSessionRepository(db)
	issuedAt := time.Now().UTC()
	require.NoError(t, repository.CreateRefreshTokenSession(account.ID, account.AuthVersion, "active-refresh-token", "active-refresh-hash", auth.TokenAudienceStorefront, issuedAt, issuedAt.Add(time.Hour)))
	require.NoError(t, repository.CreateRefreshTokenSession(account.ID, account.AuthVersion, "consumed-refresh-token", "consumed-refresh-hash", auth.TokenAudienceStorefront, issuedAt, issuedAt.Add(time.Hour)))
	consumedAt := issuedAt.Add(time.Minute)
	require.NoError(t, db.Model(&AuthRefreshTokenSession{}).Where("token_id = ?", "consumed-refresh-token").Update("consumed_at", consumedAt).Error)

	revokeAt := issuedAt.Add(2 * time.Minute)
	require.NoError(t, repository.RevokeUserAuthSessions(account.ID, revokeAt))

	var updatedUser user.User
	require.NoError(t, db.First(&updatedUser, account.ID).Error)
	require.EqualValues(t, 1, updatedUser.AuthVersion)

	var activeSession AuthRefreshTokenSession
	require.NoError(t, db.Where("token_id = ?", "active-refresh-token").First(&activeSession).Error)
	require.NotNil(t, activeSession.RevokedAt)
	require.True(t, activeSession.RevokedAt.Equal(revokeAt))

	var consumedSession AuthRefreshTokenSession
	require.NoError(t, db.Where("token_id = ?", "consumed-refresh-token").First(&consumedSession).Error)
	require.NotNil(t, consumedSession.RevokedAt)
	require.True(t, consumedSession.RevokedAt.Equal(revokeAt))
}

func TestUserRepositoryBackofficeStatusChangeInvalidatesExistingAccessTokens(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&user.User{}))

	account := user.User{Email: "status@example.test", Username: "status-user", Role: string(auth.RoleSupport), Status: "active"}
	require.NoError(t, account.HashPassword("synthetic-test-password"))
	require.NoError(t, db.Create(&account).Error)

	repository := NewUserRepository(db)
	require.NoError(t, repository.UpdateBackofficeStatus(account.ID, "suspended"))

	updatedAccount, err := repository.FindByID(account.ID)
	require.NoError(t, err)
	require.Equal(t, "suspended", updatedAccount.Status)
	require.EqualValues(t, 1, updatedAccount.AuthVersion)
}

func TestUserRepositoryRejectsZeroAccountIDsInsteadOfSelectingTheFirstAccount(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&user.User{}))

	account := user.User{Email: "zero-id@example.test", Username: "zero-id-user", Role: string(auth.RoleSupport), Status: "active"}
	require.NoError(t, account.HashPassword("synthetic-test-password"))
	require.NoError(t, db.Create(&account).Error)

	repository := NewUserRepository(db)
	foundAccount, err := repository.FindByID(0)
	require.ErrorIs(t, err, gorm.ErrRecordNotFound)
	require.Nil(t, foundAccount)

	lockedAccount, err := repository.FindBackofficeAccountForUpdate(0)
	require.ErrorIs(t, err, gorm.ErrRecordNotFound)
	require.Nil(t, lockedAccount)
}
