<template>
  <div class="home-hero-visual-showcase-mobile">
    <div
      class="home-hero-visual-showcase-mobile__frame"
      role="region"
      aria-roledescription="carousel"
      :aria-label="ariaLabel"
      @touchstart.passive="heroImageSwipe.handleTouchStart"
      @touchend.passive="heroImageSwipe.handleTouchEnd"
      @touchcancel="heroImageSwipe.handleTouchCancel"
      @click.capture="heroImageSwipe.suppressClickAfterSwipe"
    >
      <HomeHeroVisualShowcaseFigure
        v-if="activeItem"
        :key="activeItem.id"
        :item="activeItem"
        :loading="activeItemIndex === 0 ? 'eager' : 'lazy'"
        :fetchpriority="activeItemIndex === 0 ? 'high' : 'low'"
        :preload="activeItemIndex === 0 ? { fetchPriority: 'high', media: '(max-width: 1023px)' } : false"
        caption-visibility="sr-only"
      />

      <template v-if="galleryItems.length > 1">
        <button
          type="button"
          class="home-hero-visual-showcase-mobile__arrow home-hero-visual-showcase-mobile__arrow--previous"
          :aria-label="previousLabel"
          @click="moveToAdjacentImage(-1)"
        >
          <Icon name="lucide:chevron-left" class="h-6 w-6 rtl:-scale-x-100" aria-hidden="true" />
        </button>
        <button
          type="button"
          class="home-hero-visual-showcase-mobile__arrow home-hero-visual-showcase-mobile__arrow--next"
          :aria-label="nextLabel"
          @click="moveToAdjacentImage(1)"
        >
          <Icon name="lucide:chevron-right" class="h-6 w-6 rtl:-scale-x-100" aria-hidden="true" />
        </button>
      </template>
    </div>

    <div
      v-if="activeItem"
      class="home-hero-visual-showcase-mobile__detail"
      role="region"
      aria-live="polite"
      :aria-label="activeItem.title || ariaLabel"
    >
      <div class="home-hero-visual-showcase-mobile__detail-copy">
        <template v-if="hasActiveItemContent">
          <p v-if="activeItem.title" class="home-hero-visual-showcase-mobile__detail-title">
            {{ activeItem.title }}
          </p>
          <p v-if="activeItem.caption" class="home-hero-visual-showcase-mobile__detail-description">
            {{ activeItem.caption }}
          </p>
        </template>
        <span v-else class="home-hero-visual-showcase-mobile__placeholder-dots" aria-hidden="true">
          <span
            v-for="dotIndex in 8"
            :key="dotIndex"
            class="home-hero-visual-showcase-mobile__placeholder-dot"
            :style="{ '--dot-index': dotIndex - 1 }"
          />
        </span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import HomeHeroVisualShowcaseFigure from '~/components/home/HomeHeroVisualShowcaseFigure.vue'
import { useHorizontalSwipeForMobilePaginatedCards } from '~/composables/useHorizontalSwipeForMobilePaginatedCards'
import {
  HOME_HERO_VISUAL_SHOWCASE_MOBILE_ITEM_COUNT,
  type HomeHeroVisualShowcaseItem,
} from '~/types/homeHeroVisualShowcase'

const props = defineProps<{
  items: HomeHeroVisualShowcaseItem[]
  ariaLabel: string
  previousLabel: string
  nextLabel: string
}>()

const galleryItems = computed(() => props.items
  .slice(0, HOME_HERO_VISUAL_SHOWCASE_MOBILE_ITEM_COUNT)
  .filter(item => item.src)
  .map(item => item.title ? item : { ...item, title: 'Wheelset manufacturing' }))
const activeItemIndex = ref(0)
const activeItem = computed(() => galleryItems.value[activeItemIndex.value] ?? props.items[0] ?? null)
const hasActiveItemContent = computed(() => Boolean(
  activeItem.value?.title || activeItem.value?.caption,
))

const moveToAdjacentImage = (direction: number): void => {
  const imageCount = galleryItems.value.length
  if (imageCount < 2) return

  activeItemIndex.value = (activeItemIndex.value + direction + imageCount) % imageCount
}

const heroImageSwipe = useHorizontalSwipeForMobilePaginatedCards((direction) => {
  moveToAdjacentImage(direction === 'next' ? 1 : -1)
})

watch(
  () => galleryItems.value.map(item => item.id).join('|'),
  () => {
    activeItemIndex.value = Math.min(activeItemIndex.value, Math.max(0, galleryItems.value.length - 1))
  },
  { immediate: true },
)
</script>

<style scoped>
.home-hero-visual-showcase-mobile {
  width: 100%;
  min-width: 0;
  max-width: 100%;
  box-sizing: border-box;
  padding: 0;
  overflow: visible;
}

.home-hero-visual-showcase-mobile__frame {
  position: relative;
  width: 100%;
  min-width: 0;
  aspect-ratio: 16 / 9;
  touch-action: pan-y;
}

.home-hero-visual-showcase-mobile__arrow {
  position: absolute;
  z-index: 2;
  top: 50%;
  display: grid;
  width: 2.75rem;
  height: 2.75rem;
  place-items: center;
  border: 1px solid rgb(255 255 255 / 0.28);
  border-radius: 999px;
  background: rgb(15 23 42 / 0.62);
  color: #fff;
  transform: translateY(-50%);
  cursor: pointer;
}

.home-hero-visual-showcase-mobile__arrow--previous {
  inset-inline-start: 0.75rem;
}

.home-hero-visual-showcase-mobile__arrow--next {
  inset-inline-end: 0.75rem;
}

.home-hero-visual-showcase-mobile__arrow:hover {
  background: rgb(15 23 42 / 0.78);
}

.home-hero-visual-showcase-mobile__arrow:focus-visible {
  outline: 2px solid #fff;
  outline-offset: 2px;
}

.home-hero-visual-showcase-mobile__detail {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 4.8rem;
  margin-top: 0.55rem;
  padding: 0 0.1rem;
  color: var(--tz-text-secondary);
  text-align: left;
}

.home-hero-visual-showcase-mobile__detail-copy {
  width: 100%;
  min-width: 0;
}

.home-hero-visual-showcase-mobile__placeholder-dots {
  position: relative;
  display: block;
  width: 3rem;
  height: 3rem;
  margin-inline: auto;
}

.home-hero-visual-showcase-mobile__placeholder-dot {
  position: absolute;
  top: 50%;
  left: 50%;
  width: 0.38rem;
  height: 0.38rem;
  margin: -0.19rem;
  border-radius: 999px;
  background: var(--tz-site-accent, #059669);
  opacity: calc(0.2 + (var(--dot-index) * 0.1));
  transform: rotate(calc(-120deg + (var(--dot-index) * 30deg))) translateY(-1.05rem);
}

.home-hero-visual-showcase-mobile__detail-title {
  margin: 0;
  color: var(--tz-text-primary);
  font-size: 14px;
  font-weight: 800;
  line-height: 1.2;
}

.home-hero-visual-showcase-mobile__detail-description {
  margin: 0.3rem 0 0;
  font-size: 14px;
  line-height: 1.4;
}
</style>
