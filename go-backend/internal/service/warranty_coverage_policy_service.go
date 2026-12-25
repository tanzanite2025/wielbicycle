package service

import (
	"commerce-platform/internal/domain/setting"
	"commerce-platform/internal/repository"
)

func NewWarrantyCoveragePolicyService(settings *repository.SettingRepository) *EditableStorefrontPolicyService {
	return &EditableStorefrontPolicyService{
		settings:      settings,
		settingsKey:   setting.WarrantyCoveragePolicyKey,
		settingsGroup: setting.WarrantyCoveragePolicyGroup,
		policyName:    "warranty coverage policy",
	}
}
