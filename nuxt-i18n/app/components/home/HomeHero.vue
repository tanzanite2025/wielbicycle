<template>
  <section class="home-hero bg-transparent tz-text-primary">
    <div
      class="page-content-shell px-0 md:px-4 pb-6 pt-1 sm:pt-2 lg:px-6 lg:pb-12 lg:pt-6"
      :class="{ 'home-hero__shell--full-width': showDesktopHero }"
    >
      <div class="flex flex-col items-center text-center">
        <div class="home-hero__content mt-3 grid w-full gap-7 sm:mt-5 lg:mt-2" :class="showDesktopHero ? 'lg:gap-y-3' : 'lg:gap-y-11'">
          <div
            ref="desktopHeroCarousel"
            :class="{
              'home-hero__desktop-carousel': showDesktopHero,
              'home-hero__desktop-carousel--with-previews': showDesktopHero && (desktopHeroImagePreviews.length > 0 || !activeDesktopHeroImage),
            }"
          >
            <div
              ref="heroPresentation"
              class="home-hero__presentation"
              :class="{ 'home-hero__presentation--with-banner': showDesktopHero }"
              :aria-busy="isDesktopHeroBannerLoading || undefined"
            >
              <div
                v-if="showDesktopHeroBannerPlaceholder"
                class="home-hero__banner-skeleton"
                :class="{ 'home-hero__banner-skeleton--loading': isDesktopHeroBannerLoading }"
                aria-hidden="true"
              />
              <StorefrontImage
                v-if="showDesktopHero && activeDesktopHeroImage"
                :key="activeDesktopHeroImage.src"
                :src="activeDesktopHeroImage.src"
                :alt="activeDesktopHeroImage.altText"
                preset="hero"
                sizes="xs:100vw lg:50vw"
                densities="1x"
                loading="eager"
                :fetchpriority="selectedDesktopHeroImageId ? 'auto' : 'high'"
                :preload="!selectedDesktopHeroImageId"
                class="home-hero__banner-image"
                @load="markDesktopHeroImageComplete"
                @error="markDesktopHeroImageComplete"
              />

              <div class="home-hero__copy flex min-w-0 flex-col items-center px-2">
                <div class="mb-4 flex items-center justify-center gap-2.5 text-base font-medium leading-tight tz-text-primary sm:gap-3 sm:text-lg lg:mb-2">
                  <span class="welcome-hand-wave inline-flex shrink-0" aria-hidden="true">
                    <Icon
                      name="lucide:hand"
                      class="h-7 w-7 text-[#059669] sm:h-8 sm:w-8"
                    />
                  </span>
                  <span>{{ welcomeText }}</span>
                </div>
                <h1 class="text-xl font-semibold leading-[1.05] tracking-tight sm:text-3xl lg:text-4xl">
                  <template v-if="heroTitle.accent">
                    {{ heroTitle.before }}<span class="home-hero__title-accent text-[#059669]">{{ heroTitle.accent }}</span>{{ heroTitle.after }}
                  </template>
                  <template v-else>
                    {{ heroTitle.full }}
                  </template>
                </h1>
                <p class="home-hero__subtitle home-section-description mt-3 max-w-2xl tz-text-secondary lg:mt-4">
                  {{ t('home.hero.subtitle') }}
                </p>

                <div class="home-hero__actions mt-5 flex w-full flex-row items-center justify-center gap-2 sm:w-auto sm:gap-3 lg:mt-4 lg:flex-wrap">
                  <NuxtLink
                    :to="localePath('/shop')"
                    class="premium-button premium-button--active home-hero__cta inline-flex min-w-0 flex-1 items-center justify-center sm:w-auto sm:flex-none"
                  >
                    <Icon name="lucide:search" class="mr-2 h-4 w-4" aria-hidden="true" />
                    {{ t('home.hero.cta.findWheelset') }}
                  </NuxtLink>
                  <NuxtLink
                    :to="`${localePath('/shop/flagship-products/carbon-wheelset')}#shop-category-products`"
                    class="premium-button home-hero__cta inline-flex min-w-0 flex-1 items-center justify-center sm:w-auto sm:flex-none"
                  >
                    <Icon name="lucide:eye" class="mr-2 h-4 w-4" aria-hidden="true" />
                    {{ t('home.hero.cta.shopBestSellers') }}
                  </NuxtLink>
                </div>
              </div>
            </div>

            <template v-if="showDesktopHero">
              <button
                v-for="preview in desktopHeroImagePreviews"
                :key="preview.position"
                type="button"
                class="home-hero__image-preview"
                :class="[
                  `home-hero__image-preview--${preview.position}`,
                  { 'home-hero__banner-skeleton--loading': !desktopHeroPreviewLoadStates.has(preview.image.src) },
                ]"
                :aria-label="t('home.hero.dotAriaLabel', { index: preview.index + 1 })"
                @click="selectedDesktopHeroImageId = preview.image.id"
              >
                <StorefrontImage
                  :key="preview.image.src"
                  :src="preview.image.src"
                  alt=""
                  preset="hero"
                  sizes="xs:100vw lg:50vw"
                  densities="1x"
                  loading="eager"
                  fetchpriority="low"
                  class="home-hero__image-preview-photo"
                  :class="{ 'home-hero__image-preview-photo--loaded': desktopHeroPreviewLoadStates.get(preview.image.src) === 'loaded' }"
                  :data-hero-preview-source="preview.image.src"
                  @load="desktopHeroPreviewLoadStates.set(preview.image.src, 'loaded')"
                  @error="desktopHeroPreviewLoadStates.set(preview.image.src, 'failed')"
                />
              </button>
              <template v-if="!activeDesktopHeroImage">
                <div
                  v-for="position in ['previous', 'next']"
                  :key="position"
                  class="home-hero__image-preview home-hero__image-preview--placeholder"
                  :class="[
                    `home-hero__image-preview--${position}`,
                    { 'home-hero__banner-skeleton--loading': isDesktopHeroBannerLoading },
                  ]"
                  aria-hidden="true"
                />
              </template>
            </template>
          </div>

          <div v-if="!showDesktopHero || activeDesktopHeroImage || heroVisualNotice" class="home-hero__media relative w-full min-w-0">
            <HomeHeroVisualShowcaseMobileCarousel
              v-if="!showDesktopHero"
              :items="homeHeroVisualShowcaseItems"
              :ariaLabel="t('home.hero.stackAriaLabel')"
              :previous-label="t('home.brandPhotoCarousel.lightboxPreviousImage')"
              :next-label="t('home.brandPhotoCarousel.lightboxNextImage')"
            />

            <template v-else-if="activeDesktopHeroImage">
              <div
                v-if="desktopHeroImages.length > 1"
                class="tz-carousel-pagination"
                role="group"
                :aria-label="t('home.hero.stackAriaLabel')"
              >
                <button
                  v-for="(image, index) in desktopHeroImages"
                  :key="image.id"
                  type="button"
                  class="tz-carousel-pagination__dot"
                  :class="{ 'is-active': image.id === activeDesktopHeroImage.id }"
                  :aria-pressed="image.id === activeDesktopHeroImage.id"
                  :aria-label="t('home.hero.dotAriaLabel', { index: index + 1 })"
                  @click="selectedDesktopHeroImageId = image.id"
                />
              </div>
              <div v-if="activeDesktopHeroImage.title || activeDesktopHeroImage.caption" aria-live="polite">
                <p v-if="activeDesktopHeroImage.title">{{ activeDesktopHeroImage.title }}</p>
                <p v-if="activeDesktopHeroImage.caption">{{ activeDesktopHeroImage.caption }}</p>
              </div>
            </template>

            <StorefrontDataNotice
              v-if="heroVisualNotice"
              class="home-hero__visual-notice"
              :tone="heroVisualNotice.tone"
              :title="heroVisualNotice.title"
              :description="heroVisualNotice.description"
              :role="heroVisualNotice.role"
              compact
            >
              <template v-if="showHeroVisualRetry" #actions>
                <button
                  type="button"
                  class="storefront-data-notice-action"
                  :disabled="homeHeroVisualShowcasePending"
                  @click="retryHomeHeroVisualShowcase"
                >
                  <Icon name="lucide:refresh-cw" aria-hidden="true" />
                  {{ t('common.retry') }}
                </button>
              </template>
            </StorefrontDataNotice>
          </div>

        </div>

      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, useI18n, useLocalePath, useRequestHeaders, useState } from '#imports'
