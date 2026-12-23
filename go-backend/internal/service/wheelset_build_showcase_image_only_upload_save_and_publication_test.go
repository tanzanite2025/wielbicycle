package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestWheelsetBuildImageCanBeUploadedSavedAndPublishedWithoutCopy(t *testing.T) {
	_, service := createDedicatedVisualShowcaseObjectLifecycleTestEnvironment(t)
	const key = HomeWheelsetBuildsVisualShowcaseCollectionKey
	file := multipartFileHeader(t, "wheelset.png", "image/png", testOpaquePNG(t, 600, 600))
	image, err := service.UploadAdminImage(t.Context(), key, "en", file)
	require.NoError(t, err)
	placement := HomeVisualTileInput{ImageURL: image.ImageURL, StorageKey: image.StorageKey, Width: image.Width, Height: image.Height}
	for _, published := range []bool{false, true} {
		placement.IsPublished = published
		saved, err := service.ReplaceAdminItems(t.Context(), key, "en", []HomeVisualTileInput{placement})
		require.NoError(t, err)
		require.Len(t, saved, 1)
		require.Equal(t, published, saved[0].IsPublished)
		require.Empty(t, saved[0].Title)
		require.Empty(t, saved[0].Caption)
		require.Empty(t, saved[0].AltText)
		visible, err := service.GetPublishedItems(key, "en")
		require.NoError(t, err)
		if published {
			require.Len(t, visible, 1)
			require.Equal(t, image.ImageURL, visible[0].ImageURL)
		} else {
			require.Empty(t, visible)
		}
	}
	_, err = service.ReplaceAdminItems(t.Context(), HomeHeroVisualShowcaseTileSetKey, "en", []HomeVisualTileInput{placement})
	require.ErrorIs(t, err, ErrHomeVisualTileTitleRequired)
}
