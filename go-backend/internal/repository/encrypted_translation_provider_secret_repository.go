package repository

import (
	"context"

	"commerce-platform/internal/domain/translation"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/plugin/dbresolver"
)

type EncryptedTranslationProviderSecretRepository struct{ db *gorm.DB }

func NewEncryptedTranslationProviderSecretRepository(db *gorm.DB) *EncryptedTranslationProviderSecretRepository {
	return &EncryptedTranslationProviderSecretRepository{db: db}
}

func (r *EncryptedTranslationProviderSecretRepository) FindByReference(ctx context.Context, reference string) (*translation.EncryptedProviderSecret, error) {
	var secret translation.EncryptedProviderSecret
	// A request starting after a replacement must read the committed primary value.
	result := r.db.WithContext(ctx).Clauses(dbresolver.Write).Where("secret_reference = ?", reference).Limit(1).Find(&secret)
	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &secret, nil
}

func (r *EncryptedTranslationProviderSecretRepository) ReplaceByReference(ctx context.Context, secret *translation.EncryptedProviderSecret) error {
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "secret_reference"}},
		DoUpdates: clause.AssignmentColumns([]string{"encrypted_value", "updated_at"}),
	}).Create(secret).Error
}
