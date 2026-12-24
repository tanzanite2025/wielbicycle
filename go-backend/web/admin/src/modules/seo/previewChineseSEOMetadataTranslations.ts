import axios from '@/utils/axios'
import { requireApiArray, requireApiObject, unwrapApiPayload } from '@/utils/apiResponse'
import type { SEOMetadataTranslationRow, SEOSettings } from './types'

export const seoMetadataFields = [
  { key: 'meta_title', label: 'Meta 标题', limit: 160 },
  { key: 'meta_description', label: 'Meta 描述', limit: 320 },
] as const

export async function previewChineseSEOMetadataTranslations(
  source: SEOSettings, targetLocales: string[], signal: AbortSignal,
): Promise<SEOMetadataTranslationRow[]> {
  const endpoint = '/api/admin/seo/metadata/translation-preview'
  const response = await axios.post(endpoint, { source_locale: 'zh_cn', ...source }, {
    signal, timeout: 40000, suppressGlobalErrorToast: true,
  })
  const rows = requireApiArray<unknown>(unwrapApiPayload(response, endpoint), endpoint)
  const remaining = new Set(targetLocales)
  const translations = new Map<string, SEOMetadataTranslationRow>()
  for (const raw of rows) {
    const data = requireApiObject(raw, endpoint)
    if (!remaining.delete(data.locale)) throw new Error('翻译预览包含重复或未知的语言')
    const row: SEOMetadataTranslationRow = { locale: data.locale }
    for (const { key } of seoMetadataFields) {
      if (!source[key].trim()) continue
      const value = data[key]
      if (typeof value !== 'string' || !value.trim()) throw new Error('翻译预览中有字段缺失')
      row[key] = value.trim()
    }
    translations.set(row.locale, row)
  }
  if (remaining.size) throw new Error('翻译预览缺少目标语言')
  return targetLocales.map(locale => translations.get(locale)!)
}
