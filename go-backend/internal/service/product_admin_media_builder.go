package service

import (
	"fmt"
	"strings"

	"commerce-platform/internal/domain/product"
)

func (s *ProductService) buildProductMedia(input []ProductMediaInput) ([]product.ProductMedia, error) {
	if len(input) == 0 {
		return nil, nil
	}

	items := make([]product.ProductMedia, 0, len(input))
	primaryImageScopes := make(map[string]bool)
	firstVisibleImageIndexByScope := make(map[string]int)
	for index, item := range input {
		mediaType := strings.ToLower(strings.TrimSpace(item.MediaType))
		if mediaType == "" {
			mediaType = "image"
		}
		if mediaType != "image" && mediaType != "video" {
			return nil, fmt.Errorf("%w: unsupported media type %q", ErrProductMediaInvalid, item.MediaType)
		}

		isPrimary := mediaType == "image" && item.IsPrimary
		url := strings.TrimSpace(item.URL)
		if url == "" {
			return nil, fmt.Errorf("%w: media url is required", ErrProductMediaInvalid)
		}

		isVisible := true
		if item.IsVisible != nil {
			isVisible = *item.IsVisible
		}

		mediaScopeKey := adminProductMediaPrimaryScopeKey(item.VariantID)
		if isPrimary {
			if primaryImageScopes[mediaScopeKey] {
				return nil, fmt.Errorf("%w: only one primary image media is allowed per product or SKU", ErrProductMediaInvalid)
			}
			primaryImageScopes[mediaScopeKey] = true
		}
		if mediaType == "image" && isVisible {
			if _, exists := firstVisibleImageIndexByScope[mediaScopeKey]; !exists {
				firstVisibleImageIndexByScope[mediaScopeKey] = len(items)
			}
		}

		id := uint(0)
		if item.ID != nil {
			id = *item.ID
		}
		mediaLocale, err := optionalSupportedLocale(item.Locale)
		if err != nil {
			return nil, fmt.Errorf("%w: media %d locale is invalid: %v", ErrProductMediaInvalid, index+1, err)
		}

		items = append(items, product.ProductMedia{
			ID:               id,
			VariantID:        item.VariantID,
			MediaAssetID:     item.MediaAssetID,
			MediaType:        mediaType,
			URL:              url,
			ThumbnailURL:     strings.TrimSpace(item.ThumbnailURL),
			PosterURL:        strings.TrimSpace(item.PosterURL),
			ImageVariantData: product.ProductMediaImageVariantsJSON(map[string]product.ProductMediaImageVariant{}),
			Alt:              strings.TrimSpace(item.Alt),
			Title:            strings.TrimSpace(item.Title),
			Locale:           mediaLocale,
			SortOrder:        item.SortOrder,
			IsPrimary:        isPrimary,
			IsVisible:        isVisible,
		})

		if items[len(items)-1].SortOrder == 0 && index > 0 {
			items[len(items)-1].SortOrder = index * 10
		}
	}

	for mediaScopeKey, firstImageIndex := range firstVisibleImageIndexByScope {
		if primaryImageScopes[mediaScopeKey] {
			continue
		}
		items[firstImageIndex].IsPrimary = true
	}

	return items, nil
}

func adminProductMediaPrimaryScopeKey(variantID *uint) string {
	if variantID != nil {
		return fmt.Sprintf("variant:%d", *variantID)
	}
	return "product"
}
