package service

import (
	"context"
	"errors"
	"fmt"
	"mime/multipart"
	"net/url"
	"path"
	"strconv"
	"strings"
	"time"

	"commerce-platform/internal/domain/homevisualtile"
	"commerce-platform/internal/domain/outbox"
	"commerce-platform/internal/pkg/storage"
	"commerce-platform/internal/pkg/upload"
	"commerce-platform/internal/repository"

	"gorm.io/gorm"
)

var (
	ErrHomeVisualTileKeyRequired                  = errors.New("visual showcase key is required")
	ErrHomeVisualTileLocaleRequired               = errors.New("visual showcase locale is required")
	ErrHomeVisualTileItemLimit                    = errors.New("visual showcase item limit exceeded")
	ErrHomeVisualTileTitleRequired                = errors.New("visual showcase item title is required")
	ErrHomeVisualTileAltTextRequired              = errors.New("visual showcase item alt text is required")
	ErrHomeVisualTileImageRequired                = errors.New("visual showcase item image is required")
	ErrHomeVisualTileImageInvalid                 = errors.New("visual showcase item image is not a visual showcase upload")
	ErrHomeVisualTileStorageUnavailable           = errors.New("visual showcase storage is unavailable")
	ErrHomeVisualTileProductRepositoryUnavailable = errors.New("product repository is unavailable")
	ErrHomeVisualTileUploadFileRequired           = errors.New("visual showcase upload file is required")
	ErrHomeVisualTileItemCountInvalid             = errors.New("visual showcase item count is invalid")
	ErrHomeVisualTileImageDimensionsInvalid       = errors.New("visual showcase image dimensions are invalid")
	ErrHomeVisualTileAspectRatioInvalid           = errors.New("visual showcase image aspect ratio is invalid")
	ErrHomeVisualTileTargetInvalid                = errors.New("home main product target must select a category and products")
	ErrHomeVisualTileCollectionUnsupported        = errors.New("visual showcase collection is not registered")
)

const (
	HomeVisualTileStoragePrefix = "visual-showcase"
)

type HomeVisualTileInput struct {
	ImageURL        string
	ThumbnailURL    string
	StorageKey      string
	Title           string
	Caption         string
	AltText         string
	DesktopOrder    int
	MobilePairIndex int
	TargetURL       string
	TargetLabel     string
	LayoutVariant   string
	IsPublished     bool
	Width           int
	Height          int
}

type HomeVisualTileImageUpload struct {
	ImageURL       string     `json:"image_url"`
	ThumbnailURL   string     `json:"thumbnail_url"`
	StorageKey     string     `json:"storage_key"`
	Width          int        `json:"width"`
	Height         int        `json:"height"`
	DraftExpiresAt *time.Time `json:"draft_expires_at,omitempty"`
}

type HomeVisualTilePublishedResult struct {
	Items           []homevisualtile.Tile
	Locale          string
	RequestedLocale string
	Fallback        bool
	ConfiguredCount int64
}

type HomeVisualTileService struct {
	repo     *repository.HomeVisualTileRepository
	products *repository.ProductRepository
	storage  storage.StorageService
	outbox   *repository.OutboxRepository
	siteURL  string
}

func (s *HomeVisualTileService) ConfigureProductRepository(products *repository.ProductRepository) {
	if s == nil {
		return
	}
	s.products = products
}

func NewHomeVisualTileService(repo *repository.HomeVisualTileRepository, storageSvc storage.StorageService, siteURLs ...string) *HomeVisualTileService {
	service := &HomeVisualTileService{repo: repo, storage: storageSvc}
	if len(siteURLs) > 0 {
		service.siteURL = strings.TrimSpace(siteURLs[0])
	}
	if repo != nil {
		repo.ConfigureTransactionalVisualShowcaseImageBindingValidation(service.validateVisualShowcaseImageBindingsWithObjectExistenceUnderTransactionLock)
	}
	return service
}

func (s *HomeVisualTileService) ConfigureObjectCleanupOutbox(repo *repository.OutboxRepository) {
	if s == nil {
		return
	}
	s.outbox = repo
}

func (s *HomeVisualTileService) GetPublishedItems(tileSetKey, locale string) ([]homevisualtile.Tile, error) {
	result, err := s.GetPublishedResult(tileSetKey, locale)
	if err != nil {
		return nil, err
	}
	return result.Items, nil
}

