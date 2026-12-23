import type { ProductMediaForm, ProductMediaType } from '@/modules/product/productEditorTypes'

export interface ProductMediaPayload {
  id?: number | string
  variant_id?: number | string
  media_asset_id?: number | string
  media_type: ProductMediaType
  url: string
  thumbnail_url: string
  poster_url: string
  image_variants: NonNullable<ProductMediaForm['image_variants']>
  alt: string
  title: string
  locale: string
  sort_order: number
  is_primary: boolean
  is_visible: boolean
}

export const createProductMediaItem = (
  overrides: Partial<ProductMediaForm> = {},
  sortOrder = 0,
): ProductMediaForm => {
  const item: ProductMediaForm = {
    id: null,
    local_key: `media-${Date.now()}-${Math.random().toString(16).slice(2)}`,
    variant_id: null,
    media_asset_id: null,
    media_type: 'image',
    url: '',
    thumbnail_url: '',
    poster_url: '',
    image_variants: {},
    alt: '',
    title: '',
    locale: '',
    sort_order: sortOrder,
    is_primary: false,
    is_visible: true,
    ...overrides,
  }

  item.media_type = item.media_type === 'video' ? 'video' : 'image'
  item.is_primary = item.media_type === 'image' && Boolean(item.is_primary)
  return item
}

export const buildProductMediaFormValues = (
  product: { media?: Array<Partial<ProductMediaForm>> | null },
): ProductMediaForm[] => (
  (product.media || []).map((item, index) => createProductMediaItem({
    id: item.id || null,
    variant_id: item.variant_id || null,
    media_asset_id: item.media_asset_id || null,
    media_type: item.media_type === 'video' ? 'video' : 'image',
    url: item.url || '',
    thumbnail_url: item.thumbnail_url || '',
    poster_url: item.poster_url || '',
    image_variants: item.image_variants || {},
    alt: item.alt || '',
    title: item.title || '',
    locale: item.locale || '',
    sort_order: Number(item.sort_order ?? index * 10),
    is_primary: Boolean(item.is_primary),
    is_visible: item.is_visible !== false,
  }, index * 10))
)

export const getProductMediaScopeKey = (item: Pick<ProductMediaForm, 'variant_id'>): string => {
  const variantID = Number(item.variant_id || 0)
  if (variantID > 0) return `variant:${variantID}`
  return 'product'
}

export const getProductMediaScopeLabel = (item: Pick<ProductMediaForm, 'variant_id'>): string => (
  Number(item.variant_id || 0) > 0 ? 'SKU' : '商品'
)

export const normalizeProductMediaOrder = (items: ProductMediaForm[]): void => {
  items.forEach((item, index) => {
    item.sort_order = index * 10
  })
}

export const ensureSinglePrimaryImagePerProductMediaScope = (items: ProductMediaForm[]): void => {
  const imagesByScope = new Map<string, ProductMediaForm[]>()

  items.forEach((item) => {
    if (item.media_type === 'video') {
      item.is_primary = false
      return
    }

    const scopeKey = getProductMediaScopeKey(item)
    const scopedImages = imagesByScope.get(scopeKey) || []
    scopedImages.push(item)
    imagesByScope.set(scopeKey, scopedImages)
  })

  imagesByScope.forEach((scopedImages) => {
    let primaryIndex = scopedImages.findIndex((item) => Boolean(item.is_primary))
    if (primaryIndex === -1) {
      primaryIndex = scopedImages.findIndex((item) => (
        item.is_visible !== false && String(item.url || '').trim()
      ))
    }

    scopedImages.forEach((item, index) => {
      item.is_primary = index === primaryIndex
    })
  })
}

export const normalizeProductMediaForPayload = (items: ProductMediaForm[]): ProductMediaPayload[] => {
  ensureSinglePrimaryImagePerProductMediaScope(items)
  return items
    .filter((item) => String(item.url || '').trim())
    .map((item, index) => ({
      id: item.id || undefined,
      variant_id: item.variant_id || undefined,
      media_asset_id: item.media_asset_id || undefined,
      media_type: item.media_type,
      url: String(item.url || '').trim(),
      thumbnail_url: String(item.thumbnail_url || '').trim(),
      poster_url: String(item.poster_url || '').trim(),
      image_variants: item.image_variants || {},
      alt: String(item.alt || '').trim(),
      title: String(item.title || '').trim(),
      locale: String(item.locale || '').trim(),
      sort_order: Number(item.sort_order ?? index * 10),
      is_primary: item.media_type === 'image' && Boolean(item.is_primary),
      is_visible: item.is_visible !== false,
    }))
}