import StorefrontDataNotice from '~/components/StorefrontDataNotice.vue'
import StorefrontImage from '~/components/StorefrontImage.vue'
import HomeHeroVisualShowcaseMobileCarousel from '~/components/home/HomeHeroVisualShowcaseMobileCarousel.vue'
import { useHomeHeroVisualShowcase } from '~/composables/useHomeHeroVisualShowcase'
import { isStorefrontMobileUserAgent } from '~/utils/storefrontLoadingPolicy'

const { t } = useI18n()
const localePath = useLocalePath()
const {
  homeHeroVisualShowcaseItems,
  homeHeroVisualShowcaseSource,
  homeHeroVisualShowcasePending,
  refreshHomeHeroVisualShowcase,
} = await useHomeHeroVisualShowcase()
const showDesktopHero = useState(
  'home-hero-show-desktop',
  () => !isStorefrontMobileUserAgent(useRequestHeaders(['user-agent'])['user-agent']),
)
const desktopHeroImages = computed(() => homeHeroVisualShowcaseItems.value.filter(image => image.src))
const selectedDesktopHeroImageId = ref('')
const activeDesktopHeroImageIndex = computed(() =>
  Math.max(0, desktopHeroImages.value.findIndex(image => image.id === selectedDesktopHeroImageId.value)),
)
const activeDesktopHeroImage = computed(() => desktopHeroImages.value[activeDesktopHeroImageIndex.value])
const desktopHeroImagePreviews = computed(() => {
  const images = desktopHeroImages.value
  if (images.length < 2) return []

  const activeIndex = activeDesktopHeroImageIndex.value
  const previousIndex = (activeIndex + images.length - 1) % images.length
  const nextIndex = (activeIndex + 1) % images.length
  return [
    { position: 'previous', index: previousIndex, image: images[previousIndex]! },
    { position: 'next', index: nextIndex, image: images[nextIndex]! },
  ]
})
const heroPresentation = ref<HTMLElement | null>(null)
const desktopHeroCarousel = ref<HTMLElement | null>(null)
const desktopHeroPreviewLoadStates = ref(new Map<string, 'loaded' | 'failed'>())
const completedDesktopHeroImageSource = ref('')
const isDesktopHeroBannerLoading = computed(() => showDesktopHero.value && (
  homeHeroVisualShowcaseSource.value === 'loading'
  || Boolean(activeDesktopHeroImage.value && activeDesktopHeroImage.value.src !== completedDesktopHeroImageSource.value)
))
const showDesktopHeroBannerPlaceholder = computed(() => showDesktopHero.value && (
  !activeDesktopHeroImage.value || isDesktopHeroBannerLoading.value
))