func (s *HomeVisualTileService) GetPublishedResult(tileSetKey, locale string) (*HomeVisualTilePublishedResult, error) {
	key := strings.TrimSpace(tileSetKey)
	normalizedLocale := strings.TrimSpace(locale)
	if key == "" {
		return nil, ErrHomeVisualTileKeyRequired
	}
	definition, supported := visualShowcaseCollectionDefinitionForKey(key)
	if !supported {
		return nil, ErrHomeVisualTileCollectionUnsupported
	}
	if normalizedLocale == "" {
		normalizedLocale = "en"
	}

	publishedOnly := !definition.includesUnpublishedInResponse
	items, err := s.repo.ListItems(key, normalizedLocale, publishedOnly)
	if err != nil {
		return nil, err
	}
	items = normalizeHomeVisualShowcaseItems(key, items)
	configuredCount, err := s.repo.CountItems(key, normalizedLocale, false)
	if err != nil {
		return nil, err
	}
	configuredCount = normalizeHomeVisualShowcaseConfiguredCount(key, configuredCount)
	if shouldUseRequestedHomeVisualTileLocale(
		key,
		normalizedLocale,
		configuredCount,
		len(items),
	) {
		return &HomeVisualTilePublishedResult{
			Items:           items,
			Locale:          normalizedLocale,
			RequestedLocale: normalizedLocale,
			Fallback:        false,
			ConfiguredCount: configuredCount,
		}, nil
	}

	fallbackItems, err := s.repo.ListItems(key, "en", publishedOnly)
	if err != nil {
		return nil, err
	}
	fallbackItems = normalizeHomeVisualShowcaseItems(key, fallbackItems)
	fallbackConfiguredCount, err := s.repo.CountItems(key, "en", false)
	if err != nil {
		return nil, err
	}
	fallbackConfiguredCount = normalizeHomeVisualShowcaseConfiguredCount(key, fallbackConfiguredCount)
	return &HomeVisualTilePublishedResult{
		Items:           fallbackItems,
		Locale:          "en",
		RequestedLocale: normalizedLocale,
		Fallback:        true,
		ConfiguredCount: fallbackConfiguredCount,
	}, nil
}

func shouldUseRequestedHomeVisualTileLocale(
	tileSetKey string,
	locale string,
	configuredCount int64,
	publishedCount int,
) bool {
	definition, supported := visualShowcaseCollectionDefinitionForKey(strings.TrimSpace(tileSetKey))
	if !supported || definition.keepsRequestedLocaleEmpty {
		// Locale-local collections keep missing translations empty. Unsupported
		// collection keys are rejected by the service before this policy is used.
		return true
	}
	if locale == "en" {
		return true
	}
	return configuredCount > 0
}

func (s *HomeVisualTileService) GetAdminItems(tileSetKey, locale string) ([]homevisualtile.Tile, error) {
	key := strings.TrimSpace(tileSetKey)
	normalizedLocale := strings.TrimSpace(locale)
	if key == "" {
		return nil, ErrHomeVisualTileKeyRequired
	}
	if normalizedLocale == "" {
		return nil, ErrHomeVisualTileLocaleRequired
	}
	if _, supported := visualShowcaseCollectionDefinitionForKey(key); !supported {
		return nil, ErrHomeVisualTileCollectionUnsupported
	}
	items, err := s.repo.ListItems(key, normalizedLocale, false)
	if err != nil {
		return nil, err
	}
	return normalizeHomeVisualShowcaseItems(key, items), nil
}

func normalizeHomeVisualShowcaseItems(tileSetKey string, items []homevisualtile.Tile) []homevisualtile.Tile {
	definition, supported := visualShowcaseCollectionDefinitionForKey(strings.TrimSpace(tileSetKey))
	if !supported || len(items) <= definition.maximumItemCount {
		return items
	}
	return items[:definition.maximumItemCount]
}

func normalizeHomeVisualShowcaseConfiguredCount(tileSetKey string, count int64) int64 {
	definition, supported := visualShowcaseCollectionDefinitionForKey(strings.TrimSpace(tileSetKey))
	if !supported || count <= int64(definition.maximumItemCount) {
		return count
	}
	return int64(definition.maximumItemCount)
}

