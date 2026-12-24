import axios from '@/utils/axios'
import type { FAQItemLike } from '@/lib/faqAdminPresentation'
import {
  requireApiAcknowledgement,
  requireApiArrayField,
  requireApiBooleanField,
  requireApiField,
  requireApiNumberField,
  requireApiObject,
  requireApiObjectField,
  requireApiPagination,
  requireApiStringField,
  unwrapApiPayload,
} from '@/utils/apiResponse'

type APIID = string | number
type APIParams = Record<string, any>
type APIPayload = Record<string, any>

const readPayload = (response: unknown, endpoint: string) => (
  unwrapApiPayload(response, endpoint)
)

const readObjectPayload = (response: unknown, endpoint: string) => (
  requireApiObject(readPayload(response, endpoint), endpoint)
)

export const faqAdminApi = {
  async listFAQs(params: APIParams = {}) {
    const endpoint = '/api/admin/faqs'
    const response = await axios.get(endpoint, { params })
    const body = requireApiObject(response.data, endpoint, 'response body')
    const payload = readObjectPayload(response, endpoint)
    requireApiArrayField(payload, 'faqs', endpoint)
    requireApiPagination(body, payload, endpoint)
    return payload
  },

  async listFAQGroups(params: APIParams = {}) {
    const endpoint = '/api/admin/faqs/grouped'
    const payload = readObjectPayload(await axios.get(endpoint, { params, suppressGlobalErrorToast: true }), endpoint)
    requireApiArrayField(payload, 'pages', endpoint)
    requireApiNumberField(payload, 'total', endpoint)
    return payload
  },

  async getFAQ(id: APIID): Promise<FAQItemLike> {
    const endpoint = `/api/admin/faqs/${id}`
    return requireApiObjectField(readObjectPayload(await axios.get(endpoint, { suppressGlobalErrorToast: true }), endpoint), 'faq', endpoint)
  },

  async createFAQ(payload: APIPayload) {
    const endpoint = '/api/admin/faqs'
    return requireApiObjectField(readObjectPayload(await axios.post(endpoint, payload, { suppressGlobalErrorToast: true }), endpoint), 'faq', endpoint)
  },

  async updateFAQ(id: APIID, payload: APIPayload) {
    const endpoint = `/api/admin/faqs/${id}`
    return requireApiObjectField(readObjectPayload(await axios.put(endpoint, payload, { suppressGlobalErrorToast: true }), endpoint), 'faq', endpoint)
  },

  async deleteFAQ(id: APIID) {
    const endpoint = `/api/admin/faqs/${id}`
    return requireApiAcknowledgement(await axios.delete(endpoint, { suppressGlobalErrorToast: true }), endpoint)
  },

  async deleteFAQs(ids: APIID[]) {
    const endpoint = '/api/admin/faqs/batch-delete'
    const result = readObjectPayload(await axios.post(endpoint, { faq_ids: ids }, { suppressGlobalErrorToast: true }), endpoint)
    requireApiNumberField(result, 'deleted', endpoint)
    requireApiNumberField(result, 'total', endpoint)
    return result
  },

  async listStructure(locale: string) {
    const endpoint = '/api/admin/faqs/structure'
    const payload = readObjectPayload(await axios.get(endpoint, { params: { locale }, suppressGlobalErrorToast: true }), endpoint)
    requireApiArrayField(payload, 'pages', endpoint)
    return payload
  },

  async listFrontendMaintainedPages() {
    const endpoint = '/api/admin/faqs/structure'
    const payload = readObjectPayload(await axios.get(endpoint, { suppressGlobalErrorToast: true }), endpoint)
    return requireApiArrayField(payload, 'frontend_maintained_pages', endpoint).map(page => {
      const title = requireApiObjectField(page, 'title', endpoint)
      return {
        route_path: requireApiStringField(page, 'route_path', endpoint),
        content_source: requireApiStringField(page, 'content_source', endpoint),
        title: {
          'zh-CN': requireApiStringField(title, 'zh-CN', endpoint),
          'en-US': requireApiStringField(title, 'en-US', endpoint),
        },
      }
    })
  },

  async updatePage(pageID: APIID, payload: APIPayload) {
    const endpoint = `/api/admin/faqs/pages/${pageID}`
    return requireApiObjectField(readObjectPayload(await axios.put(endpoint, payload, { suppressGlobalErrorToast: true }), endpoint), 'page', endpoint)
  },

  async syncRoutes() {
    const endpoint = '/api/admin/faqs/routes/sync'
    const result = readObjectPayload(await axios.post(endpoint, undefined, { suppressGlobalErrorToast: true }), endpoint)
    const manifestVersion = requireApiStringField(result, 'manifest_version', endpoint)
    requireApiNumberField(result, 'total', endpoint)
    const frontendDirectoryVerified = 'frontend_directory_verified' in result
      && requireApiBooleanField(result, 'frontend_directory_verified', endpoint)
    return { manifestVersion, frontendDirectoryVerified }
  },
}

export default faqAdminApi
