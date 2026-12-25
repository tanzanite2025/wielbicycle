<template>
  <div class="storefront-home min-h-[100dvh] tz-text-primary">
    <div class="site-header-layout-spacer" aria-hidden="true"></div>
    <HomeHero />
    <HomeWheelsetBenefitsCards />

    <div class="lg:mt-4">
      <HomeDeferredSection
        min-height="8rem"
        module-id="components/home/HomeRideCategoryStrip.vue"
        :section-heading="$t('home.productCategories.heading')"
        :section-description="$t('home.productCategories.description')"
        :loader="loadHomeRideCategoryStrip"
        :root-margin="sectionMountRootMargin"
      />
    </div>

    <HomeDeferredSection
      min-height="26rem"
      module-id="components/home/HomeMainProductCategories.vue"
      section-anchor-id="home-main-product-categories"
      :section-description="$t('home.mainProductCategories.description')"
      :loader="loadHomeMainProductCategories"
      :root-margin="sectionMountRootMargin"
      paginate-cards
    />

    <HomeDeferredSection
      min-height="26rem"
      module-id="components/home/HomeWheelsetBuildsShowcase.vue"
      :loader="loadHomeWheelsetBuildsShowcase"
      :root-margin="sectionMountRootMargin"
    >
      <template #placeholder>
        <VisualShowcaseCollectionSkeleton />
      </template>
    </HomeDeferredSection>

    <HomeDeferredSection
      min-height="18rem"
      module-id="components/home/HomeInteractiveToolsCarousel.vue"
      :loader="loadHomeInteractiveToolsCarousel"
      :root-margin="sectionMountRootMargin"
    />

    <HomeDeferredSection
      min-height="26rem"
      module-id="components/home/HomePurchasePath.vue"
      section-anchor-id="home-buying-path"
      :loader="loadHomePurchasePath"
      :root-margin="sectionMountRootMargin"
    />

    <HomeDeferredSection
      min-height="46rem"
      module-id="components/home/HomeWheelsetStandardsAndBrandPhotos.vue"
      :loader="loadHomeWheelsetStandardsAndBrandPhotos"
      :root-margin="sectionMountRootMargin"
    >
      <template #placeholder>
        <HomeWheelsetStandardsAndBrandPhotosSkeleton />
      </template>
    </HomeDeferredSection>

    <HomeDeferredSection
      min-height="33rem"
      module-id="components/home/HomeShopWithConfidence.vue"
      :loader="loadHomeShopWithConfidence"
      :root-margin="sectionMountRootMargin"
    />

    <HomeDeferredSection
      min-height="30rem"
      module-id="components/home/HomeFeaturesTabs.vue"
      :loader="loadHomeFeaturesTabs"
      :root-margin="sectionMountRootMargin"
    />

    <div class="page-content-shell home-section-shell my-6 lg:my-8">
      <StorefrontPageShareToolbar />
    </div>

    <!-- FAQ Preview Section -->
    <div>
      <div class="page-content-shell home-section-shell home-section-panel">
        <HomeDeferredSection
          min-height="23rem"
          module-id="components/HomeFaqPreview.vue"
          :loader="loadHomeFaqPreview"
          :root-margin="sectionMountRootMargin"
          :max-pages="4"
          :max-items="3"
          wide
          fluid
        />
      </div>
    </div>

    <HomeDeferredSection
      min-height="23rem"
      module-id="components/home/HomeFinalCta.vue"
      :loader="loadHomeFinalCta"
      :root-margin="sectionMountRootMargin"
    />
  </div>
</template>

<script setup lang="ts">
import { onMounted, type Component } from 'vue'
import { useHead } from '#imports'
import StorefrontPageShareToolbar from '~/components/StorefrontPageShareToolbar.vue'
import HomeDeferredSection from '~/components/home/HomeDeferredSection.vue'
import HomeWheelsetStandardsAndBrandPhotosSkeleton from '~/components/home/HomeWheelsetStandardsAndBrandPhotosSkeleton.vue'
import VisualShowcaseCollectionSkeleton from '~/components/visual-showcase/VisualShowcaseCollectionSkeleton.vue'
import HomeHero from '~/components/home/HomeHero.vue'
import HomeWheelsetBenefitsCards from '~/components/home/HomeWheelsetBenefitsCards.vue'
import { usePageMessages } from '~/composables/usePageMessages'
import { useHomePageSeoSettings } from '~/composables/useHomePageSeoSettings'
import { STOREFRONT_NEAR_FOLD_HYDRATION_OPTIONS } from '~/utils/storefrontLoadingPolicy'

