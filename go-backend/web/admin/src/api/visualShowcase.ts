import axios from '@/utils/axios'
import {
  requireApiArrayField,
  requireApiObject,
  requireApiObjectField,
  requireApiStringField,
  unwrapApiPayload,
} from '@/utils/apiResponse'
import type {
  VisualShowcaseAdministrationImageUploadResponse,
  VisualShowcaseAdministrationItemApiRecord,
  VisualShowcaseAdministrationItemSavePayload,
  VisualShowcaseAdministrationResponse,
  VisualShowcaseImagePlacement,
  VisualShowcaseCardVersion,
} from '@/modules/visual-showcase/visualShowcaseTypes'
import { HOME_WHEELSET_BUILDS_SHOWCASE_COLLECTION_KEY, HOME_WHEELSET_BUILDS_SHOWCASE_STORAGE_LOCALE } from '@/modules/visual-showcase/homeWheelsetBuildsShowcaseDefinition'
import { HOME_HERO_VISUAL_SHOWCASE_KEY } from '@/modules/visual-showcase/visualShowcaseTypes'
import type {
  HomeHeroCardTranslationDraft,
  HomeHeroTranslationSourceCard,
} from '@/modules/visual-showcase/homeHeroVisualShowcaseCardTranslationTypes'

const visualShowcaseAdministrationEndpoint = (showcaseKey: string): string => (
  `/api/admin/content/visual-showcases/${encodeURIComponent(showcaseKey)}`
)

const visualShowcaseAdministrationUploadEndpoint = (showcaseKey: string): string => (
  `/api/admin/content/visual-showcases/${encodeURIComponent(showcaseKey)}/assets`
)

const visualShowcaseAdministrationSingleItemEndpoint = (showcaseKey: string, desktopOrder: number): string => (
  `/api/admin/content/visual-showcases/${encodeURIComponent(showcaseKey)}/items/${desktopOrder}`
)

const readVisualShowcaseAdministrationResponse = (
  response: unknown,
  endpoint: string,
): VisualShowcaseAdministrationResponse => {
  const payload = requireApiObject(unwrapApiPayload(response, endpoint), endpoint)
  return {
    showcase_key: requireApiStringField(payload, 'showcase_key', endpoint),
    locale: requireApiStringField(payload, 'locale', endpoint),
    items: requireApiArrayField<VisualShowcaseAdministrationItemApiRecord>(payload, 'items', endpoint),
  }
}

const readVisualShowcaseUploadResponse = (
  response: unknown,
  endpoint: string,
): VisualShowcaseAdministrationImageUploadResponse => {
  const payload = requireApiObject(unwrapApiPayload(response, endpoint), endpoint)
  return requireApiObjectField<VisualShowcaseAdministrationImageUploadResponse>(payload, 'asset', endpoint)
}

async function replaceVisualShowcasePlacements(showcaseKey: string, locale: string, items: VisualShowcaseImagePlacement[], loadedVersions?: VisualShowcaseCardVersion[]) {
  const endpoint = visualShowcaseAdministrationEndpoint(showcaseKey)
  return readVisualShowcaseAdministrationResponse(
    await axios.put(endpoint, { locale, items, loaded_versions: loadedVersions }, { suppressGlobalErrorToast: showcaseKey === HOME_HERO_VISUAL_SHOWCASE_KEY }),
    endpoint,
  )
}