const markDesktopHeroImageComplete = (event: Event) => {
  if (event.target === heroPresentation.value?.querySelector('.home-hero__banner-image')) {
    completedDesktopHeroImageSource.value = activeDesktopHeroImage.value?.src ?? ''
  }
}

onMounted(() => {
  const image = heroPresentation.value?.querySelector<HTMLImageElement>('.home-hero__banner-image')
  if (image?.complete && image.currentSrc) {
    completedDesktopHeroImageSource.value = activeDesktopHeroImage.value?.src ?? ''
  }

  desktopHeroCarousel.value?.querySelectorAll<HTMLImageElement>('[data-hero-preview-source]').forEach((preview) => {
    const source = preview.dataset.heroPreviewSource
    if (source && preview.complete && preview.naturalWidth > 0) {
      desktopHeroPreviewLoadStates.value.set(source, 'loaded')
    }
  })
})

const welcomeText = computed(() => {
  const translated = t('home.hero.welcome')
  return translated === 'home.hero.welcome' ? 'WELCOME!' : translated
})

const heroTitle = computed(() => {
  const full = t('home.hero.title')
  const accent = 'Factory-Direct'
  const accentIndex = full.indexOf(accent)

  if (accentIndex === -1) {
    return { full, before: '', accent: '', after: '' }
  }

  return {
    full,
    before: full.slice(0, accentIndex),
    accent,
    after: full.slice(accentIndex + accent.length),
  }
})

