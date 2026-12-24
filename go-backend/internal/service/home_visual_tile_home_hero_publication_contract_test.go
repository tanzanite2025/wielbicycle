package service

import (
	"testing"

	"commerce-platform/internal/domain/homevisualtile"

	"github.com/stretchr/testify/require"
)

func TestHomeHeroVisualShowcasePublishesNewLandscapeAlongsideLegacySquare(t *testing.T) {
	db, service := createDedicatedVisualShowcaseObjectLifecycleTestEnvironment(t)
	require.NoError(t, db.Create(&homevisualtile.Tile{
		TileSetKey:   HomeHeroVisualShowcaseTileSetKey,
		Locale:       "en",
		ImageURL:     "/uploads/visual-showcase/home-hero/en/first.webp",
		StorageKey:   "visual-showcase/home-hero/en/first.webp",
		Title:        "First",
		AltText:      "First image",
		DesktopOrder: 1,
		Width:        600,
		Height:       600,
		IsPublished:  false,
	}).Error)

	landscape := uploadDedicatedVisualShowcaseImageAndCreateSlotInputForLifecycleTest(t, service, 2)
	require.Equal(t, 1600, landscape.Width)
	require.Equal(t, 900, landscape.Height)
	_, err := service.SaveSingleVisualShowcaseAdminItem(t.Context(), HomeHeroVisualShowcaseTileSetKey, "en", landscape)
	require.NoError(t, err)

	result, err := service.GetPublishedResult(HomeHeroVisualShowcaseTileSetKey, "en")
	require.NoError(t, err)
	require.Len(t, result.Items, 2)
	require.Equal(t, "First", result.Items[0].Title)
	require.Equal(t, 600, result.Items[0].Width)
	require.Equal(t, 600, result.Items[0].Height)
	require.Equal(t, landscape.StorageKey, result.Items[1].StorageKey)
	require.Equal(t, 1600, result.Items[1].Width)
	require.Equal(t, 900, result.Items[1].Height)
}
