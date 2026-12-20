import { isAxiosError } from 'axios'
import axios from '@/utils/axios'
import type { MediaAsset } from '@/api/media'
import { requireApiObject, requireApiObjectField, unwrapApiPayload } from '@/utils/apiResponse'

export interface ShippingSupportContent {
  overview: string
  delivery_issues: string
  updated_at: string
}

export interface ShippingSupportContentResponse {
  content: ShippingSupportContent
  locale: string
  requested_locale: string
  fallback: boolean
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
  async update(locale: string, content: ShippingSupportContent): Promise<ShippingSupportContentResponse> {
    // Repeating this PUT is safe because it replaces the same locale's complete content.
    const response = await retryRequest(() => axios.put<ShippingSupportContentResponse>(endpoint, { locale, content }, { timeout: 10000, suppressGlobalErrorToast: true }))
    return response.data
  },
  async uploadImage(formData: FormData): Promise<MediaAsset> {
    const path = `${endpoint}/assets`
    const response = await axios.post(path, formData, { suppressGlobalErrorToast: true })
    const payload = requireApiObject(unwrapApiPayload(response, path), path)
    return requireApiObjectField<MediaAsset>(payload, 'asset', path)
  },
}

export default shippingSupportContentApi
