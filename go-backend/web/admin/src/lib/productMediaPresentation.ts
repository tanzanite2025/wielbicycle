export interface ProductThumbnailMedia {
  media_type?: string
  url?: string
  poster_url?: string
  thumbnail_url?: string
  variant_id?: number | string | null
  is_primary?: boolean
  is_visible?: boolean
  alt?: string
  title?: string
}

export interface ProductThumbnailProduct {
  media?: unknown
  name?: unknown
}

export interface ProductThumbnail {
  kind: 'image' | 'video' | 'empty'
  src: string
  alt: string
  label: string
}

const getPublicSiteOrigin = (): string => {
  const configured = String(import.meta.env.VITE_PUBLIC_SITE_URL || '').trim().replace(/\/+$/, '')
  if (configured) return configured

  if (typeof window !== 'undefined' && window.location?.hostname) {
    const { protocol, hostname, port } = window.location
    if (hostname.startsWith('admin.')) {
      return `${protocol}//${hostname.replace(/^admin\./, '')}${port ? `:${port}` : ''}`
    }
  }

  if (typeof window !== 'undefined' && window.location?.origin) {
    return window.location.origin.replace(/\/+$/, '')
  }

  return ''
}

export const resolveProductMediaUrl = (url: unknown): string => {
  const value = String(url || '').trim()
  if (!value) return ''
  if (/^(?:https?:)?\/\//i.test(value) || /^data:/i.test(value) || /^blob:/i.test(value)) return value

  const origin = getPublicSiteOrigin()
  const path = value.startsWith('/') ? value : `/${value}`
  return origin ? `${origin}${path}` : path
}

export const getProductThumbnail = (product: ProductThumbnailProduct): ProductThumbnail => {
  const mediaItems = Array.isArray(product?.media) ? product.media as ProductThumbnailMedia[] : []
  const visibleItems = mediaItems.filter((item) => (
    item
    && item.is_visible !== false
    && !Number(item.variant_id || 0)
  ))
  const hasUrl = (item: ProductThumbnailMedia): boolean => String(item.url || '').trim().length > 0

  const primaryImage = visibleItems.find((item) => (
    item.media_type === 'image' && hasUrl(item) && item.is_primary
  ))
  const fallbackImage = visibleItems.find((item) => item.media_type === 'image' && hasUrl(item))
  const image = primaryImage || fallbackImage

  if (image) {
    return {
      kind: 'image',
      src: resolveProductMediaUrl(image.url),
      alt: String(image.alt || image.title || product?.name || '商品图片').trim(),
      label: image.is_primary ? '商品主图' : '商品图片'
    }
  }

  const video = visibleItems.find((item) => item.media_type === 'video' && hasUrl(item))

  if (video) {
    return {
      kind: 'video',
      src: resolveProductMediaUrl(video.poster_url || video.thumbnail_url || ''),
      alt: String(video.alt || video.title || product?.name || '商品视频').trim(),
      label: '视频'
    }
  }

  return {
    kind: 'empty',
    src: '',
    alt: String(product?.name || '商品').trim(),
    label: '无图'
  }
}

export const getProductMediaTypeLabel = (type: string): string => (
  ({ image: '图片', video: '视频' } as Record<string, string>)[type] || type
)
