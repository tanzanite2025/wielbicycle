package admin

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"commerce-platform/internal/domain/media"
	"commerce-platform/internal/domain/setting"
	"commerce-platform/internal/pkg/storage"
	"commerce-platform/internal/repository"
	"commerce-platform/internal/service"
)

func TestGenericSettingsHTTPRejectsInvalidMediaWith400AndNoPartialWrites(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqlDB.Close() })
	require.NoError(t, db.AutoMigrate(&setting.Setting{}, &media.MediaAsset{}, &media.MediaAssetDerivative{}))
	files, err := storage.NewStorageService(&storage.Config{Type: storage.StorageTypeLocal, LocalPath: t.TempDir(), BaseURL: "https://shop.example.test"})
	require.NoError(t, err)
	settings := service.NewSettingService(repository.NewSettingRepository(db), nil, 0)
	settings.ConfigureMediaService(service.NewMediaService(repository.NewMediaRepository(db), files, nil, "https://shop.example.test", 20<<30))
	generic := NewSettingsHandler(service.NewAdminSettingsService(settings))
	for _, entry := range []string{"generic single", "generic batch"} {
		t.Run(entry, func(t *testing.T) {
			payload := map[string]interface{}{}
			if entry == "generic single" {
				payload = map[string]interface{}{"key": "factory_image_url", "value": "/uploads/missing.png", "group": "disguised", "locale": "global", "is_public": true}
			} else {
				payload = map[string]interface{}{"settings": []map[string]interface{}{{"key": "title", "value": "Must roll back", "locale": "en"}, {"key": "avatar_url", "value": "/uploads/missing.png", "locale": "global"}}}
			}
			body, err := json.Marshal(payload)
			require.NoError(t, err)
			response := httptest.NewRecorder()
			context, _ := gin.CreateTestContext(response)
			context.Request = httptest.NewRequestWithContext(t.Context(), http.MethodPut, "/settings", bytes.NewReader(body))
			context.Request.Header.Set("Content-Type", "application/json")
			switch entry {
			case "generic single":
				generic.UpdateSetting(context)
			case "generic batch":
				generic.BatchUpdateSettings(context)
			}
			require.Equal(t, http.StatusBadRequest, response.Code, response.Body.String())
			var count int64
			require.NoError(t, db.Unscoped().Model(&setting.Setting{}).Count(&count).Error)
			require.Zero(t, count)
		})
	}
}