func (s *HomeVisualTileService) UploadAdminImage(
	ctx context.Context,
	tileSetKey string,
	locale string,
	file *multipart.FileHeader,
) (*HomeVisualTileImageUpload, error) {
	key := strings.TrimSpace(tileSetKey)
	normalizedLocale := strings.TrimSpace(locale)
	if key == "" {
		return nil, ErrHomeVisualTileKeyRequired
	}
	if normalizedLocale == "" {
		return nil, ErrHomeVisualTileLocaleRequired
	}
	definition, supported := visualShowcaseCollectionDefinitionForKey(key)
	if !supported {
		return nil, ErrHomeVisualTileCollectionUnsupported
	}
	if definition.usesProductCatalogImages || definition.uploadSpec == "" {
		return nil, ErrHomeVisualTileImageInvalid
	}
	if s == nil || s.storage == nil {
		return nil, ErrHomeVisualTileStorageUnavailable
	}
	if file == nil {
		return nil, ErrHomeVisualTileUploadFileRequired
	}
	if err := upload.ValidateSpecFile(file, string(definition.uploadSpec)); err != nil {
		return nil, err
	}

	width, height, err := upload.ReadImageDimensions(file)
	if err != nil {
		return nil, err
	}
	if err := validateHomeVisualTileDimensionsForTileSet(key, width, height); err != nil {
		return nil, err
	}

	return s.uploadVisualShowcaseDraftImageWithPrecommittedExactKeyReceipt(ctx, key, normalizedLocale, file, width, height)
}

func (s *HomeVisualTileService) persistFailedUploadCompensationWithOwnerAndHistoricalReferenceProtection(ctx context.Context, reference string) error {
	return persistFailedDedicatedPublicUploadCompensationBeforeAttemptingOwnerCheckedCleanup(ctx, s.outbox, s.storage, HomeVisualTileStoragePrefix, objectCleanupResourceHomeVisualTile, outbox.AggregateTypeHomeVisualTileSet, reference, NewObjectStorageCleanupOutboxHandler(nil, nil, s, nil))
}

func (s *HomeVisualTileService) ReplaceAdminItems(
	ctx context.Context,
	tileSetKey string,
	locale string,
	inputs []HomeVisualTileInput,
	loadedVersions ...[]homevisualtile.VisualShowcaseCardVersion,
) ([]homevisualtile.Tile, error) {
	key := strings.TrimSpace(tileSetKey)
	normalizedLocale := strings.TrimSpace(locale)
	if key == "" {
		return nil, ErrHomeVisualTileKeyRequired
	}
	if normalizedLocale == "" {
		return nil, ErrHomeVisualTileLocaleRequired
	}
	if err := validateHomeVisualTileItemCount(key, len(inputs)); err != nil {
		return nil, err
	}

	retainedStorageKeys := make(map[string]struct{}, len(inputs))
	usedHomeHeroDesktopOrders := make(map[int]struct{}, len(inputs))
	items := make([]homevisualtile.Tile, 0, len(inputs))
	for index, input := range inputs {
		item, err := s.buildHomeVisualTile(key, normalizedLocale, index, input, usedHomeHeroDesktopOrders)
		if err != nil {
			return nil, err
		}
		for _, objectKey := range s.dedicatedVisualShowcaseObjectKeysReferencedByItem(item) {
			retainedStorageKeys[objectKey] = struct{}{}
		}
		items = append(items, item)
	}

	if err := s.repo.WithContext(ctx).ReplaceItems(key, normalizedLocale, items, func(tx *gorm.DB, previous []homevisualtile.Tile) error {
		removedKeys := homeVisualTileRemovedStorageKeys(s, previous, retainedStorageKeys)
		if len(removedKeys) == 0 {
			return nil
		}
		if s.outbox == nil {
			return ErrObjectStorageCleanupUnavailable
		}
		aggregateID := key + ":" + normalizedLocale
		event, eventErr := newVisualShowcaseCommittedPlacementRemovalObjectCleanupEvent(aggregateID, removedKeys)
		if eventErr != nil {
			return eventErr
		}
		return s.outbox.WithTx(tx).CreateEvent(event)
	}, loadedVersions...); err != nil {
		return nil, err
	}
	items, err := s.repo.ListItems(key, normalizedLocale, false)
	if err != nil {
		return nil, err
	}
	return normalizeHomeVisualShowcaseItems(key, items), nil
}

