<template>
  <nav
    class="primary-technology-navigation-card-grid"
    :aria-label="t('footer.menus.technology', 'Technology')"
  >
    <NuxtLink
      v-for="card in props.cards"
      :key="card.id"
      class="primary-technology-navigation-card"
      :to="localePath(card.to)"
      @click="emit('navigate')"
    >
      <span class="primary-technology-navigation-card__image" aria-hidden="true">
        <img
          v-if="technologyCardImageUrl(card)"
          class="primary-technology-navigation-card__image-file"
          :src="technologyCardImageUrl(card)"
          alt=""
          loading="lazy"
          decoding="async"
        />
        <span v-else class="primary-technology-navigation-card__image-placeholder">
          <Icon :name="card.icon" />
        </span>
      </span>

      <span class="primary-technology-navigation-card__body">
        <span class="primary-technology-navigation-card__title">
          {{ technologyCardTitle(card) }}
        </span>
        <span class="primary-technology-navigation-card__arrow" aria-hidden="true">
          <Icon name="lucide:arrow-up-right" />
        </span>
      </span>
    </NuxtLink>
  </nav>
</template>

<script setup lang="ts">
import { useI18n, useLocalePath } from '#imports'
import type { PrimaryMegaNavCard } from '~/utils/primaryMegaNav'

const props = defineProps<{
  cards: PrimaryMegaNavCard[]
}>()

const emit = defineEmits<{
  navigate: []
}>()

const { t, te } = useI18n()
const localePath = useLocalePath()

const technologyCardImageAssets = import.meta.glob<string>(
  '../assets/images/technology/*/*.webp',
  { eager: true, query: '?url', import: 'default' },
)
const technologyCardImageUrlsByRoute = new Map(
  Object.entries(technologyCardImageAssets).flatMap(([assetPath, imageUrl]) => {
    const imagePathParts = assetPath.match(/\/technology\/([^/]+)\/([^/]+)\.webp$/)
    const routeFolder = imagePathParts?.[1]
    const imageFileName = imagePathParts?.[2]
    return routeFolder && routeFolder === imageFileName
      ? [[routeFolder, imageUrl] as const]
      : []
  }),
)

const technologyCardTitle = (card: PrimaryMegaNavCard) => (
  te(card.labelKey) ? t(card.labelKey) : card.labelFallback
)

const technologyCardImageUrl = (card: PrimaryMegaNavCard) => {
  const routeFolder = card.to.replace(/^\/technology\//, '').split('/')[0]
  if (!routeFolder || routeFolder === card.to) return undefined

  return technologyCardImageUrlsByRoute.get(routeFolder)
}
</script>

<style scoped>
.primary-technology-navigation-card-grid {
  display: grid;
  width: 100%;
  grid-template-columns: repeat(5, minmax(0, 1fr));
  align-items: stretch;
  gap: 14px;
  margin-inline: auto;
}

.primary-technology-navigation-card {
  display: flex;
  min-width: 0;
  flex-direction: column;
  overflow: hidden;
  border: 1px solid var(--tz-border-subtle);
  border-radius: 14px;
  background: var(--tz-card-surface);
  color: inherit;
  text-decoration: none;
  box-shadow: 0 2px 8px -5px rgba(20, 32, 43, 0.24);
  transition:
    border-color 0.18s ease,
    box-shadow 0.18s ease,
    transform 0.18s ease;
}

.primary-technology-navigation-card:hover {
  border-color: color-mix(in srgb, var(--tz-site-accent) 52%, var(--tz-border-subtle));
  box-shadow: 0 10px 24px -16px rgba(20, 32, 43, 0.42);
  transform: translateY(-2px);
}

.primary-technology-navigation-card:focus-visible {
  outline: 2px solid color-mix(in srgb, var(--tz-site-accent) 72%, transparent);
  outline-offset: 2px;
}

.primary-technology-navigation-card__image {
  display: flex;
  width: 100%;
  aspect-ratio: 16 / 9;
  align-items: center;
  justify-content: center;
  overflow: hidden;
  background: var(--tz-surface-subtle);
}

.primary-technology-navigation-card__image-file {
  display: block;
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.primary-technology-navigation-card__image-placeholder {
  display: flex;
  width: 100%;
  height: 100%;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, var(--tz-surface-subtle), var(--tz-card-surface));
  color: var(--tz-site-accent);
}

.primary-technology-navigation-card__image-placeholder :deep(svg) {
  width: 2.25rem;
  height: 2.25rem;
  stroke-width: 1.7;
}

.primary-technology-navigation-card__body {
  display: flex;
  min-width: 0;
  min-height: 54px;
  flex: 1 1 auto;
  align-items: center;
  justify-content: space-between;
  gap: 0.5rem;
  padding: 10px 8px 10px 12px;
}

.primary-technology-navigation-card__title {
  min-width: 0;
  color: var(--tz-text-primary);
  font-size: 0.95rem;
  font-weight: 700;
  line-height: 1.35;
  overflow-wrap: anywhere;
}

.primary-technology-navigation-card__arrow {
  display: inline-flex;
  flex: 0 0 auto;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  color: var(--tz-text-muted);
  transition:
    color 0.18s ease,
    transform 0.18s ease;
}

.primary-technology-navigation-card:hover .primary-technology-navigation-card__arrow,
.primary-technology-navigation-card:focus-visible .primary-technology-navigation-card__arrow {
  color: var(--tz-text-primary);
  transform: translate(3px, -3px);
}

@media (max-width: 520px) {
  .primary-technology-navigation-card-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 10px;
  }

  .primary-technology-navigation-card {
    flex-direction: column;
  }

  .primary-technology-navigation-card__image {
    width: 100%;
    flex: 0 0 auto;
  }

  .primary-technology-navigation-card__image-placeholder :deep(svg) {
    width: 1.75rem;
    height: 1.75rem;
  }

  .primary-technology-navigation-card__body {
    min-height: 58px;
    gap: 0.25rem;
    padding: 8px;
  }

  .primary-technology-navigation-card__title {
    font-size: 0.875rem;
  }
}
</style>
