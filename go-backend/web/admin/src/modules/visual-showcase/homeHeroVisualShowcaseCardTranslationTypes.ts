export interface HomeHeroTranslationSourceCard {
  desktop_order: number
  storage_key: string
  title: string
  caption: string
  alt_text: string
}

export interface HomeHeroCardTranslationDraft {
  locale: string
  desktop_order: number
  create: boolean
  source_storage_key?: string
  reviewed_item_id: number
  reviewed_updated_at: string
  text: Partial<Pick<HomeHeroTranslationSourceCard, 'title' | 'caption' | 'alt_text'>>
  current_text?: HomeHeroCardTranslationDraft['text']
}
