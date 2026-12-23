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
} from '@/modules/visual-showcase/visualShowcaseTypes'
import { HOME_WHEELSET_BUILDS_SHOWCASE_COLLECTION_KEY, HOME_WHEELSET_BUILDS_SHOWCASE_STORAGE_LOCALE } from '@/modules/visual-showcase/homeWheelsetBuildsShowcaseDefinition'
import { HOME_HERO_VISUAL_SHOWCASE_KEY } from '@/modules/visual-showcase/visualShowcaseTypes'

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

async function replaceVisualShowcasePlacements(showcaseKey: string, locale: string, items: VisualShowcaseImagePlacement[]) {
  const endpoint = visualShowcaseAdministrationEndpoint(showcaseKey)
  return readVisualShowcaseAdministrationResponse(
    await axios.put(endpoint, { locale, items }, { suppressGlobalErrorToast: showcaseKey === HOME_HERO_VISUAL_SHOWCASE_KEY }),
    endpoint,
  )
}

export const visualShowcaseApi = {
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
  ): Promise<VisualShowcaseAdministrationResponse> {
    return replaceVisualShowcasePlacements(showcaseKey, locale, items)
  },

  replaceWheelsetBuildImages(items: VisualShowcaseImagePlacement[]) {
    return replaceVisualShowcasePlacements(HOME_WHEELSET_BUILDS_SHOWCASE_COLLECTION_KEY, HOME_WHEELSET_BUILDS_SHOWCASE_STORAGE_LOCALE, items)
  },

  async saveSingleVisualShowcaseItem(
    showcaseKey: string,
    locale: string,
    desktopOrder: number,
    item: VisualShowcaseAdministrationItemSavePayload,
  ): Promise<VisualShowcaseAdministrationResponse> {
    const endpoint = visualShowcaseAdministrationSingleItemEndpoint(showcaseKey, desktopOrder)
    return readVisualShowcaseAdministrationResponse(
      await axios.put(endpoint, { locale, item }, { suppressGlobalErrorToast: showcaseKey === HOME_HERO_VISUAL_SHOWCASE_KEY }),
      endpoint,
    )
  },
}

export default visualShowcaseApi
