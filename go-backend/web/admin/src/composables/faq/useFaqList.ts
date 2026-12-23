import { computed, reactive, ref, watch } from 'vue'
import type { ComputedRef, Ref } from 'vue'
import { faqAdminApi } from '@/api/faq'
import { toast } from 'vue-sonner'
import { translateAdmin as t } from '@/i18n'
import {
  buildPageFilterOptions
} from '@/lib/faqAdminPresentation'
import type { FAQID, FAQItemLike, FAQStructureMap, FAQStructurePage } from '@/lib/faqAdminPresentation'

interface UseFaqListOptions {
  faqStructures: FAQStructureMap
  activeStructureLocale?: Ref<string> | ComputedRef<string>
}

export interface FAQFilters {
  search: string
  page_id: string
  status: string
  locale: string
}

export interface FAQPagination {
  total: number
}

interface FAQGroupsPayload {
  pages?: FAQStructurePage[]
  total?: number
}

export function useFaqList({ faqStructures, activeStructureLocale }: UseFaqListOptions) {
  const loading = ref(false)
  let latestListRequest = 0
  let latestListResult: Promise<boolean>
  let displayedFilterKey = ''
  const faqs = ref<FAQItemLike[]>([])
  const faqGroups = ref<FAQStructurePage[]>([])
  const selectedFAQs = ref<FAQItemLike[]>([])
  const filters = reactive<FAQFilters>({
    search: '',
    page_id: 'all',
    status: 'all',
    locale: activeStructureLocale?.value || 'all'
  })
  const pagination = reactive<FAQPagination>({ total: 0 })

  const pageFilterOptions = computed(() => buildPageFilterOptions(faqStructures, filters.locale))

  const buildFilterParams = (): Record<string, string> => ({
    ...(filters.search.trim() ? { search: filters.search.trim() } : {}),
    ...(filters.page_id !== 'all' ? { page_id: filters.page_id } : {}),
    ...(filters.status !== 'all' ? { status: filters.status } : {}),
    ...(filters.locale !== 'all' ? { locale: filters.locale } : {})
  })

  const loadFilteredFAQGroups = async (request: number): Promise<boolean> => {
    const params = buildFilterParams()
    const filterKey = JSON.stringify(params)
    if (displayedFilterKey !== filterKey) {
      faqGroups.value = []
      faqs.value = []
      selectedFAQs.value = []
      pagination.total = 0
    }
    loading.value = true
    try {
      const payload = await faqAdminApi.listFAQGroups(params) as FAQGroupsPayload
      if (request !== latestListRequest) return latestListResult
      displayedFilterKey = filterKey
      faqGroups.value = payload.pages || []
      faqs.value = faqGroups.value.flatMap((page) => page.faqs || [])
      pagination.total = payload.total ?? faqs.value.length
      selectedFAQs.value = []
      return true
    } catch (error) {
      if (request !== latestListRequest) return latestListResult
      console.error('Failed to fetch FAQs:', error)
      toast.error(t('faqAdmin.listLoadFailed'))
      return false
    } finally {
      if (request === latestListRequest) loading.value = false
    }
  }

  const fetchFAQs = (): Promise<boolean> => {
    latestListResult = loadFilteredFAQGroups(++latestListRequest)
    return latestListResult
  }

  const applyFilters = (): void => {
    fetchFAQs()
  }

  const resetFilters = (): void => {
    Object.assign(filters, {
      search: '',
      page_id: 'all',
      status: 'all',
      locale: filters.locale
    })
    fetchFAQs()
  }

  const setLocale = async (locale: string, { fetch = true }: { fetch?: boolean } = {}): Promise<void> => {
    if (locale && filters.locale !== locale) {
      filters.locale = locale
      filters.page_id = 'all'
    }
    if (fetch) await fetchFAQs()
  }

  const isSelected = (faqID?: FAQID | null): boolean => selectedFAQs.value.some((faq) => faq.id === faqID)

  const toggleFAQ = (faq: FAQItemLike, checked: boolean | string): void => {
    if (checked === true && !isSelected(faq.id)) {
      selectedFAQs.value = [...selectedFAQs.value, faq]
    } else if (checked !== true) {
      selectedFAQs.value = selectedFAQs.value.filter((selected) => selected.id !== faq.id)
    }
  }

  watch(activeStructureLocale, (locale) => {
    if (locale && filters.locale === 'all') {
      filters.locale = locale
    }
  })

  return {
    loading,
    faqs,
    faqGroups,
    selectedFAQs,
    filters,
    pagination,
    pageFilterOptions,
    fetchFAQs,
    setLocale,
    applyFilters,
    resetFilters,
    isSelected,
    toggleFAQ
  }
}
