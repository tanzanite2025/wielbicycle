import axios from '@/utils/axios'
import type { MediaAsset } from '@/api/media'
import {
  requireApiObject,
  requireApiObjectField,
  unwrapApiPayload,
} from '@/utils/apiResponse'

export interface RefundCancellationPolicyImage {
  url: string
  alt: string
  caption: string
}

export interface RefundCancellationPolicySection {
  id: string
  title: string
  body: string
  bullets: string[]
  image?: RefundCancellationPolicyImage | null
}

export interface RefundCancellationPolicy {
  intro?: string
  sections: RefundCancellationPolicySection[]
  contact_label: string
  contact_url: string
  updated_at: string
}

export interface RefundCancellationPolicyEditor extends Omit<RefundCancellationPolicy, 'sections' | 'intro'> {
  body: string
}

export const REFUND_CANCELLATION_POLICY_BODY_SECTION_ID = 'policy-body'

export interface RefundCancellationPolicyResponse {
  policy: RefundCancellationPolicy
  locale: string
  requested_locale: string
  fallback: boolean
  version?: string
}

export interface RefundCancellationPolicyTranslationPreview {
  policy: RefundCancellationPolicy
  target: RefundCancellationPolicyResponse
}

export const createEditableStorefrontPolicyApi = (endpoint: string) => ({
  async get(locale: string): Promise<RefundCancellationPolicyResponse> {
    const response = await axios.get<RefundCancellationPolicyResponse>(endpoint, {
      params: { locale },
      suppressGlobalErrorToast: true,
    })
    return response.data
  },

  async getPublishedTargetLocales(signal: AbortSignal): Promise<string[]> {
    const response = await axios.get<{ published_locales: string[] }>(`${endpoint}/publication-status`, {
      signal,
      suppressGlobalErrorToast: true,
    })
    const publishedLocales = response.data?.published_locales
    if (!Array.isArray(publishedLocales) || !publishedLocales.every(locale => typeof locale === 'string')) {
      throw new Error('Invalid policy publication status')
    }
    return publishedLocales
  },

  async update(locale: string, policy: RefundCancellationPolicy, expectedVersion: string): Promise<RefundCancellationPolicyResponse> {
    const response = await axios.put<RefundCancellationPolicyResponse>(endpoint, { locale, policy, expected_version: expectedVersion }, { suppressGlobalErrorToast: true })
    return response.data
  },

  async previewTranslation(policy: RefundCancellationPolicy, targetLocale: string, signal: AbortSignal): Promise<RefundCancellationPolicyTranslationPreview> {
    const response = await axios.post<RefundCancellationPolicyTranslationPreview>(endpoint + '/translation-preview', {
      source_locale: 'zh_cn', target_locale: targetLocale, policy,
    }, { signal, timeout: 50000, suppressGlobalErrorToast: true })
    const preview = response.data
    if (!Array.isArray(preview?.policy?.sections) || !preview.policy.sections.length || preview.target?.requested_locale !== targetLocale || typeof preview.target.version !== 'string') {
      throw new Error('Invalid policy translation preview')
    }
    return preview
  },

  async uploadImage(formData: FormData): Promise<MediaAsset> {
    const path = `${endpoint}/assets`
    const response = await axios.post(path, formData, { suppressGlobalErrorToast: true })
    const payload = requireApiObject(unwrapApiPayload(response, path), path)
    return requireApiObjectField<MediaAsset>(payload, 'asset', path)
  },
})

export type EditableStorefrontPolicyApi = ReturnType<typeof createEditableStorefrontPolicyApi>

export const refundCancellationPolicyApi = createEditableStorefrontPolicyApi('/api/admin/content/refund-cancellation-policy')

export default refundCancellationPolicyApi
