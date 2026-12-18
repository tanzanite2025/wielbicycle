import axios from '@/utils/axios'

export interface DownloadDocumentRecord {
  id: number
  title: string
  summary: string
  category: string
  locale: string
  version: string
  applicable_scope: string
  file_asset_id: number
  status: 'draft' | 'published' | 'archived'
  sort_order: number
  published_at?: string | null
  created_at?: string
  updated_at?: string
}

export interface DownloadDocumentListResponse {
  documents: DownloadDocumentRecord[]
  pagination: {
    page: number
    page_size: number
    total: number
    total_pages: number
  }
}

const readPayload = <T>(response: { data?: { data?: T } | T }): T => {
  const body = response.data
  if (body && typeof body === 'object' && 'data' in body && body.data !== undefined) return body.data as T
  return body as T
}

export const downloadDocumentsApi = {
  async list(params: Record<string, unknown> = {}): Promise<DownloadDocumentListResponse> {
    return readPayload(await axios.get('/api/admin/content/downloads', { params }))
  },
  async create(payload: Partial<DownloadDocumentRecord>): Promise<DownloadDocumentRecord> {
    const result = readPayload<{ document: DownloadDocumentRecord }>(await axios.post('/api/admin/content/downloads', payload))
    return result.document
  },
  async update(id: number, payload: Partial<DownloadDocumentRecord>): Promise<DownloadDocumentRecord> {
    const result = readPayload<{ document: DownloadDocumentRecord }>(await axios.put(`/api/admin/content/downloads/${id}`, payload))
    return result.document
  },
  async updateStatus(id: number, status: DownloadDocumentRecord['status']): Promise<DownloadDocumentRecord> {
    const result = readPayload<{ document: DownloadDocumentRecord }>(await axios.patch(`/api/admin/content/downloads/${id}/status`, { status }))
    return result.document
  },
  async remove(id: number): Promise<void> {
    await axios.delete(`/api/admin/content/downloads/${id}`)
  },
}

export default downloadDocumentsApi
