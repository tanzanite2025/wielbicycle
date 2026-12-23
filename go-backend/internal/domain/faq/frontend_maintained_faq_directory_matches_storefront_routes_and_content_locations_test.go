package faq

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFrontendMaintainedFAQDirectoryMatchesStorefrontOwnershipAndContentLocations(t *testing.T) {
	repositoryRoot := filepath.Join("..", "..", "..", "..")
	data, err := os.ReadFile(filepath.Join(repositoryRoot, "nuxt-i18n", "public", "storefront-route-manifest.json"))
	require.NoError(t, err)
	var manifest struct {
		FrontendMaintainedFAQRoutes []string `json:"frontend_maintained_faq_routes"`
	}
	require.NoError(t, json.Unmarshal(data, &manifest))
	require.ElementsMatch(t, manifest.FrontendMaintainedFAQRoutes, FrontendMaintainedFAQRoutePaths())
	seen := map[string]bool{}
	for _, entry := range FrontendMaintainedFAQPages() {
		require.False(t, seen[entry.RoutePath], "duplicate route %s", entry.RoutePath)
		seen[entry.RoutePath] = true
		_, err := os.Stat(filepath.Join(repositoryRoot, filepath.FromSlash(entry.ContentSource)))
		require.NoError(t, err, "content location for %s", entry.RoutePath)
	}
}