export const visualShowcaseApi = {
  async previewHomeHeroCardTranslations(
    cards: HomeHeroTranslationSourceCard[],
    targetLocales: string[],
    signal: AbortSignal,
  ): Promise<HomeHeroCardTranslationDraft[]> {
    const endpoint = visualShowcaseAdministrationEndpoint(HOME_HERO_VISUAL_SHOWCASE_KEY) + '/translation-preview'
    const response = await axios.post(endpoint, { source_locale: 'zh_cn', cards }, { signal, timeout: 50000, suppressGlobalErrorToast: true })
    const rows = unwrapApiPayload(response, endpoint)
    if (!Array.isArray(rows) || rows.length !== cards.length * targetLocales.length) {
      throw new Error('Incomplete homepage visual showcase translations')
    }
    const sourceBySlot = new Map(cards.map(card => [card.desktop_order, card]))
    const seen = new Set<string>()
    for (const row of rows as HomeHeroCardTranslationDraft[]) {
      const source = sourceBySlot.get(row?.desktop_order)
      const key = row?.locale + '/' + row?.desktop_order
      if (!source || !targetLocales.includes(row.locale) || seen.has(key) || typeof row.create !== 'boolean' ||
        typeof row.reviewed_item_id !== 'number' || typeof row.reviewed_updated_at !== 'string' ||
        !row.text || (row.create && row.source_storage_key !== source.storage_key) || (!row.create && !row.current_text)) {
        throw new Error('Invalid homepage visual showcase translation row')
      }
      for (const field of ['title', 'caption', 'alt_text'] as const) {
        const text = row.text[field]
        if (source[field].trim() ? typeof text !== 'string' || !text.trim() : text !== undefined) {
          throw new Error('Missing or unexpected homepage visual showcase translation field')
        }
      }
      seen.add(key)
    }
    return rows as HomeHeroCardTranslationDraft[]
  },

  async saveReviewedHomeHeroCardTranslations(changes: HomeHeroCardTranslationDraft[]): Promise<void> {
    const endpoint = visualShowcaseAdministrationEndpoint(HOME_HERO_VISUAL_SHOWCASE_KEY) + '/translations'
    const response = await axios.put(endpoint, {
      changes: changes.map(({ current_text: _currentText, ...change }) => change),
    }, { suppressGlobalErrorToast: true })
    const receipt = requireApiObject(unwrapApiPayload(response, endpoint), endpoint)
    if (receipt.saved_count !== changes.length) throw new Error('Incomplete homepage visual showcase save receipt')
  },

  async getItems(showcaseKey: string, locale: string): Promise<VisualShowcaseAdministrationResponse> {
    const endpoint = visualShowcaseAdministrationEndpoint(showcaseKey)
    return readVisualShowcaseAdministrationResponse(
      await axios.get(endpoint, { params: { locale }, suppressGlobalErrorToast: showcaseKey === HOME_HERO_VISUAL_SHOWCASE_KEY }),
      endpoint,
    )
  },

  async uploadImage(
    showcaseKey: string,
    locale: string,
    file: File,
  ): Promise<VisualShowcaseAdministrationImageUploadResponse> {
    const endpoint = visualShowcaseAdministrationUploadEndpoint(showcaseKey)
    const formData = new FormData()
    formData.append('file', file)
    formData.append('locale', locale)
    return readVisualShowcaseUploadResponse(
      await axios.post(endpoint, formData, { suppressGlobalErrorToast: showcaseKey === HOME_HERO_VISUAL_SHOWCASE_KEY }),
      endpoint,
    )
  },

  async replaceItems(
    showcaseKey: string,
    locale: string,
    items: VisualShowcaseAdministrationItemSavePayload[],
    loadedVersions?: VisualShowcaseCardVersion[],
  ): Promise<VisualShowcaseAdministrationResponse> {
    return replaceVisualShowcasePlacements(showcaseKey, locale, items, loadedVersions)
  },

  replaceWheelsetBuildImages(items: VisualShowcaseImagePlacement[]) {
    return replaceVisualShowcasePlacements(HOME_WHEELSET_BUILDS_SHOWCASE_COLLECTION_KEY, HOME_WHEELSET_BUILDS_SHOWCASE_STORAGE_LOCALE, items)
  },

  async saveSingleVisualShowcaseItem(
    showcaseKey: string,
    locale: string,
    desktopOrder: number,
    item: VisualShowcaseAdministrationItemSavePayload,
    loadedVersion?: VisualShowcaseCardVersion,
  ): Promise<VisualShowcaseAdministrationResponse> {
    const endpoint = visualShowcaseAdministrationSingleItemEndpoint(showcaseKey, desktopOrder)
    return readVisualShowcaseAdministrationResponse(
      await axios.put(endpoint, { locale, item, loaded_version: loadedVersion }, { suppressGlobalErrorToast: showcaseKey === HOME_HERO_VISUAL_SHOWCASE_KEY }),
      endpoint,
    )
  },
}

export default visualShowcaseApi