const heroVisualNotice = computed(() => {
  switch (homeHeroVisualShowcaseSource.value) {
    case 'loading':
      return {
        tone: 'empty' as const,
        role: 'status' as const,
        title: t('storefrontDataNotice.hero.loading.title'),
        description: t('storefrontDataNotice.hero.loading.description'),
      }
    case 'error':
      return {
        tone: 'error' as const,
        role: 'alert' as const,
        title: t('storefrontDataNotice.hero.error.title'),
        description: t('storefrontDataNotice.hero.error.description'),
      }
    default:
      return null
  }
})

const showHeroVisualRetry = computed(() => homeHeroVisualShowcaseSource.value === 'error')

const retryHomeHeroVisualShowcase = () => {
  void refreshHomeHeroVisualShowcase()
}
</script>

<style scoped>
.home-hero__visual-notice {
  margin-top: 0.7rem;
}

.home-hero__cta {
  padding-inline: 0.85rem;
  white-space: nowrap;
}

.home-hero__presentation {
  min-width: 0;
}

.home-hero__image-preview {
  display: none;
}

.home-hero__banner-image,
.home-hero__banner-skeleton {
  display: block;
  width: 100%;
  aspect-ratio: 16 / 9;
}

.home-hero__banner-image {
  object-fit: cover;
}

.home-hero__banner-skeleton {
  background: #24344b;
}

