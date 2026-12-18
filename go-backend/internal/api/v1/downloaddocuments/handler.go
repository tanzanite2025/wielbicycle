package downloaddocuments

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"commerce-platform/internal/pkg/pagination"
	"commerce-platform/internal/service"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	documentService *service.DownloadDocumentService
	mediaService    *service.MediaService
}

func NewHandler(documentService *service.DownloadDocumentService, mediaService *service.MediaService) *Handler {
	return &Handler{documentService: documentService, mediaService: mediaService}
}

func (handler *Handler) List(c *gin.Context) {
	params := pagination.ParsePagination(c)
	page, pageSize := params.Page, params.PageSize
	documents, total, err := handler.documentService.ListPublic(c.Query("locale"), c.Query("category"), page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "download documents unavailable"})
		return
	}
	items := make([]PublicDownloadDocument, 0, len(documents))
	for _, document := range documents {
		items = append(items, PublicDownloadDocument{
			ID:              document.ID,
			Title:           document.Title,
			Summary:         document.Summary,
			Category:        document.Category,
			Locale:          document.Locale,
			Version:         document.Version,
			ApplicableScope: document.ApplicableScope,
			DownloadURL:     fmt.Sprintf("/api/v1/content/downloads/%d/file", document.ID),
			SortOrder:       document.SortOrder,
			PublishedAt:     document.PublishedAt,
			UpdatedAt:       document.UpdatedAt,
		})
	}
	c.JSON(http.StatusOK, gin.H{
		"data":        items,
		"total":       total,
		"page":        page,
		"page_size":   pageSize,
		"total_pages": (total + int64(pageSize) - 1) / int64(pageSize),
	})
}

func (handler *Handler) ServeFile(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.Status(http.StatusNotFound)
		return
	}
	document, err := handler.documentService.GetByID(uint(id))
	if err != nil || document.Status != "published" {
		c.Status(http.StatusNotFound)
		return
	}
	asset, err := handler.mediaService.GetAsset(document.FileAssetID)
	if err != nil || asset.Status != "active" || asset.Visibility != "public" || strings.ToLower(strings.TrimSpace(asset.MediaType)) != "document" || !isPDFMimeType(asset.MimeType) {
		c.Status(http.StatusNotFound)
		return
	}
	file, err := handler.mediaService.OpenAssetFile(c.Request.Context(), asset.ID)
	if err != nil {
		c.Status(http.StatusNotFound)
		return
	}
	if file.RedirectURL != "" {
		c.Redirect(http.StatusTemporaryRedirect, file.RedirectURL)
		return
	}
	if file.ReadCloser == nil {
		c.Status(http.StatusNotFound)
		return
	}
	defer func() { _ = file.ReadCloser.Close() }()
	filename := sanitizeDownloadFilename(file.Filename)
	if filename == "" {
		filename = "download-document.pdf"
	}
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename))
	c.Header("Cache-Control", "public, max-age=300")
	c.Header("X-Content-Type-Options", "nosniff")
	c.DataFromReader(http.StatusOK, file.Size, "application/pdf", file.ReadCloser, nil)
}

func isPDFMimeType(value string) bool {
	return strings.EqualFold(strings.TrimSpace(strings.SplitN(value, ";", 2)[0]), "application/pdf")
}

func sanitizeDownloadFilename(value string) string {
	value = strings.TrimSpace(value)
	value = strings.ReplaceAll(value, "\\", "-")
	value = strings.ReplaceAll(value, "/", "-")
	value = strings.ReplaceAll(value, "\"", "")
	return strings.Map(func(character rune) rune {
		if character < 0x20 || character == 0x7f {
			return '-'
		}
		return character
	}, value)
}

type PublicDownloadDocument struct {
	ID              uint       `json:"id"`
	Title           string     `json:"title"`
	Summary         string     `json:"summary"`
	Category        string     `json:"category"`
	Locale          string     `json:"locale"`
	Version         string     `json:"version"`
	ApplicableScope string     `json:"applicable_scope"`
	DownloadURL     string     `json:"download_url"`
	SortOrder       int        `json:"sort_order"`
	PublishedAt     *time.Time `json:"published_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}
