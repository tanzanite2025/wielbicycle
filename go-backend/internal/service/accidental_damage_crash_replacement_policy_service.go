package service

import (
	"commerce-platform/internal/domain/setting"
	"commerce-platform/internal/repository"
)

func NewAccidentalDamageCrashReplacementPolicyService(settings *repository.SettingRepository) *EditableStorefrontPolicyService {
	return &EditableStorefrontPolicyService{
		settings:      settings,
		settingsKey:   setting.AccidentalDamageCrashReplacementPolicyKey,
		settingsGroup: setting.AccidentalDamageCrashReplacementPolicyGroup,
		policyName:    "accidental damage and crash replacement policy",
	}
}