type DeferredHomeSectionLoader = () => Promise<{ default: Component }>

const sectionMountRootMargin = STOREFRONT_NEAR_FOLD_HYDRATION_OPTIONS.rootMargin
const loadHomeRideCategoryStrip: DeferredHomeSectionLoader = () => import('~/components/home/HomeRideCategoryStrip.vue')
const loadHomeMainProductCategories: DeferredHomeSectionLoader = () => import('~/components/home/HomeMainProductCategories.vue')
const loadHomeWheelsetBuildsShowcase: DeferredHomeSectionLoader = () => import('~/components/home/HomeWheelsetBuildsShowcase.vue')
const loadHomeInteractiveToolsCarousel: DeferredHomeSectionLoader = () => import('~/components/home/HomeInteractiveToolsCarousel.vue')
const loadHomePurchasePath: DeferredHomeSectionLoader = () => import('~/components/home/HomePurchasePath.vue')
const loadHomeWheelsetStandardsAndBrandPhotos: DeferredHomeSectionLoader = () => import('~/components/home/HomeWheelsetStandardsAndBrandPhotos.vue')
const loadHomeShopWithConfidence: DeferredHomeSectionLoader = () => import('~/components/home/HomeShopWithConfidence.vue')
const loadHomeFeaturesTabs: DeferredHomeSectionLoader = () => import('~/components/home/HomeFeaturesTabs.vue')
const loadHomeFaqPreview: DeferredHomeSectionLoader = () => import('~/components/HomeFaqPreview.vue')
const loadHomeFinalCta: DeferredHomeSectionLoader = () => import('~/components/home/HomeFinalCta.vue')

const homepageLegacySectionHashes = new Set(['#home-buying-path'])
const { seoSettings } = useHomePageSeoSettings()

useHead(() => ({
  ...(seoSettings.value.metaTitle ? { title: seoSettings.value.metaTitle } : {}),
  meta: [
    ...(seoSettings.value.metaDescription
      ? [{ name: 'description', content: seoSettings.value.metaDescription }]
      : []),
    ...(seoSettings.value.metaTitle
      ? [
          { property: 'og:title', content: seoSettings.value.metaTitle },
          { name: 'twitter:title', content: seoSettings.value.metaTitle },
        ]
      : []),
    ...(seoSettings.value.metaDescription
      ? [
          { property: 'og:description', content: seoSettings.value.metaDescription },
          { name: 'twitter:description', content: seoSettings.value.metaDescription },
        ]
      : []),
  ],
}))

onMounted(() => {
  if (!homepageLegacySectionHashes.has(window.location.hash)) return

  window.history.replaceState(
    window.history.state,
    '',
    `${window.location.pathname}${window.location.search}`,
  )

  requestAnimationFrame(() => {
    window.scrollTo({ top: 0, left: 0, behavior: 'auto' })
  })
})

const { locale } = useI18n()
await usePageMessages('home').loadPageMessages(locale.value)
</script>

<style scoped>
.storefront-home :deep(.home-section-shell) {
  width: min(calc(100% - 2rem), 95%);
  padding-inline: 0;
}

.storefront-home :deep(.home-section-panel) {
  box-sizing: border-box;
  padding: clamp(1rem, 1.5vw, 1.5rem);
  border: 0;
  border-radius: 1.25rem;
  background: var(--tz-surface-inset);
  box-shadow:
    0 2px 8px rgb(15 23 42 / 0.06),
    0 16px 32px -24px rgb(15 23 42 / 0.18);
}

@media (min-width: 768px) {
  .storefront-home :deep(.home-section-shell) {
    width: min(calc(100% - 5rem), 95%, 100rem);
  }
}

.storefront-home :deep(.home-section-description) {
  font-size: 0.9375rem;
  line-height: 1.55;
}

@media (min-width: 1024px) {
  .storefront-home :deep(.storefront-section-heading) {
    padding-block-end: 1rem;
  }

  .storefront-home :deep(.storefront-section-heading__copy p) {
    margin-block-start: 0.5rem;
  }

  .storefront-home :deep(.home-ride-category-strip__group) {
    row-gap: 0.75rem;
  }

  .storefront-home :deep(.home-main-product-categories__paged-grid .home-main-product-categories__content) {
    padding-block: 1rem;
    row-gap: 0.75rem;
  }

  .storefront-home :deep(.global-media-rail-carousel__caption) {
    padding-block: 1rem;
    row-gap: 0.5rem;
  }
}
</style>
