export interface VisualShowcaseCollectionApiItem {
  id?: number | string
  showcase_key?: string
  locale?: string
  image_url?: string | null
  thumbnail_url?: string | null
  title?: string | null
  caption?: string | null
  alt_text?: string | null
  desktop_order?: number | string | null
  width?: number | string | null
  height?: number | string | null
}

export interface VisualShowcaseCollectionApiEnvelope {
  data?: {
    showcase_key?: string
    locale?: string
    requested_locale?: string
    fallback?: boolean
    configured_count?: number | string
    items?: VisualShowcaseCollectionApiItem[]
  }
}

export interface VisualShowcaseCollectionItem {
  id: string
  imageUrl: string
  altText: string
  title: string
  caption: string
  desktopOrder: number
}
