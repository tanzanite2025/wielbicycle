package service

import "commerce-platform/internal/pkg/upload"

const (
	HomeHeroVisualShowcaseTileSetKey              = "home-hero"
	HomeHeroVisualShowcaseMaximumItemCount        = 9
	HomeHeroVisualShowcaseImageDimension          = 600
	HomeMainProductCategoriesTileSetKey           = "home-main-product-categories"
	HomeWheelsetBuildsVisualShowcaseCollectionKey = "home-wheelset-builds"
	HomeWheelsetBuildsMaximumItemCount            = 12
	HomeWheelsetBuildsImageDimension              = 1200
	EditorialVisualShowcaseCollectionKey          = "editorial"
	maxHomeVisualTileItems                        = 100
)

type visualShowcaseCollectionDefinition struct {
	maximumItemCount              int
	uploadSpec                    upload.SpecCode
	defaultImageWidth             int
	defaultImageHeight            int
	exactImageWidth               int
	exactImageHeight              int
	imageAspectRatioWidth         int
	imageAspectRatioHeight        int
	usesProductCatalogImages      bool
	allowsTargetURL               bool
	requiresHomeProductTargetURL  bool
	forcesPublished               bool
	usesImageOnlyItems            bool
	includesUnpublishedInResponse bool
	keepsRequestedLocaleEmpty     bool
	usesFixedPositionSlots        bool
}

var visualShowcaseCollectionDefinitions = map[string]visualShowcaseCollectionDefinition{
	HomeHeroVisualShowcaseTileSetKey: {
		maximumItemCount:              HomeHeroVisualShowcaseMaximumItemCount,
		uploadSpec:                    upload.SpecVisualShowcaseHomeHero,
		defaultImageWidth:             HomeHeroVisualShowcaseImageDimension,
		defaultImageHeight:            HomeHeroVisualShowcaseImageDimension,
		exactImageWidth:               HomeHeroVisualShowcaseImageDimension,
		exactImageHeight:              HomeHeroVisualShowcaseImageDimension,
		imageAspectRatioWidth:         1,
		imageAspectRatioHeight:        1,
		forcesPublished:               true,
		includesUnpublishedInResponse: true,
		keepsRequestedLocaleEmpty:     true,
		usesFixedPositionSlots:        true,
	},
	HomeMainProductCategoriesTileSetKey: {
		maximumItemCount:              maxHomeVisualTileItems,
		usesProductCatalogImages:      true,
		requiresHomeProductTargetURL:  true,
		forcesPublished:               true,
		includesUnpublishedInResponse: false,
	},
	HomeWheelsetBuildsVisualShowcaseCollectionKey: {
		maximumItemCount:       HomeWheelsetBuildsMaximumItemCount,
		uploadSpec:             upload.SpecVisualShowcaseWheelsetBuilds,
		defaultImageWidth:      HomeWheelsetBuildsImageDimension,
		defaultImageHeight:     HomeWheelsetBuildsImageDimension,
		imageAspectRatioWidth:  1,
		imageAspectRatioHeight: 1,
		usesImageOnlyItems:     true,
	},
	EditorialVisualShowcaseCollectionKey: {
		maximumItemCount:       maxHomeVisualTileItems,
		uploadSpec:             upload.SpecVisualShowcaseEditorial,
		defaultImageWidth:      900,
		defaultImageHeight:     1200,
		imageAspectRatioWidth:  3,
		imageAspectRatioHeight: 4,
		allowsTargetURL:        true,
	},
}

func visualShowcaseCollectionDefinitionForKey(collectionKey string) (visualShowcaseCollectionDefinition, bool) {
	definition, exists := visualShowcaseCollectionDefinitions[collectionKey]
	return definition, exists
}