// SaveSingleVisualShowcaseAdminItem persists one showcase slot while leaving every other slot untouched.
func (s *HomeVisualTileService) SaveSingleVisualShowcaseAdminItem(
	ctx context.Context,
	tileSetKey string,
	locale string,
	input HomeVisualTileInput,
	loadedVersion ...homevisualtile.VisualShowcaseCardVersion,
) ([]homevisualtile.Tile, error) {
	key := strings.TrimSpace(tileSetKey)
	normalizedLocale := strings.TrimSpace(locale)
	if key == "" {
		return nil, ErrHomeVisualTileKeyRequired
	}
	if normalizedLocale == "" {
		return nil, ErrHomeVisualTileLocaleRequired
	}
	if input.DesktopOrder <= 0 {
		return nil, fmt.Errorf(
			"%w: desktop position must be positive",
			ErrHomeVisualTileItemCountInvalid,
		)
	}

	item, err := s.buildHomeVisualTile(
		key,
		normalizedLocale,
		input.DesktopOrder-1,
		input,
		make(map[int]struct{}),
	)
	if err != nil {
		return nil, err
	}

	retainedStorageKeys := make(map[string]struct{})
	for _, objectKey := range s.dedicatedVisualShowcaseObjectKeysReferencedByItem(item) {
		retainedStorageKeys[objectKey] = struct{}{}
	}
	err = s.repo.WithContext(ctx).SaveSingleVisualShowcaseItem(&item, func(tx *gorm.DB, previous *homevisualtile.Tile) error {
		if previous == nil {
			return nil
		}
		removedKeys := homeVisualTileRemovedStorageKeys(s, []homevisualtile.Tile{*previous}, retainedStorageKeys)
		if len(removedKeys) == 0 {
			return nil
		}
		if s.outbox == nil {
			return ErrObjectStorageCleanupUnavailable
		}
		aggregateID := key + ":" + normalizedLocale
		event, eventErr := newVisualShowcaseCommittedPlacementRemovalObjectCleanupEvent(aggregateID, removedKeys)
		if eventErr != nil {
			return eventErr
		}
		return s.outbox.WithTx(tx).CreateEvent(event)
	}, loadedVersion...)
	if err != nil {
		return nil, err
	}
	items, err := s.repo.ListItems(key, normalizedLocale, false)
	if err != nil {
		return nil, err
	}
	return normalizeHomeVisualShowcaseItems(key, items), nil
}

func (s *HomeVisualTileService) buildHomeVisualTile(
	tileSetKey string,
	locale string,
	index int,
	input HomeVisualTileInput,
	usedDesktopOrders map[int]struct{},
) (homevisualtile.Tile, error) {
	definition, supported := visualShowcaseCollectionDefinitionForKey(tileSetKey)
	if !supported {
		return homevisualtile.Tile{}, ErrHomeVisualTileCollectionUnsupported
	}

	title := strings.TrimSpace(input.Title)
	altText := strings.TrimSpace(input.AltText)
	caption := strings.TrimSpace(input.Caption)
	if definition.usesImageOnlyItems {
		title, caption, altText = "", "", ""
	} else if title == "" {
		return homevisualtile.Tile{}, ErrHomeVisualTileTitleRequired
	} else if altText == "" && !definition.allowsEmptyAltText {
		return homevisualtile.Tile{}, ErrHomeVisualTileAltTextRequired
	}
	imageURL := strings.TrimSpace(input.ImageURL)
	thumbnailURL := strings.TrimSpace(input.ThumbnailURL)
	if thumbnailURL == "" {
		thumbnailURL = imageURL
	}
	if imageURL == "" {
		return homevisualtile.Tile{}, ErrHomeVisualTileImageRequired
	}

	storageKey := ""
	if definition.usesProductCatalogImages {
		if strings.TrimSpace(input.StorageKey) != "" {
			return homevisualtile.Tile{}, ErrHomeVisualTileImageInvalid
		}
		thumbnailURL = imageURL
	} else {
		storageKey = s.visualShowcaseStorageKeyFromInput(input.StorageKey, imageURL)
		if storageKey == "" {
			return homevisualtile.Tile{}, ErrHomeVisualTileImageInvalid
		}
	}

	desktopOrder := input.DesktopOrder
	if desktopOrder <= 0 {
		desktopOrder = index + 1
	}
	if desktopOrder > definition.maximumItemCount {
		return homevisualtile.Tile{}, fmt.Errorf(
			"%w: desktop position must be between 1 and %d",
			ErrHomeVisualTileItemCountInvalid,
			definition.maximumItemCount,
		)
	}
	if _, exists := usedDesktopOrders[desktopOrder]; exists {
		return homevisualtile.Tile{}, fmt.Errorf(
			"%w: duplicate desktop position %d",
			ErrHomeVisualTileItemCountInvalid,
			desktopOrder,
		)
	}
	usedDesktopOrders[desktopOrder] = struct{}{}

	layoutVariant := strings.TrimSpace(input.LayoutVariant)
	if layoutVariant == "" {
		layoutVariant = "standard"
	}
	mobilePairIndex := input.MobilePairIndex
	if mobilePairIndex < 0 {
		mobilePairIndex = 0
	}
	width := input.Width
	height := input.Height
	if definition.usesProductCatalogImages {
		if width <= 0 {
			width = 1
		}
		if height <= 0 {
			height = 1
		}
	} else {
		if width <= 0 {
			width = definition.defaultImageWidth
		}
		if height <= 0 {
			height = definition.defaultImageHeight
		}
	}
	if !definition.usesProductCatalogImages {
		if err := validateHomeVisualTileDimensionsForTileSet(tileSetKey, width, height); err != nil {
			return homevisualtile.Tile{}, err
		}
	}

	targetURL := strings.TrimSpace(input.TargetURL)
	targetLabel := strings.TrimSpace(input.TargetLabel)
	if definition.requiresHomeProductTargetURL && !isValidHomeMainProductTargetURL(targetURL) {
		return homevisualtile.Tile{}, ErrHomeVisualTileTargetInvalid
	}
	if !definition.allowsTargetURL {
		targetURL = ""
		targetLabel = ""
	} else if definition.requiresHomeProductTargetURL {
		targetLabel = ""
	}
	isPublished := input.IsPublished
	if definition.forcesPublished {
		isPublished = true
	}

	return homevisualtile.Tile{
		TileSetKey:      tileSetKey,
		Locale:          locale,
		ImageURL:        imageURL,
		ThumbnailURL:    thumbnailURL,
		StorageKey:      storageKey,
		Title:           title,
		Caption:         caption,
		AltText:         altText,
		DesktopOrder:    desktopOrder,
		MobilePairIndex: mobilePairIndex,
		TargetURL:       targetURL,
		TargetLabel:     targetLabel,
		LayoutVariant:   layoutVariant,
		IsPublished:     isPublished,
		Width:           width,
		Height:          height,
	}, nil
}

