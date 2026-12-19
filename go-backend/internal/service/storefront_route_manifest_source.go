package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	seodomain "commerce-platform/internal/domain/seo"
)

const storefrontRouteManifestPath = "/storefront-route-manifest.json"

// StorefrontRouteManifestSource loads the current storefront route manifest
// independently of the URL catalog that consumes the same manifest.
type StorefrontRouteManifestSource struct {
	internalBaseURL string
	httpClient      *http.Client
}

func NewStorefrontRouteManifestSource(internalBaseURL string) *StorefrontRouteManifestSource {
	return newStorefrontRouteManifestSource(internalBaseURL, &http.Client{
		Timeout: storefrontRouteCatalogRequestTimeout,
	})
}

func newStorefrontRouteManifestSource(internalBaseURL string, httpClient *http.Client) *StorefrontRouteManifestSource {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: storefrontRouteCatalogRequestTimeout}
	}
	return &StorefrontRouteManifestSource{
		internalBaseURL: strings.TrimRight(strings.TrimSpace(internalBaseURL), "/"),
		httpClient:      httpClient,
	}
}

func (s *StorefrontRouteManifestSource) LoadCurrentStorefrontRouteManifest(ctx context.Context) (seodomain.StorefrontRouteManifest, error) {
	if s == nil {
		return seodomain.StorefrontRouteManifest{}, errors.New("storefront route manifest source is unavailable")
	}
	if ctx == nil {
		ctx = context.Background()
	}

	if path := strings.TrimSpace(os.Getenv("STOREFRONT_ROUTE_MANIFEST_PATH")); path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			return seodomain.StorefrontRouteManifest{}, fmt.Errorf("read storefront route manifest: %w", err)
		}
		return decodeRouteManifest(data)
	}
	if s.internalBaseURL == "" {
		return seodomain.StorefrontRouteManifest{}, errors.New("storefront internal origin is not configured")
	}

	manifestURL := s.internalBaseURL + storefrontRouteManifestPath + "?route_manifest_sync=" + strconv.FormatInt(time.Now().UTC().UnixNano(), 10)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, manifestURL, nil)
	if err != nil {
		return seodomain.StorefrontRouteManifest{}, err
	}
	request.Header.Set("Cache-Control", "no-cache, no-store")
	request.Header.Set("Pragma", "no-cache")
	response, err := s.httpClient.Do(request)
	if err != nil {
		return seodomain.StorefrontRouteManifest{}, fmt.Errorf("fetch storefront route manifest: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return seodomain.StorefrontRouteManifest{}, fmt.Errorf("storefront route manifest returned HTTP %d", response.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, 2*1024*1024))
	if err != nil {
		return seodomain.StorefrontRouteManifest{}, fmt.Errorf("read storefront route manifest: %w", err)
	}
	return decodeRouteManifest(data)
}

func decodeRouteManifest(data []byte) (seodomain.StorefrontRouteManifest, error) {
	var manifest seodomain.StorefrontRouteManifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return manifest, fmt.Errorf("decode storefront route manifest: %w", err)
	}
	if strings.TrimSpace(manifest.Version) == "" {
		return manifest, errors.New("storefront route manifest version is missing")
	}
	return manifest, nil
}
