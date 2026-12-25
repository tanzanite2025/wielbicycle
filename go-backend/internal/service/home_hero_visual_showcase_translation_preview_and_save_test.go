package service

import (
	"context"
	"strings"
	"testing"

	"commerce-platform/internal/domain/homevisualtile"
	"commerce-platform/internal/pkg/locales"
	"commerce-platform/internal/pkg/translation"
	"commerce-platform/internal/repository"

	"github.com/stretchr/testify/require"
)

type recordingHomeHeroCardTranslationProvider struct {
	requests []translation.BatchTextTranslationRequest
}

func (provider *recordingHomeHeroCardTranslationProvider) TranslateTextsToLocales(_ context.Context, request translation.BatchTextTranslationRequest) (map[string][]string, error) {
	provider.requests = append(provider.requests, request)
	results := make(map[string][]string, len(request.TargetLocales))
	for _, locale := range request.TargetLocales {
		for _, text := range request.Texts {
			results[locale] = append(results[locale], locale+" "+text)
		}
	}
	return results, nil
}

func TestHomeHeroVisualShowcaseTranslationPreviewUsesDraftTextAndBatchesFields(t *testing.T) {
	_, service := createDedicatedVisualShowcaseObjectLifecycleTestEnvironment(t)
	provider := &recordingHomeHeroCardTranslationProvider{}
	var sourceCards []HomeHeroTranslationSourceCard
	for position := 1; position <= HomeHeroVisualShowcaseMaximumItemCount; position++ {
		sourceCards = append(sourceCards, HomeHeroTranslationSourceCard{
			DesktopOrder: position, StorageKey: "editor-selected-image", Title: "轮组", Caption: " 检测 ", AltText: "工位",
		})
	}
	sourceCards[0].AltText = " "
	rows, err := service.PreviewHomeHeroCardTranslations(t.Context(), provider, HomeHeroTranslationPreviewRequest{
		SourceLocale: "zh_cn", Cards: sourceCards,
	})
	require.NoError(t, err)
	require.Len(t, provider.requests, 2)
	require.Len(t, provider.requests[0].Texts, 16)
	require.Len(t, provider.requests[1].Texts, 10)
	require.Len(t, rows, (len(locales.EnabledLocaleCodes())-1)*len(sourceCards))
	require.Equal(t, "en 轮组", *rows[0].Text.Title)
	require.Equal(t, "en 检测", *rows[0].Text.Caption)
	require.Nil(t, rows[0].Text.AltText)
	require.Equal(t, "en 工位", *rows[8].Text.AltText)
	items, err := service.GetAdminItems(HomeHeroVisualShowcaseTileSetKey, "en")
	require.NoError(t, err)
	require.Empty(t, items)

	provider.requests = nil
	sourceCards[0].Caption = strings.Repeat("字", 4999)
	_, err = service.PreviewHomeHeroCardTranslations(t.Context(), provider, HomeHeroTranslationPreviewRequest{
		SourceLocale: "zh_cn", Cards: sourceCards[:1],
	})
	require.NoError(t, err)
	require.Len(t, provider.requests, 2)
	require.Equal(t, []string{"轮组"}, provider.requests[0].Texts)
}

func TestHomeHeroVisualShowcaseTranslationSavePreservesTargetImagesAndRollsBackConflicts(t *testing.T) {
	_, service := createDedicatedVisualShowcaseObjectLifecycleTestEnvironment(t)
	verifyHomeHeroTranslationPreservesTargetImagesAndRollsBackConflicts(t, service)
}

func TestPostgreSQLHomeHeroVisualShowcaseTranslationSavePreservesTargetImagesAndRollsBackConflicts(t *testing.T) {
	env, _, _ := createIsolatedPostgreSQLCustomerServiceAttachmentRetirementTestEnvironment(t)
	require.NoError(t, env.db.AutoMigrate(&homevisualtile.Tile{}))
	service := NewHomeVisualTileService(repository.NewHomeVisualTileRepository(env.db), env.storage.StorageService)
	service.ConfigureObjectCleanupOutbox(repository.NewOutboxRepository(env.db))
	verifyHomeHeroTranslationPreservesTargetImagesAndRollsBackConflicts(t, service)
}

