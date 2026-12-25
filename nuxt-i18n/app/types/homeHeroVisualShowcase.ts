export const HOME_HERO_VISUAL_SHOWCASE_MAXIMUM_ITEM_COUNT = 9
export const HOME_HERO_VISUAL_SHOWCASE_MOBILE_ITEM_COUNT = 9
export const HOME_HERO_VISUAL_SHOWCASE_IMAGE_WIDTH = 1600
export const HOME_HERO_VISUAL_SHOWCASE_IMAGE_HEIGHT = 900
export const LEGACY_HOME_HERO_VISUAL_SHOWCASE_SQUARE_IMAGE_SIZE = 600

export interface HomeHeroVisualShowcaseItem {
  id: string
  showcaseKey: string
  locale: string
  src: string
  altText: string
  title: string
  caption: string
  width: number
  height: number
  desktopOrder: number
}

export interface HomeHeroVisualShowcaseApiItem {
  id?: number | string
  showcase_key?: string
  locale?: string
  image_url?: string
  thumbnail_url?: string
  alt_text?: string
  title?: string
  caption?: string
  width?: number | string
  height?: number | string
  desktop_order?: number | string
  mobile_pair_index?: number | string
  layout_variant?: string
}

export interface HomeHeroVisualShowcaseApiEnvelope {
  data?: {
    showcase_key?: string
    locale?: string
    requested_locale?: string
    fallback?: boolean
    configured_count?: number | string
    items?: HomeHeroVisualShowcaseApiItem[]
  }
}
