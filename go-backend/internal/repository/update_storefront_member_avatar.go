package repository

import (
	"commerce-platform/internal/domain/auth"
	"commerce-platform/internal/domain/user"

	"gorm.io/gorm"
)

func (r *UserRepository) UpdateStorefrontMemberAvatar(userID uint, avatar string) error {
	if r == nil || r.db == nil || userID == 0 {
		return gorm.ErrInvalidDB
	}

	result := r.db.Model(&user.User{}).
		Where("id = ? AND LOWER(role) IN ?", userID, []string{
			auth.RoleUser.String(),
			auth.RoleTestUser.String(),
		}).
		Update("avatar", avatar)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
