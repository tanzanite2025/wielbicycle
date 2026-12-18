package service

import (
	"errors"
	"strings"
	"time"

	"commerce-platform/internal/domain/downloaddocument"
	"commerce-platform/internal/repository"

	"gorm.io/gorm"
)

var (
	ErrDownloadDocumentNotFound = errors.New("download document not found")
	ErrDownloadDocumentInvalid  = errors.New("download document is invalid")
)

type DownloadDocumentService struct {
	repository *repository.DownloadDocumentRepository
	media      *MediaService
}

func NewDownloadDocumentService(repository *repository.DownloadDocumentRepository) *DownloadDocumentService {
	return &DownloadDocumentService{repository: repository}
}

func (service *DownloadDocumentService) ConfigureMediaService(mediaService *MediaService) {
	if service == nil {
		return
	}
	service.media = mediaService
}

func (service *DownloadDocumentService) ListPublic(locale, category string, page, pageSize int) ([]downloaddocument.DownloadDocument, int64, error) {
	locale = normalizeDownloadDocumentLocale(locale)
	if locale == "" {
		locale = "en"
	}
	page, pageSize = normalizeDownloadDocumentPagination(page, pageSize)
	return service.repository.ListPublic(locale, strings.TrimSpace(category), (page-1)*pageSize, pageSize)
}

func (service *DownloadDocumentService) ListAdmin(page, pageSize int, locale, category, status, search string) ([]downloaddocument.DownloadDocument, int64, error) {
	page, pageSize = normalizeDownloadDocumentPagination(page, pageSize)
	return service.repository.ListAdmin(page, pageSize, normalizeDownloadDocumentFilter(locale), strings.TrimSpace(category), normalizeDownloadDocumentFilter(status), strings.TrimSpace(search))
}

func (service *DownloadDocumentService) GetByID(id uint) (*downloaddocument.DownloadDocument, error) {
	document, err := service.repository.FindByID(id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrDownloadDocumentNotFound
	}
	return document, err
}

func (service *DownloadDocumentService) Create(document *downloaddocument.DownloadDocument) (*downloaddocument.DownloadDocument, error) {
	if err := validateDownloadDocument(document); err != nil {
		return nil, err
	}
	if err := service.validateFileAsset(document); err != nil {
		return nil, err
	}
	if err := service.repository.Create(document); err != nil {
		return nil, err
	}
	return document, nil
}

func (service *DownloadDocumentService) Update(document *downloaddocument.DownloadDocument) (*downloaddocument.DownloadDocument, error) {
	if err := validateDownloadDocument(document); err != nil {
		return nil, err
	}
	if err := service.validateFileAsset(document); err != nil {
		return nil, err
	}
	if _, err := service.GetByID(document.ID); err != nil {
		return nil, err
	}
	if err := service.repository.Update(document); err != nil {
		return nil, err
	}
	return document, nil
}

func (service *DownloadDocumentService) UpdateStatus(id uint, status string) (*downloaddocument.DownloadDocument, error) {
	document, err := service.GetByID(id)
	if err != nil {
		return nil, err
	}
	document.Status = strings.ToLower(strings.TrimSpace(status))
	if document.Status != "draft" && document.Status != "published" && document.Status != "archived" {
		return nil, ErrDownloadDocumentInvalid
	}
	if document.Status == "published" && document.PublishedAt == nil {
		now := time.Now().UTC()
		document.PublishedAt = &now
	}
	if err := service.repository.Update(document); err != nil {
		return nil, err
	}
	return document, nil
}

func (service *DownloadDocumentService) Delete(id uint) error {
	if _, err := service.GetByID(id); err != nil {
		return err
	}
	return service.repository.Delete(id)
}

func validateDownloadDocument(document *downloaddocument.DownloadDocument) error {
	if document == nil {
		return ErrDownloadDocumentInvalid
	}
	document.Normalize()
	if document.Title == "" || len([]rune(document.Title)) > 240 || document.Category == "" || document.FileAssetID == 0 {
		return ErrDownloadDocumentInvalid
	}
	if document.Status != "draft" && document.Status != "published" && document.Status != "archived" {
		return ErrDownloadDocumentInvalid
	}
	return nil
}

func (service *DownloadDocumentService) validateFileAsset(document *downloaddocument.DownloadDocument) error {
	if service.media == nil {
		return nil
	}
	asset, err := service.media.GetAsset(document.FileAssetID)
	if err != nil || asset.Status != "active" || asset.Visibility != "public" || asset.MediaType != "document" || !isPDFMediaMimeType(asset.MimeType) {
		return ErrDownloadDocumentInvalid
	}
	return nil
}

func isPDFMediaMimeType(value string) bool {
	value = strings.TrimSpace(strings.SplitN(value, ";", 2)[0])
	return strings.EqualFold(value, "application/pdf")
}

func normalizeDownloadDocumentPagination(page, pageSize int) (int, int) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	return page, pageSize
}

func normalizeDownloadDocumentLocale(locale string) string {
	return strings.ReplaceAll(strings.ToLower(strings.TrimSpace(locale)), "-", "_")
}

func normalizeDownloadDocumentFilter(value string) string {
	value = strings.TrimSpace(strings.ToLower(value))
	if value == "all" {
		return ""
	}
	return normalizeDownloadDocumentLocale(value)
}