.home-hero__banner-skeleton--loading {
  background: linear-gradient(110deg, #24344b 25%, #3a4d66 50%, #24344b 75%) 0 0 / 200% 100%;
  animation: home-hero-banner-skeleton-shimmer 1.8s ease-in-out infinite;
}

@media (width < 1024px) {
  .home-hero__presentation--with-banner {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 1.75rem;
  }

  .home-hero__copy {
    grid-row: 1;
  }

  .home-hero__banner-image,
  .home-hero__banner-skeleton {
    grid-area: 2 / 1;
  }

  .home-hero__banner-skeleton {
    z-index: 1;
  }
}

@media (min-width: 1024px) {
  .home-hero__shell--full-width {
    --hero-top-gap: 0.75rem;

    width: 100%;
    padding-block-start: var(--hero-top-gap);
    padding-inline: 0;
  }

  .home-hero__shell--full-width .home-hero__content {
    margin-block-start: 0;
  }

  .home-hero__desktop-carousel {
    --hero-preview-gap: 0.75rem;
    --hero-available-photo-height: max(15rem, 100svh - var(--tz-site-header-spacer-height, 95px) - var(--tz-bottom-dock-height, 4.5rem) - var(--hero-top-gap) - 4rem);
    --hero-current-photo-width: min(calc(50% - var(--hero-preview-gap)), calc(var(--hero-available-photo-height) * 16 / 9));

    display: grid;
    grid-template-columns: var(--hero-current-photo-width);
    justify-content: center;
  }

  .home-hero__desktop-carousel--with-previews {
    --hero-preview-width: calc(var(--hero-current-photo-width) / 2);
    grid-template-columns: var(--hero-preview-width) var(--hero-current-photo-width) var(--hero-preview-width);
    column-gap: var(--hero-preview-gap);
  }

  .home-hero__desktop-carousel--with-previews .home-hero__presentation {
    grid-area: 1 / 2;
  }

  .home-hero__image-preview {
    position: relative;
    display: block;
    min-width: 0;
    overflow: hidden;
    padding: 0;
    border: 0;
    background-color: #24344b;
    cursor: pointer;
  }

  .home-hero__image-preview--placeholder {
    cursor: default;
  }

  .home-hero__image-preview--previous {
    grid-area: 1 / 1;
  }

  .home-hero__image-preview--next {
    grid-area: 1 / 3;
  }

  .home-hero__image-preview:focus-visible {
    outline: 2px solid var(--tz-site-accent);
    outline-offset: -4px;
    z-index: 1;
  }

  .home-hero__image-preview-photo {
    position: absolute;
    inset-block: 0;
    width: 200%;
    max-width: none;
    height: 100%;
    object-fit: cover;
    opacity: 0;
  }

  .home-hero__image-preview-photo--loaded {
    opacity: 1;
  }

  .home-hero__image-preview--previous .home-hero__image-preview-photo {
    inset-inline-end: 0;
  }

  .home-hero__image-preview--next .home-hero__image-preview-photo {
    inset-inline-start: 0;
  }

  .home-hero__presentation--with-banner {
    position: relative;
    isolation: isolate;
    display: grid;
    place-items: center;
    aspect-ratio: 16 / 9;
    overflow: hidden;
    background: #142032;
    color: #fff;
  }

  .home-hero__presentation--with-banner::before {
    position: absolute;
    z-index: -1;
    inset: 0;
    background: radial-gradient(ellipse at center, rgb(6 16 30 / 0.78), rgb(6 16 30 / 0.24) 72%, transparent);
    content: '';
  }

  .home-hero__banner-image,
  .home-hero__banner-skeleton {
    position: absolute;
    inset: 0;
    height: 100%;
  }

  .home-hero__banner-image {
    z-index: -3;
  }

  .home-hero__banner-skeleton {
    z-index: -2;
  }

  .home-hero__presentation--with-banner .home-hero__copy {
    max-width: min(100%, 64rem);
    padding: 2rem 1.5rem;
    overflow-wrap: anywhere;
    text-shadow: 0 1px 8px rgb(6 16 30 / 0.55);
  }

  .home-hero__presentation--with-banner .tz-text-primary,
  .home-hero__presentation--with-banner .tz-text-secondary,
  .home-hero__presentation--with-banner .home-hero__title-accent {
    color: inherit;
  }

  .home-hero__presentation--with-banner .home-hero__cta {
    text-shadow: none;
  }

  .home-hero__cta {
    white-space: normal;
    overflow-wrap: anywhere;
  }
}

@keyframes home-hero-banner-skeleton-shimmer {
  to {
    background-position-x: -200%;
  }
}

@media (max-width: 380px) {
  .home-hero__cta {
    font-size: 14px;
    padding-inline: 0.65rem;
  }

  .home-hero__cta :deep(svg) {
    width: 0.9rem;
    height: 0.9rem;
    margin-right: 0.35rem;
  }
}

@media (max-width: 1023px) {
  .home-hero__actions {
    min-height: 3.25rem;
    padding: 0.25rem;
    border-radius: 999px;
    background: color-mix(in srgb, var(--tz-text-primary) 4%, transparent);
  }

  .home-hero__cta {
    min-height: 2.75rem;
  }
}

@media (max-width: 767px) {
  .home-hero__actions {
    width: 100%;
    min-height: 0;
    flex-direction: column;
    align-items: stretch;
    gap: 0.5rem;
    border-radius: 1rem;
  }

  .home-hero__cta {
    width: 100%;
    min-width: 0;
    flex: 0 0 auto;
    white-space: normal;
    overflow-wrap: anywhere;
  }

  .home-hero__subtitle {
    display: none;
  }
}

@media (max-width: 1023px) {
  .home-hero__content,
  .home-hero__media {
    min-width: 0;
    max-width: 100%;
  }

  .home-hero__media {
    overflow-x: clip;
    overflow-y: visible;
  }
}

@media (min-width: 640px) {
  .home-hero__cta {
    padding-inline: 1.25rem;
  }
}

@keyframes welcome-hand-wave {
  0%,
  72%,
  100% {
    transform: rotate(0deg);
  }

  76% {
    transform: rotate(12deg);
  }

  80% {
    transform: rotate(-8deg);
  }

  84% {
    transform: rotate(10deg);
  }

  88% {
    transform: rotate(-4deg);
  }

  92% {
    transform: rotate(0deg);
  }
}

.welcome-hand-wave {
  transform-origin: 70% 90%;
  animation: welcome-hand-wave 4.5s ease-in-out infinite;
}

@media (prefers-reduced-motion: reduce) {
  .home-hero__banner-skeleton--loading,
  .welcome-hand-wave {
    animation: none;
  }
}
</style>
