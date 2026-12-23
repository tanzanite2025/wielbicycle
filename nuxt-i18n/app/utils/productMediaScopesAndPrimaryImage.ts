import type { ProductMedia } from '~/types/productDetail'

export const isPrimaryProductMediaItem = (mediaItem: ProductMedia): boolean => (
  Boolean(mediaItem.is_primary)
)

export const getVisibleProductMediaItems = (
  mediaItems: readonly ProductMedia[] = [],
): ProductMedia[] => mediaItems.filter((mediaItem) => (
  Boolean(String(mediaItem.url || '').trim()) && mediaItem.is_visible !== false
))

export const getProductLevelMediaItems = (
  mediaItems: readonly ProductMedia[] = [],
): ProductMedia[] => mediaItems.filter((mediaItem) => !Number(mediaItem.variant_id || 0))

export const getVariantLevelMediaItems = (
  mediaItems: readonly ProductMedia[] = [],
  variantId: number | null | undefined,
): ProductMedia[] => {
  const normalizedVariantId = Number(variantId || 0)
  if (!Number.isFinite(normalizedVariantId) || normalizedVariantId <= 0) return []

  return mediaItems.filter((mediaItem) => Number(mediaItem.variant_id || 0) === normalizedVariantId)
}

export const findPrimaryProductMediaItem = (
  mediaItems: readonly ProductMedia[] = [],
): ProductMedia | null => (
  mediaItems.find(isPrimaryProductMediaItem) || mediaItems[0] || null
)
