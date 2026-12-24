package admin

import (
	"errors"
	"net/http"

	"commerce-platform/internal/pkg/response"
	"commerce-platform/internal/pkg/translation"
	"commerce-platform/internal/service"

	"github.com/gin-gonic/gin"
)

func (h *ServiceCenterHandler) GetVolcengineTranslationCredentialStatus(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	status, err := h.translationCredentials.VolcengineCredentialStatus(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取火山引擎翻译凭据状态失败"})
		return
	}
	response.Success(c, status)
}

func (h *ServiceCenterHandler) ReplaceVolcengineTranslationCredentials(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	event := adminAuditEvent{StartedAt: adminAuditStartedAt(), Action: adminAuditActionUpdate, Resource: "volcengine_translation_credentials", Status: adminAuditStatusFailed}
	defer func() { _ = recordAdminAudit(h.auditService, c, event) }()
	var credentials service.VolcengineTranslationCredentials
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16<<10)
	if err := c.ShouldBindJSON(&credentials); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "火山引擎凭据格式有误"})
		return
	}
	status, err := h.translationCredentials.ReplaceVolcengineCredentials(c.Request.Context(), credentials)
	switch {
	case errors.Is(err, service.ErrIncompleteVolcengineCredentials), errors.Is(err, translation.ErrMalformedVolcengineAccessKeyID), errors.Is(err, translation.ErrMalformedVolcengineSecretAccessKey):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, service.ErrTranslationCredentialMasterKeyMissing):
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
	case err != nil:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "保存火山引擎翻译凭据失败"})
	default:
		event.Status = adminAuditStatusSuccess
		response.Success(c, status)
	}
}
