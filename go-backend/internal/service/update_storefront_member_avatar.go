package service

import (
	"fmt"
)

type storefrontMemberAvatarUpdater interface {
	UpdateStorefrontMemberAvatar(userID uint, avatar string) error
}

func (s *AuthService) UpdateStorefrontMemberAvatar(userID uint, avatar string) error {
	if s == nil || s.userRepo == nil || userID == 0 {
		return fmt.Errorf("%w: storefront member avatar service is unavailable", ErrAuthenticationInfrastructure)
	}

	updater, ok := s.userRepo.(storefrontMemberAvatarUpdater)
	if !ok {
		return fmt.Errorf("%w: storefront member avatar update is unavailable", ErrAuthenticationInfrastructure)
	}
	return updater.UpdateStorefrontMemberAvatar(userID, avatar)
}
