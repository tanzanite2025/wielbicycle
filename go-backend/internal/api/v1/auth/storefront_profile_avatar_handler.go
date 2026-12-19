package auth

import (
	"errors"
	"regexp"
	"strings"

	"commerce-platform/internal/pkg/apierror"
	"commerce-platform/internal/pkg/response"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

var storefrontMemberAvatarPresetReferencePattern = regexp.MustCompile(
	`^/member-avatar-presets/[A-Za-z0-9][A-Za-z0-9._-]{0,79}[.](?i:avif|jpeg|jpg|png|webp)$`,
)

type storefrontMemberAvatarUpdateRequest struct {
	Avatar string `json:"avatar"`
}

func normalizeStorefrontMemberAvatarPresetReference(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", nil
	}
	if len(value) > 120 || !storefrontMemberAvatarPresetReferencePattern.MatchString(value) {
		return "", errors.New("choose an avatar from the member avatar presets")
	}
	return value, nil
}

func (h *Handler) UpdateStorefrontMemberAvatar(c *gin.Context) {
	if h == nil || h.authService == nil {
		apierror.RespondInternalError(c, errors.New("authentication service unavailable"))
		return
	}

	var request storefrontMemberAvatarUpdateRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		apierror.RespondBadRequest(c, "Invalid member avatar selection")
		return
	}
	avatar, err := normalizeStorefrontMemberAvatarPresetReference(request.Avatar)
	if err != nil {
		apierror.RespondBadRequest(c, err.Error())
		return
	}

	userID := c.GetUint("user_id")
	if userID == 0 {
		apierror.RespondUnauthorized(c)
		return
	}
	if err := h.authService.UpdateStorefrontMemberAvatar(userID, avatar); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			apierror.RespondNotFound(c, "User")
			return
		}
		apierror.RespondInternalError(c, errors.New("failed to save member avatar"))
		return
	}

	response.Success(c, gin.H{"avatar": avatar})
}
