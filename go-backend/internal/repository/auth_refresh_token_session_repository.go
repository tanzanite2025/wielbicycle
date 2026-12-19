package repository

import (
	"commerce-platform/internal/domain/auth"
	"commerce-platform/internal/domain/user"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type AuthRefreshTokenSession struct {
	ID                uint       `gorm:"primaryKey"`
	UserID            uint       `gorm:"not null;index"`
	TokenID           string     `gorm:"not null;uniqueIndex"`
	TokenHash         string     `gorm:"not null;uniqueIndex"`
	Audience          string     `gorm:"not null;index"`
	IssuedAt          time.Time  `gorm:"not null"`
	ExpiresAt         time.Time  `gorm:"not null;index"`
	ConsumedAt        *time.Time `gorm:"index"`
	RevokedAt         *time.Time `gorm:"index"`
	ReplacedByTokenID string     `gorm:"index"`
	CreatedAt         time.Time  `gorm:"not null"`
}

func (AuthRefreshTokenSession) TableName() string {
	return "auth_refresh_token_sessions"
}

type AuthRefreshTokenSessionRepository struct {
	db *gorm.DB
}

func NewAuthRefreshTokenSessionRepository(db *gorm.DB) *AuthRefreshTokenSessionRepository {
	return &AuthRefreshTokenSessionRepository{db: db}
}

func (r *AuthRefreshTokenSessionRepository) CreateRefreshTokenSession(userID, authVersion uint, tokenID, tokenHash, audience string, issuedAt, expiresAt time.Time) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var currentUser user.User
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Select("id").Where("id = ? AND status = ? AND auth_version = ?", userID, "active", authVersion).
			First(&currentUser).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return auth.ErrRefreshTokenSessionInvalid
			}
			return err
		}

		return tx.Create(&AuthRefreshTokenSession{
			UserID: userID, TokenID: tokenID, TokenHash: tokenHash, Audience: audience,
			IssuedAt: issuedAt, ExpiresAt: expiresAt, CreatedAt: issuedAt,
		}).Error
	})
}

func (r *AuthRefreshTokenSessionRepository) RotateRefreshTokenSession(oldTokenID, oldTokenHash, audience string, userID, authVersion uint, newTokenID, newTokenHash string, issuedAt, expiresAt time.Time) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var currentUser user.User
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Select("id").Where("id = ? AND status = ? AND auth_version = ?", userID, "active", authVersion).
			First(&currentUser).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return auth.ErrRefreshTokenSessionInvalid
			}
			return err
		}

		var current AuthRefreshTokenSession
		if err := tx.Where("token_id = ? AND token_hash = ? AND user_id = ? AND audience = ?", oldTokenID, oldTokenHash, userID, audience).
			First(&current).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return auth.ErrRefreshTokenSessionInvalid
			}
			return err
		}

		updated := tx.Model(&AuthRefreshTokenSession{}).
			Where("id = ? AND consumed_at IS NULL AND revoked_at IS NULL AND expires_at > ?", current.ID, issuedAt).
			Updates(map[string]any{
				"consumed_at":          issuedAt,
				"replaced_by_token_id": newTokenID,
			})
		if updated.Error != nil {
			return updated.Error
		}
		if updated.RowsAffected != 1 {
			return auth.ErrRefreshTokenSessionInvalid
		}

		return tx.Create(&AuthRefreshTokenSession{
			UserID: userID, TokenID: newTokenID, TokenHash: newTokenHash, Audience: audience,
			IssuedAt: issuedAt, ExpiresAt: expiresAt, CreatedAt: issuedAt,
		}).Error
	})
}

func (r *AuthRefreshTokenSessionRepository) RevokeUserAuthSessions(userID uint, now time.Time) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		updatedUser := tx.Model(&user.User{}).Where("id = ?", userID).
			UpdateColumn("auth_version", gorm.Expr("auth_version + 1"))
		if updatedUser.Error != nil {
			return updatedUser.Error
		}
		if updatedUser.RowsAffected != 1 {
			return gorm.ErrRecordNotFound
		}

		return tx.Model(&AuthRefreshTokenSession{}).
			Where("user_id = ? AND revoked_at IS NULL", userID).
			Update("revoked_at", now).Error
	})
}
