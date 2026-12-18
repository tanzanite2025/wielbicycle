package repository

import (
	"commerce-platform/internal/domain/downloaddocument"

	"gorm.io/gorm"
)

type DownloadDocumentRepository struct {
	db *gorm.DB
}

func NewDownloadDocumentRepository(db *gorm.DB) *DownloadDocumentRepository {
	return &DownloadDocumentRepository{db: db}
}

func (repository *DownloadDocumentRepository) FindByID(id uint) (*downloaddocument.DownloadDocument, error) {
	var document downloaddocument.DownloadDocument
	if err := repository.db.First(&document, id).Error; err != nil {
		return nil, err
	}
	return &document, nil
}

func (repository *DownloadDocumentRepository) ListPublic(locale, category string, offset, limit int) ([]downloaddocument.DownloadDocument, int64, error) {
	query := repository.db.Model(&downloaddocument.DownloadDocument{}).
		Joins("JOIN media_assets ON media_assets.id = download_documents.file_asset_id AND media_assets.deleted_at IS NULL").
		Where("download_documents.status = ? AND download_documents.locale = ?", "published", locale).
		Where("media_assets.status = ? AND media_assets.visibility = ? AND media_assets.media_type = ?", "active", "public", "document").
		Where("LOWER(media_assets.mime_type) = ? OR LOWER(media_assets.mime_type) LIKE ?", "application/pdf", "application/pdf;%")
	if category != "" {
		query = query.Where("download_documents.category = ?", category)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var documents []downloaddocument.DownloadDocument
	if err := query.Order("sort_order ASC, published_at DESC, id DESC").Offset(offset).Limit(limit).Find(&documents).Error; err != nil {
		return nil, 0, err
	}
	return documents, total, nil
}

func (repository *DownloadDocumentRepository) ListAdmin(page, pageSize int, locale, category, status, search string) ([]downloaddocument.DownloadDocument, int64, error) {
	query := repository.db.Model(&downloaddocument.DownloadDocument{})
	if locale != "" {
		query = query.Where("locale = ?", locale)
	}
	if category != "" {
		query = query.Where("category = ?", category)
	}
	if status != "" {
		query = query.Where("status = ?", status)
	}
	if search != "" {
		like := "%" + search + "%"
		query = query.Where("title ILIKE ? OR summary ILIKE ? OR category ILIKE ?", like, like, like)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var documents []downloaddocument.DownloadDocument
	if err := query.Order("sort_order ASC, updated_at DESC, id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&documents).Error; err != nil {
		return nil, 0, err
	}
	return documents, total, nil
}

func (repository *DownloadDocumentRepository) Create(document *downloaddocument.DownloadDocument) error {
	return repository.db.Create(document).Error
}

func (repository *DownloadDocumentRepository) Update(document *downloaddocument.DownloadDocument) error {
	return repository.db.Save(document).Error
}

func (repository *DownloadDocumentRepository) Delete(id uint) error {
	return repository.db.Delete(&downloaddocument.DownloadDocument{}, id).Error
}
