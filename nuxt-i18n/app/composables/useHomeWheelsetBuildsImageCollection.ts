import { computed, toValue, type MaybeRefOrGetter } from 'vue'
import { useAsyncData, useRuntimeConfig } from '#imports'
import { useApiRequest } from '~/composables/useApiRequest'
import { createStorefrontMediaContext, normalizeStorefrontMediaUrl } from '~/utils/storefrontMedia'

interface HomeWheelsetBuildsImageCollectionApiItem {
  id?: number | string
  image_url?: string | null
  thumbnail_url?: string | null
  desktop_order?: number | string | null
}

interface HomeWheelsetBuildsImageCollectionApiEnvelope {
  data?: {
    showcase_key?: string
    items?: HomeWheelsetBuildsImageCollectionApiItem[]
  }
}

export interface HomeWheelsetBuildsImageCollectionItem {
  id: string
  imageUrl: string
  desktopOrder: number
}

const positiveInteger = (value: unknown, fallback: number): number => {
  const parsed = Number(value)
  return Number.isFinite(parsed) && parsed > 0 ? Math.trunc(parsed) : fallback
}

export async function useHomeWheelsetBuildsImageCollection(
  collectionKeyInput: MaybeRefOrGetter<string>,
) {
  const { request } = useApiRequest()
  const runtimeConfig = useRuntimeConfig()
  const mediaContext = createStorefrontMediaContext(runtimeConfig)
  const collectionKey = computed(() => toValue(collectionKeyInput).trim())
  const requestKey = computed(() => `home-wheelset-builds-image-collection-${collectionKey.value}`)

  const { data, pending, error, refresh } = await useAsyncData<HomeWheelsetBuildsImageCollectionApiEnvelope | null>(
    requestKey,
    () => request<HomeWheelsetBuildsImageCollectionApiEnvelope>(
      `/visual-showcases/${encodeURIComponent(collectionKey.value)}`,
      {
        headers: { accept: 'application/json' },
      },
      `Failed to load homepage wheelset build images ${collectionKey.value}`,
    ),
    { default: () => null },
  )

  const items = computed(() => {
    const response = data.value?.data
    if (!response || response.showcase_key !== collectionKey.value || !Array.isArray(response.items)) return []

    return response.items
      .map((item, index): HomeWheelsetBuildsImageCollectionItem | null => {
        const imageUrl = normalizeStorefrontMediaUrl(item.image_url || item.thumbnail_url, mediaContext)
        if (!imageUrl) return null
        return {
          id: String(item.id || `${collectionKey.value}-image-${index + 1}`),
          imageUrl,
          desktopOrder: positiveInteger(item.desktop_order, index + 1),
        }
      })
      .filter((item): item is HomeWheelsetBuildsImageCollectionItem => item !== null)
      .sort((left, right) => left.desktopOrder - right.desktopOrder)
  })

  return { items, pending, error, refresh }
}
