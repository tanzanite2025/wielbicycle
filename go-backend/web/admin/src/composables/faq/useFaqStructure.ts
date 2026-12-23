import { computed, reactive, ref, watch } from 'vue'
import type { ComputedRef, Ref } from 'vue'
import { toast } from 'vue-sonner'
import { isAxiosError } from 'axios'
import { translateAdmin as t } from '@/i18n'
import { faqAdminApi } from '@/api/faq'
import { buildStructurePageOptions } from '@/lib/faqAdminPresentation'
import type { AdminLanguage, FAQStructureMap, FAQStructurePage } from '@/lib/faqAdminPresentation'

interface UseFaqStructureOptions {
  languages?: Ref<AdminLanguage[]> | ComputedRef<AdminLanguage[]>
  defaultLocale?: Ref<string> | ComputedRef<string>
  onChanged: () => Promise<boolean>
}

export interface FAQPageForm {
  page_id: string
  route_path: string
  domain: string
  locale: string
  title: string
  subtitle: string
  status: string
  sort_order: number
}

interface FAQStructurePayload {
  pages?: FAQStructurePage[]
}

export function useFaqStructure({ languages, defaultLocale, onChanged }: UseFaqStructureOptions) {
  const pendingStructureRequests = ref(0)
  const syncingRoutes = ref(false)
  const structureLoading = computed(() => syncingRoutes.value || pendingStructureRequests.value > 0)
  const latestRequestByLocale = new Map<string, Promise<boolean>>()
  const frontendMaintainedPages = ref<Awaited<ReturnType<typeof faqAdminApi.listFrontendMaintainedPages>>>([])
  const frontendPageDirectoryUnavailable = ref(false)
  let directoryRequest = 0
  const faqStructures = reactive<FAQStructureMap>({})
  const localeCodes = computed(() => (languages?.value || [])
    .filter((language) => language.enabled !== false && language.code)
    .map((language) => language.code))
  const resolveDefaultLocale = (): string => defaultLocale?.value || localeCodes.value[0] || ''
  const activeStructureLocale = ref(resolveDefaultLocale())
  const pageDialogVisible = ref(false)
  const pageSubmitting = ref(false)
  const lockedPageRoutePath = ref('')

  const pageForm = reactive<FAQPageForm>({
    page_id: '',
    route_path: '',
    domain: '',
    locale: '',
    title: '',
    subtitle: '',
    status: 'active',
    sort_order: 0,
  })

  const faqStructure = computed(() => faqStructures[activeStructureLocale.value] || [])
  const allStructurePages = computed(() => Object.values(faqStructures).flat().filter(Boolean) as FAQStructurePage[])
  const structurePageOptions = computed(() => (
    buildStructurePageOptions(faqStructure.value, allStructurePages.value)
  ))

  const syncStructureLocales = (codes: string[]): void => {
    for (const locale of Object.keys(faqStructures)) {
      if (!codes.includes(locale)) delete faqStructures[locale]
    }
    for (const locale of codes) {
      if (!Object.prototype.hasOwnProperty.call(faqStructures, locale)) {
        faqStructures[locale] = []
      }
    }
    if (!codes.includes(activeStructureLocale.value)) {
      activeStructureLocale.value = resolveDefaultLocale()
    }
  }

  const refreshFrontendMaintainedPageDirectory = async (): Promise<boolean> => {
    const request = ++directoryRequest
    try {
      const pages = await faqAdminApi.listFrontendMaintainedPages()
      if (request !== directoryRequest) return false
      frontendMaintainedPages.value = pages
      frontendPageDirectoryUnavailable.value = false
      return true
    } catch {
      if (request === directoryRequest) frontendPageDirectoryUnavailable.value = true
      return false
    }
  }

  const fetchFAQStructure = (locale = activeStructureLocale.value): Promise<boolean> => {
    if (!locale) return Promise.resolve(false)
    pendingStructureRequests.value++
    const request: Promise<boolean> = faqAdminApi.listStructure(locale).then((payload: FAQStructurePayload) => {
      const latest = latestRequestByLocale.get(locale)
      if (latest && latest !== request) return latest
      faqStructures[locale] = payload.pages || []
      return true
    }).catch(error => {
      const latest = latestRequestByLocale.get(locale)
      if (latest && latest !== request) return latest
      console.error('Failed to fetch FAQ structure:', error)
      toast.error(t('faqAdmin.structureLoadFailed'), { id: 'faq-structure-load-failed' })
      return false
    }).finally(() => {
      pendingStructureRequests.value--
    })
    latestRequestByLocale.set(locale, request)
    return request
  }

  const refreshFAQStructure = async (): Promise<boolean> => {
    const results = await Promise.all(localeCodes.value.map(locale => fetchFAQStructure(locale)))
    return results.length > 0 && results.every(Boolean)
  }

  const switchStructureLocale = async (locale: string): Promise<void> => {
    if (!locale || !localeCodes.value.includes(locale)) return
    activeStructureLocale.value = locale
    await fetchFAQStructure(locale)
  }

  const showPageDialog = (page: FAQStructurePage): void => {
    lockedPageRoutePath.value = page.route_path || ''
    Object.assign(pageForm, {
      page_id: page.page_id,
      route_path: lockedPageRoutePath.value,
      domain: page.domain || '',
      locale: page.locale || activeStructureLocale.value,
      title: page.title || '',
      subtitle: page.subtitle || '',
      status: page.status || 'active',
      sort_order: Number(page.sort_order || 0),
    })
    pageDialogVisible.value = true
  }

  const submitPageForm = async (): Promise<void> => {
    if (!pageForm.page_id || !pageForm.locale || !pageForm.title.trim()) {
      toast.error(t('faqAdmin.checkPageFields'))
      return
    }

    pageSubmitting.value = true
    try {
      await faqAdminApi.updatePage(pageForm.page_id, {
        route_path: lockedPageRoutePath.value,
        domain: pageForm.domain.trim(),
        locale: pageForm.locale,
        title: pageForm.title.trim(),
        subtitle: pageForm.subtitle.trim(),
        status: pageForm.status,
        sort_order: Math.max(0, Number(pageForm.sort_order || 0)),
      })
      toast.success(t('faqAdmin.pageSaved'))
      pageDialogVisible.value = false
      await onChanged()
    } catch (error) {
      console.error('Failed to save FAQ page:', error)
      toast.error(t('faqAdmin.pageSaveFailed'))
    } finally {
      pageSubmitting.value = false
    }
  }

  const syncStorefrontRoutes = async (): Promise<void> => {
    if (syncingRoutes.value) return
    syncingRoutes.value = true
    try {
      const { manifestVersion, frontendDirectoryVerified } = await faqAdminApi.syncRoutes()
      if (!await onChanged()) toast.error(t('faqAdmin.syncRefreshFailed'))
      else if (!frontendDirectoryVerified) toast.warning(t('faqAdmin.syncDirectoryUnverified', { version: manifestVersion }))
      else toast.success(t('faqAdmin.routesSynced', { version: manifestVersion }))
    } catch (error) {
      console.error('Failed to sync storefront FAQ routes:', error)
      const mismatch = isAxiosError(error) && error.response?.data?.code === 'faq_directory_mismatch'
      toast.error(t(mismatch ? 'faqAdmin.syncDirectoryMismatch' : 'faqAdmin.syncFailed'))
    } finally {
      syncingRoutes.value = false
    }
  }

  watch(localeCodes, (codes) => {
    syncStructureLocales(codes)
  }, { immediate: true })

  return {
    frontendMaintainedPages,
    frontendPageDirectoryUnavailable,
    refreshFrontendMaintainedPageDirectory,
    structureLoading,
    faqStructures,
    activeStructureLocale,
    faqStructure,
    allStructurePages,
    structurePageOptions,
    pageDialogVisible,
    pageSubmitting,
    pageForm,
    fetchFAQStructure,
    refreshFAQStructure,
    switchStructureLocale,
    showPageDialog,
    submitPageForm,
    syncStorefrontRoutes,
  }
}
