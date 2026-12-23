import { computed, toValue, type MaybeRefOrGetter } from 'vue'
import { useAsyncData, useI18n, useRuntimeConfig } from '#imports'
import { useApiRequest } from '~/composables/useApiRequest'
import type {
  VisualShowcaseCollectionApiEnvelope,
  VisualShowcaseCollectionApiItem,
  VisualShowcaseCollectionItem,
} from '~/types/visualShowcaseCollection'
import {
  createStorefrontMediaContext,
  normalizeStorefrontMediaUrl,
} from '~/utils/storefrontMedia'

const positiveInteger = (value: unknown, fallback: number): number => {
  const parsed = Number(value)
  return Number.isFinite(parsed) && parsed > 0 ? Math.trunc(parsed) : fallback
}

const normalizeVisualShowcaseCollectionItem = (
  raw: VisualShowcaseCollectionApiItem,
  index: number,
  collectionKey: string,
  mediaContext: ReturnType<typeof createStorefrontMediaContext>,
): VisualShowcaseCollectionItem | null => {
  const imageUrl = normalizeStorefrontMediaUrl(raw.image_url || raw.thumbnail_url, mediaContext)
  if (!imageUrl) return null

  const title = String(raw.title || '').trim()
  return {
    id: String(raw.id || `${collectionKey}-item-${index + 1}`),
    imageUrl,
    altText: String(raw.alt_text || title),
    title,
    caption: String(raw.caption || '').trim(),
    desktopOrder: positiveInteger(raw.desktop_order, index + 1),
  }
}

export async function useVisualShowcaseCollection(collectionKeyInput: MaybeRefOrGetter<string>) {
  const { locale } = useI18n()
  const { request } = useApiRequest()
  const runtimeConfig = useRuntimeConfig()
  const mediaContext = createStorefrontMediaContext(runtimeConfig)
  const collectionKey = computed(() => toValue(collectionKeyInput).trim())
  const requestKey = computed(() => `visual-showcase-collection-${collectionKey.value}-${locale.value}`)

  const { data, pending, error, refresh } = await useAsyncData<VisualShowcaseCollectionApiEnvelope | null>(
    requestKey,
    () => request<VisualShowcaseCollectionApiEnvelope>(
      `/visual-showcases/${encodeURIComponent(collectionKey.value)}`,
      {
        query: { locale: locale.value },
        headers: { accept: 'application/json' },
      },
      `Failed to load visual showcase collection ${collectionKey.value}`,
    ),
    { default: () => null },
  )

  const items = computed(() => {
    const response = data.value?.data
    if (!response || response.showcase_key !== collectionKey.value || !Array.isArray(response.items)) {
      return []
    }

    return response.items
      .map((item, index) => normalizeVisualShowcaseCollectionItem(item, index, collectionKey.value, mediaContext))
      .filter((item): item is VisualShowcaseCollectionItem => item !== null)
      .sort((left, right) => left.desktopOrder - right.desktopOrder)
  })

  return {
    items,
    pending,
    error,
    refresh,
  }
}
