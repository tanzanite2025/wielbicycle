package admin

import (
	"errors"
	"net/http"
	"strconv"

	"commerce-platform/internal/domain/downloaddocument"
	"commerce-platform/internal/pkg/pagination"
	"commerce-platform/internal/service"

	"github.com/gin-gonic/gin"
)

type DownloadDocumentHandler struct {
	service *service.DownloadDocumentService
}

func NewDownloadDocumentHandler(documentService *service.DownloadDocumentService) *DownloadDocumentHandler {
	return &DownloadDocumentHandler{service: documentService}
}

func (handler *DownloadDocumentHandler) List(c *gin.Context) {
	params := pagination.ParsePagination(c)
	page, pageSize := params.Page, params.PageSize
	documents, total, err := handler.service.ListAdmin(page, pageSize, c.Query("locale"), c.Query("category"), c.Query("status"), c.Query("search"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "download documents unavailable"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"documents": documents, "pagination": gin.H{"page": page, "page_size": pageSize, "total": total, "total_pages": (total + int64(pageSize) - 1) / int64(pageSize)}})
}

func (handler *DownloadDocumentHandler) Get(c *gin.Context) {
	id, ok := parseDownloadDocumentID(c)
	if !ok {
		return
	}
	document, err := handler.service.GetByID(id)
	if err != nil {
		respondDownloadDocumentServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"document": document})
}

func (handler *DownloadDocumentHandler) Create(c *gin.Context) {
	var document downloaddocument.DownloadDocument
	if err := c.ShouldBindJSON(&document); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	created, err := handler.service.Create(&document)
	if err != nil {
		respondDownloadDocumentServiceError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"document": created})
}

func (handler *DownloadDocumentHandler) Update(c *gin.Context) {
	id, ok := parseDownloadDocumentID(c)
	if !ok {
		return
	}
	var document downloaddocument.DownloadDocument
	if err := c.ShouldBindJSON(&document); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	document.ID = id
	updated, err := handler.service.Update(&document)
	if err != nil {
		respondDownloadDocumentServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"document": updated})
}

func (handler *DownloadDocumentHandler) UpdateStatus(c *gin.Context) {
	id, ok := parseDownloadDocumentID(c)
	if !ok {
		return
	}
	var request struct {
		Status string `json:"status"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	updated, err := handler.service.UpdateStatus(id, request.Status)
	if err != nil {
		respondDownloadDocumentServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"document": updated})
}

func (handler *DownloadDocumentHandler) Delete(c *gin.Context) {
	id, ok := parseDownloadDocumentID(c)
	if !ok {
		return
	}
	if err := handler.service.Delete(id); err != nil {
		respondDownloadDocumentServiceError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func parseDownloadDocumentID(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid download document id"})
		return 0, false
	}
	return uint(id), true
}

func respondDownloadDocumentServiceError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrDownloadDocumentNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "download document not found"})
	case errors.Is(err, service.ErrDownloadDocumentInvalid):
		c.JSON(http.StatusBadRequest, gin.H{"error": "download document is invalid"})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "download document operation failed"})
	}
}