func isValidHomeMainProductTargetURL(value string) bool {
	_, valid := homeMainProductIDFromTargetURL(value)
	return valid
}

func homeMainProductIDFromTargetURL(value string) (uint, bool) {
	parsed, err := url.ParseRequestURI(strings.TrimSpace(value))
	if err != nil || parsed.IsAbs() || parsed.Host != "" || parsed.Fragment != "" || !strings.HasPrefix(parsed.Path, "/shop/") || path.Clean(parsed.Path) != parsed.Path {
		return 0, false
	}

	query := parsed.Query()
	if len(query) != 1 || len(query["product_id"]) != 1 {
		return 0, false
	}
	productID, err := strconv.ParseUint(strings.TrimSpace(query.Get("product_id")), 10, 32)
	return uint(productID), err == nil && productID > 0
}

func homeVisualTileRemovedStorageKeys(
	s *HomeVisualTileService,
	previousItems []homevisualtile.Tile,
	retainedStorageKeys map[string]struct{},
) []string {
	removed := make([]string, 0, len(previousItems))
	for _, item := range previousItems {
		for _, storageKey := range s.dedicatedVisualShowcaseObjectKeysReferencedByItem(item) {
			if _, retained := retainedStorageKeys[storageKey]; !retained {
				removed = append(removed, storageKey)
			}
		}
	}
	return normalizeObjectCleanupKeys(removed)
}

func (s *HomeVisualTileService) visualShowcaseStorageKeyFromInput(inputStorageKey string, imageURL string) string {
	if strings.TrimSpace(inputStorageKey) == "" {
		return s.visualShowcaseStorageKeyFromReference(imageURL)
	}
	normalizedStorageKey, hasStorageKey := storage.NormalizeObjectKey(inputStorageKey)
	if !hasStorageKey || !IsHomeVisualTileStorageKey(normalizedStorageKey) {
		return ""
	}

	referencedStorageKey := s.visualShowcaseStorageKeyFromReference(imageURL)
	if referencedStorageKey == "" || referencedStorageKey != normalizedStorageKey {
		return ""
	}
	return normalizedStorageKey
}

func (s *HomeVisualTileService) visualShowcaseStorageKeyFromReference(reference string) string {
	value := strings.TrimSpace(reference)
	if value == "" {
		return ""
	}
	if s != nil && s.storage != nil {
		if key, err := storage.TrustedBusinessMediaReferenceObjectKey(value, s.storage, s.siteURL); err == nil && IsHomeVisualTileStorageKey(key) {
			return key
		}
	}
	return ""
}

