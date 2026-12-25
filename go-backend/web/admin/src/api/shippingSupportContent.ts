import { isAxiosError } from 'axios'
import axios from '@/utils/axios'
import type { MediaAsset } from '@/api/media'
import { requireApiObject, requireApiObjectField, unwrapApiPayload } from '@/utils/apiResponse'

export interface ShippingSupportContent {
  overview: string
  delivery_issues: string
  updated_at: string
}

export type ShippingSupportContentTab = 'overview' | 'delivery_issues'

export interface ShippingSupportContentTabStatus {
  locale: string
  fallback: boolean
  version: string
}

export interface ShippingSupportTabTranslationPreview {
  tab: ShippingSupportContentTab
  target_locale: string
  html: string
  expected_version: string
  has_target_content: boolean
}

export interface ShippingSupportContentResponse {
  content: ShippingSupportContent
  locale: string
  requested_locale: string
  fallback: boolean
  tabs: Record<ShippingSupportContentTab, ShippingSupportContentTabStatus>
}

export interface SavedShippingSupportTab {
  tab: ShippingSupportContentTab
  locale: string
  html: string
  version: string
  updated_at: string
}

const endpoint = '/api/admin/content/shipping-support-content'
const maximumRequestAttempts = 3

const isRetryableRequestFailure = (error: unknown): boolean => {
  if (!isAxiosError(error)) return false
  const status = error.response?.status
  return status === undefined || status === 408 || status === 429 || status >= 500
}

const retryRequest = async <T>(operation: () => Promise<T>): Promise<T> => {
  for (let attempt = 1; attempt <= maximumRequestAttempts; attempt += 1) {
    try {
      return await operation()
    } catch (error) {
      if (attempt === maximumRequestAttempts || !isRetryableRequestFailure(error)) throw error
      await new Promise(resolve => setTimeout(resolve, 250 * 2 ** (attempt - 1)))
    }
  }
  throw new Error('Shipping support content request attempts were exhausted')
}

export const shippingSupportContentApi = {
  async get(locale: string): Promise<ShippingSupportContentResponse> {
    const response = await retryRequest(() => axios.get<ShippingSupportContentResponse>(endpoint, { params: { locale }, timeout: 10000, suppressGlobalErrorToast: true }))
    return response.data
  },
  async updateTab(locale: string, tab: ShippingSupportContentTab, html: string, expectedVersion: string): Promise<SavedShippingSupportTab> {
    const { data } = await axios.put<SavedShippingSupportTab>(`${endpoint}/tabs/${tab}`, {
      locale, html, expected_version: expectedVersion,
    }, { timeout: 10000, suppressGlobalErrorToast: true })
    if (data?.tab !== tab || data?.locale !== locale || typeof data.html !== 'string' || !data.version) {
      throw new Error('Invalid shipping support tab save response')
    }
    return data
  },
  async previewTabTranslation(tab: ShippingSupportContentTab, html: string, targetLocale: string, signal: AbortSignal): Promise<ShippingSupportTabTranslationPreview> {
    const { data } = await axios.post<ShippingSupportTabTranslationPreview>(`${endpoint}/translation-preview`, {
      tab, html, source_locale: 'zh_cn', target_locale: targetLocale,
    }, { signal, timeout: 50000, suppressGlobalErrorToast: true })
    if (data?.tab !== tab || data?.target_locale !== targetLocale || !data.html?.trim() || typeof data.expected_version !== 'string') {
      throw new Error('Invalid shipping support tab translation response')
    }
    return data
  },
  async uploadImage(formData: FormData): Promise<MediaAsset> {
    const path = `${endpoint}/assets`
    const response = await axios.post(path, formData, { suppressGlobalErrorToast: true })
    const payload = requireApiObject(unwrapApiPayload(response, path), path)
    return requireApiObjectField<MediaAsset>(payload, 'asset', path)
  },
}

export default shippingSupportContentApi
