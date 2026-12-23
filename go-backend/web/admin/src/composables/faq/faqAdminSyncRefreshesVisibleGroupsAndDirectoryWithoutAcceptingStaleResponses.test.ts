import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { effectScope } from 'vue'
import { toast } from 'vue-sonner'
import axios from '@/utils/axios'
import { translateAdmin as t } from '@/i18n'
import { useFaqAdmin } from '@/composables/useFaqAdmin'

vi.mock('@/utils/axios', () => ({ default: { get: vi.fn(), post: vi.fn() } }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => ({ hasPermission: () => true }) }))
vi.mock('vue-sonner', () => ({ toast: { success: vi.fn(), error: vi.fn(), warning: vi.fn() } }))
vi.mock('vue', async importOriginal => ({ ...await importOriginal<typeof import('vue')>(), onMounted: vi.fn() }))

let testScope: ReturnType<typeof effectScope>
const directory = [{ route_path: '/policies/privacy', title: { 'en-US': 'Privacy', 'zh-CN': '隐私' }, content_source: 'app/i18n/page-messages/privacy/' }]
let failOneLocale = false
let omitDirectory = false

beforeEach(() => {
  vi.resetAllMocks()
  failOneLocale = false
  omitDirectory = false
  testScope = effectScope()
  vi.mocked(axios.post).mockResolvedValue({ data: { data: { manifest_version: 'version', total: 1, frontend_directory_verified: true } } })
  vi.mocked(axios.get).mockImplementation(async (url, config) => {
    if (url.endsWith('/grouped')) return { data: { pages: [{ page_id: 'updated', locale: config?.params.locale }], total: 1 } }
    if (config?.params?.locale) {
      if (failOneLocale && config.params.locale === 'en') throw new Error('language unavailable')
      return { data: { pages: [] } }
    }
    return { data: omitDirectory ? { pages: [] } : { pages: [], frontend_maintained_pages: directory } }
  })
})

afterEach(() => testScope.stop())

it('refreshes visible groups, languages and directory after one sync even on a double click', async () => {
  const admin = testScope.run(useFaqAdmin)!
  await Promise.all([admin.syncStorefrontRoutes(), admin.syncStorefrontRoutes()])
  expect(axios.post).toHaveBeenCalledTimes(1)
  expect(admin.faqGroups.value[0]?.page_id).toBe('updated')
  expect(admin.frontendMaintainedPages.value).toEqual(directory)
  expect(axios.get).toHaveBeenCalledWith('/api/admin/faqs/structure', expect.objectContaining({ params: { locale: 'en' } }))
  expect(toast.success).toHaveBeenCalledWith(t('faqAdmin.routesSynced', { version: 'version' }))
})

it('distinguishes an unverified legacy manifest from conflicting deployed FAQ ownership', async () => {
  const admin = testScope.run(useFaqAdmin)!
  vi.mocked(axios.post).mockResolvedValueOnce({ data: { data: { manifest_version: 'legacy', total: 1 } } })
  await admin.syncStorefrontRoutes()
  expect(toast.warning).toHaveBeenCalledWith(t('faqAdmin.syncDirectoryUnverified', { version: 'legacy' }))
  vi.mocked(axios.post).mockRejectedValueOnce({ isAxiosError: true, response: { data: { code: 'faq_directory_mismatch' } } })
  await admin.syncStorefrontRoutes()
  expect(toast.error).toHaveBeenCalledWith(t('faqAdmin.syncDirectoryMismatch'))
  expect(toast.success).not.toHaveBeenCalled()
})

it('retains the previous directory on an old API and retries failed reads without repeating the sync', async () => {
  const admin = testScope.run(useFaqAdmin)!
  await admin.refreshFAQs()
  omitDirectory = true
  await admin.syncStorefrontRoutes()
  expect(admin.frontendPageDirectoryUnavailable.value).toBe(true)
  expect(admin.frontendMaintainedPages.value).toEqual(directory)
  expect(toast.success).not.toHaveBeenCalled()
  expect(toast.error).toHaveBeenCalledWith(t('faqAdmin.syncRefreshFailed'))
  omitDirectory = false
  failOneLocale = true
  expect(await admin.refreshFAQs()).toBe(false)
  expect(admin.faqRefreshIncomplete.value).toBe(true)
  failOneLocale = false
  expect(await admin.refreshFAQs()).toBe(true)
  expect(admin.faqRefreshIncomplete.value).toBe(false)
  expect(admin.frontendPageDirectoryUnavailable.value).toBe(false)
  expect(axios.post).toHaveBeenCalledTimes(1)
})

it('ignores a late response after the operator switches languages', async () => {
  const admin = testScope.run(useFaqAdmin)!
  let finishOldRequest!: (response: { data: unknown }) => void
  vi.mocked(axios.get).mockImplementationOnce(() => new Promise(resolve => { finishOldRequest = resolve }))
  const previousRefresh = admin.refreshFAQs()
  await admin.switchStructureLocale('de')
  finishOldRequest({ data: { pages: [{ page_id: 'stale', locale: 'zh_cn' }], total: 1 } })
  expect(await previousRefresh).toBe(true)
  expect(admin.faqRefreshIncomplete.value).toBe(false)
  expect(admin.faqGroups.value).toEqual([{ page_id: 'updated', locale: 'de' }])
})