func homeVisualTileStoragePrefix(tileSetKey string, locale string) string {
	prefix, ok := storage.NormalizeObjectKey(path.Join(
		HomeVisualTileStoragePrefix,
		normalizeHomeVisualTilePathSegment(tileSetKey, "showcase"),
		normalizeHomeVisualTilePathSegment(locale, "global"),
	))
	if !ok {
		return HomeVisualTileStoragePrefix
	}
	return prefix
}

func normalizeHomeVisualTilePathSegment(value string, fallback string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	var builder strings.Builder
	previousDash := false
	for _, r := range value {
		allowed := (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9')
		if allowed {
			builder.WriteRune(r)
			previousDash = false
			continue
		}
		if r == '-' || r == '_' {
			builder.WriteRune(r)
			previousDash = false
			continue
		}
		if !previousDash {
			builder.WriteByte('-')
			previousDash = true
		}
	}
	normalized := strings.Trim(builder.String(), "-_")
	if normalized == "" {
		return fallback
	}
	return normalized
}

func IsHomeVisualTileStorageKey(key string) bool {
	normalizedKey, ok := storage.NormalizeObjectKey(key)
	return ok && (normalizedKey == HomeVisualTileStoragePrefix || strings.HasPrefix(normalizedKey, HomeVisualTileStoragePrefix+"/"))
}

func validateHomeVisualTileItemCount(tileSetKey string, itemCount int) error {
	definition, supported := visualShowcaseCollectionDefinitionForKey(strings.TrimSpace(tileSetKey))
	if !supported {
		return ErrHomeVisualTileCollectionUnsupported
	}
	if itemCount > definition.maximumItemCount {
		if definition.usesFixedPositionSlots {
			return fmt.Errorf(
				"%w: expected no more than %d items, received %d",
				ErrHomeVisualTileItemCountInvalid,
				definition.maximumItemCount,
				itemCount,
			)
		}
		return ErrHomeVisualTileItemLimit
	}
	return nil
}

func validateHomeVisualTileDimensionsForTileSet(tileSetKey string, width, height int) error {
	key := strings.TrimSpace(tileSetKey)
	definition, supported := visualShowcaseCollectionDefinitionForKey(key)
	if !supported {
		return ErrHomeVisualTileCollectionUnsupported
	}
	if definition.usesProductCatalogImages {
		return nil
	}
	// Older square images and upload receipts can still be saved. New uploads
	// must first pass the 16:9 file validation in UploadAdminImage.
	if key == HomeHeroVisualShowcaseTileSetKey &&
		width == HomeHeroLegacySquareImageDimension && height == HomeHeroLegacySquareImageDimension {
		return nil
	}
	if definition.exactImageWidth > 0 && definition.exactImageHeight > 0 {
		if width != definition.exactImageWidth || height != definition.exactImageHeight {
			return fmt.Errorf(
				"%w: expected %dx%d, received %dx%d",
				ErrHomeVisualTileImageDimensionsInvalid,
				definition.exactImageWidth,
				definition.exactImageHeight,
				width,
				height,
			)
		}
		return nil
	}
	if definition.imageAspectRatioWidth > 0 && definition.imageAspectRatioHeight > 0 {
		if !isValidHomeVisualTileAspectRatio(
			width,
			height,
			definition.imageAspectRatioWidth,
			definition.imageAspectRatioHeight,
		) {
			return homeVisualTileAspectRatioError(tileSetKey, width, height)
		}
	}
	return nil
}

func homeVisualTileAspectRatioError(tileSetKey string, width, height int) error {
	return fmt.Errorf(
		"%w: expected %s, received %dx%d",
		ErrHomeVisualTileAspectRatioInvalid,
		homeVisualTileAspectRatioLabel(tileSetKey),
		width,
		height,
	)
}

func homeVisualTileAspectRatioLabel(tileSetKey string) string {
	definition, supported := visualShowcaseCollectionDefinitionForKey(strings.TrimSpace(tileSetKey))
	if !supported || definition.imageAspectRatioWidth <= 0 || definition.imageAspectRatioHeight <= 0 {
		return "unspecified"
	}
	return strconv.Itoa(definition.imageAspectRatioWidth) + ":" + strconv.Itoa(definition.imageAspectRatioHeight)
}

func isValidHomeVisualTileAspectRatio(width, height, ratioWidth, ratioHeight int) bool {
	return width > 0 && height > 0 && ratioWidth > 0 && ratioHeight > 0 && width*ratioHeight == height*ratioWidth
}
