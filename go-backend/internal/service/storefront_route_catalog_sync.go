package service

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	seodomain "commerce-platform/internal/domain/seo"
	"commerce-platform/internal/pkg/locales"
)

func (s *StorefrontRouteCatalogService) Sync(ctx context.Context) (StorefrontRouteCatalogSyncSummary, error) {
	if s == nil || s.repository == nil {
		return StorefrontRouteCatalogSyncSummary{}, errors.New("storefront route catalog service is unavailable")
	}
	releaseOperation, err := s.beginCatalogOperation()
	if err != nil {
		return StorefrontRouteCatalogSyncSummary{}, err
	}
	defer releaseOperation()
	if ctx == nil {
		ctx = context.Background()
	}

	manifest, err := s.loadManifest(ctx)
	if err != nil {
		return StorefrontRouteCatalogSyncSummary{}, err
	}

	summary := StorefrontRouteCatalogSyncSummary{ManifestVersion: manifest.Version}
	entries := make([]seodomain.StorefrontRouteCatalogEntry, 0, len(manifest.Routes)*len(locales.EnabledLocaleCodes()))
	entries = append(entries, buildManifestRouteCatalogEntries(manifest, &summary)...)

	productEntries, err := s.buildProductRouteCatalogEntries(ctx, &summary)
	if err != nil {
		return StorefrontRouteCatalogSyncSummary{}, err
	}
	entries = append(entries, productEntries...)

	blogEntries, err := s.buildBlogRouteCatalogEntries(&summary)
	if err != nil {
		return StorefrontRouteCatalogSyncSummary{}, err
	}
	entries = append(entries, blogEntries...)

	markDuplicatePaths(entries)
	for _, entry := range entries {
		if entry.DuplicateGroupKey != "" {
			summary.Duplicates++
		}
	}

	sort.Slice(entries, func(i, j int) bool {
		if entries[i].Locale != entries[j].Locale {
			return entries[i].Locale < entries[j].Locale
		}
		return entries[i].Path < entries[j].Path
	})

	if err := s.repository.UpsertSnapshot(entries, time.Now().UTC()); err != nil {
		return StorefrontRouteCatalogSyncSummary{}, fmt.Errorf("save storefront route catalog snapshot: %w", err)
	}
	if s.issueReconciler != nil {
		if err := s.issueReconciler.ReconcileCatalog(ctx); err != nil {
			return StorefrontRouteCatalogSyncSummary{}, fmt.Errorf("reconcile storefront URL issues after sync: %w", err)
		}
	}
	summary.Entries = len(entries)
	return summary, nil
}

func (s *StorefrontRouteCatalogService) loadManifest(ctx context.Context) (seodomain.StorefrontRouteManifest, error) {
	if s == nil {
		return seodomain.StorefrontRouteManifest{}, errors.New("storefront route catalog service is unavailable")
	}
	source := s.manifestSource
	if source == nil {
		source = newStorefrontRouteManifestSource(s.internalBaseURL, s.httpClient)
	}
	return source.LoadCurrentStorefrontRouteManifest(ctx)
}

func markDuplicatePaths(entries []seodomain.StorefrontRouteCatalogEntry) {
	groups := make(map[string][]int)
	for index, entry := range entries {
		key := entry.Locale + "\x00" + entry.Path
		groups[key] = append(groups[key], index)
	}
	for key, indexes := range groups {
		if len(indexes) < 2 {
			continue
		}
		groupKey := "path:" + key
		for _, index := range indexes {
			entries[index].DuplicateGroupKey = groupKey
			if entries[index].EntryStatus == seodomain.RouteEntryStatusActive {
				entries[index].EntryStatus = seodomain.RouteEntryStatusDuplicate
			}
		}
	}
}