func verifyHomeHeroTranslationPreservesTargetImagesAndRollsBackConflicts(t *testing.T, service *HomeVisualTileService) {
	t.Helper()
	source := uploadDedicatedVisualShowcaseImageAndCreateSlotInputForLifecycleTest(t, service, 1)
	source.AltText = ""
	key := HomeHeroVisualShowcaseTileSetKey
	chineseCards, err := service.SaveSingleVisualShowcaseAdminItem(t.Context(), key, "zh_cn", source)
	require.NoError(t, err)
	require.Empty(t, chineseCards[0].AltText)
	target := uploadDedicatedVisualShowcaseImageAndCreateSlotInputForLifecycleTest(t, service, 1)
	target.Caption = "Existing English caption"
	englishCards, err := service.SaveSingleVisualShowcaseAdminItem(t.Context(), key, "en", target)
	require.NoError(t, err)
	unrelated := target
	unrelated.DesktopOrder = 9
	_, err = service.SaveSingleVisualShowcaseAdminItem(t.Context(), key, "en", unrelated)
	require.NoError(t, err)

	preview, err := service.PreviewHomeHeroCardTranslations(t.Context(), &recordingHomeHeroCardTranslationProvider{}, HomeHeroTranslationPreviewRequest{
		SourceLocale: "zh_cn", Cards: []HomeHeroTranslationSourceCard{{DesktopOrder: 1, StorageKey: source.StorageKey, Title: "轮组"}},
	})
	require.NoError(t, err)
	require.False(t, preview[0].Create)
	require.Equal(t, englishCards[0].ID, preview[0].ReviewedItemID)
	require.NotNil(t, preview[0].CurrentText)
	require.Equal(t, target.Caption, *preview[0].CurrentText.Caption)
	require.True(t, preview[1].Create)
	require.Nil(t, preview[1].CurrentText)
	changes := []homevisualtile.VisualShowcaseCardTranslationChange{preview[0].VisualShowcaseCardTranslationChange, preview[1].VisualShowcaseCardTranslationChange}
	changes[1].SourceStorageKey = "changed-source-image"
	require.ErrorIs(t, service.SaveReviewedHomeHeroCardTranslations(t.Context(), changes), repository.ErrVisualShowcaseTranslationSourceImageUnsaved)
	englishCards, err = service.GetAdminItems(key, "en")
	require.NoError(t, err)
	require.Equal(t, target.Title, englishCards[0].Title)
	frenchCards, err := service.GetAdminItems(key, "fr")
	require.NoError(t, err)
	require.Empty(t, frenchCards)
	loadedVersions := []homevisualtile.VisualShowcaseCardVersion{
		{DesktopOrder: 1, ID: englishCards[0].ID, UpdatedAt: englishCards[0].UpdatedAt},
		{DesktopOrder: 9, ID: englishCards[1].ID, UpdatedAt: englishCards[1].UpdatedAt},
	}

	changes[1] = preview[1].VisualShowcaseCardTranslationChange
	require.NoError(t, service.SaveReviewedHomeHeroCardTranslations(t.Context(), changes))

	_, err = service.ReplaceAdminItems(t.Context(), key, "en", []HomeVisualTileInput{target, unrelated}, loadedVersions)
	require.ErrorIs(t, err, repository.ErrVisualShowcaseCardConfigurationStale)
	_, err = service.SaveSingleVisualShowcaseAdminItem(t.Context(), key, "en", target, loadedVersions[0])
	require.ErrorIs(t, err, repository.ErrVisualShowcaseCardConfigurationStale)
	_, err = service.ReplaceAdminItems(t.Context(), key, "fr", nil, []homevisualtile.VisualShowcaseCardVersion{})
	require.ErrorIs(t, err, repository.ErrVisualShowcaseCardConfigurationStale)
	_, err = service.SaveSingleVisualShowcaseAdminItem(t.Context(), key, "fr", source, homevisualtile.VisualShowcaseCardVersion{DesktopOrder: 1})
	require.ErrorIs(t, err, repository.ErrVisualShowcaseCardConfigurationStale)
	_, err = service.SaveSingleVisualShowcaseAdminItem(t.Context(), key, "en", unrelated, loadedVersions[1])
	require.NoError(t, err)

	englishCards, err = service.GetAdminItems(key, "en")
	require.NoError(t, err)
	require.Len(t, englishCards, 2)
	require.Equal(t, "en 轮组", englishCards[0].Title)
	require.Equal(t, target.StorageKey, englishCards[0].StorageKey)
	require.Equal(t, target.Caption, englishCards[0].Caption)
	require.Equal(t, target.AltText, englishCards[0].AltText)
	require.Equal(t, unrelated.Title, englishCards[1].Title)
	frenchCards, err = service.GetPublishedItems(key, "fr")
	require.NoError(t, err)
	require.Len(t, frenchCards, 1)
	require.Equal(t, source.StorageKey, frenchCards[0].StorageKey)
	require.Equal(t, source.ThumbnailURL, frenchCards[0].ThumbnailURL)
	require.Empty(t, frenchCards[0].AltText)
	require.ErrorIs(t, service.SaveReviewedHomeHeroCardTranslations(t.Context(), changes), repository.ErrVisualShowcaseTranslationReviewStale)
}
