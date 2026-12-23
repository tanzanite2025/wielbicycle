import { computed, onMounted, reactive, ref } from 'vue'
import { toast } from 'vue-sonner'
import { useAdminI18n } from '@/i18n'
import { buildLocalizedStorefrontLanguageOptions, normalizeLocaleCode } from '@/lib/languages'
import { faqAdminApi } from '@/api/faq'
import { useFaqEditor } from '@/composables/faq/useFaqEditor'
import { useFaqList } from '@/composables/faq/useFaqList'
import { useFaqStructure } from '@/composables/faq/useFaqStructure'
import { useSupportedLanguages } from '@/composables/useSupportedLanguages'
import {
  domainName,
  buildFaqStatusFilterOptions,
  plainTextFromHTML,
  routeStatusName,
  routeStatusTone,
  statusName,
  statusTone,
  visibilityName,
  visibilityTone
} from '@/lib/faqAdminPresentation'
import type { FAQID, FAQItemLike } from '@/lib/faqAdminPresentation'
import { useAuthStore } from '@/stores/auth'

type ConfirmationType = '' | 'delete' | 'batch-delete'
type ConfirmationTarget = FAQItemLike | FAQItemLike[] | null

interface ConfirmationState {
  open: boolean
  type: ConfirmationType
  target: ConfirmationTarget
  title: string
  description: string
  confirmLabel: string
}

export function useFaqAdmin() {
  const { locale: adminLocale, t } = useAdminI18n()
  const authStore = useAuthStore()
  const hasPermission = (permission: string): boolean => authStore.hasPermission(permission)
  const confirmation = reactive<ConfirmationState>({
    open: false,
    type: '',
    target: null,
    title: '',
    description: '',
    confirmLabel: t('faqAdmin.delete')
  })

  const supportedLanguages = useSupportedLanguages()
  const structureLocales = computed(() => buildLocalizedStorefrontLanguageOptions(supportedLanguages.enabledLanguages.value, adminLocale.value))
  const displayLocaleName = (code?: string | null): string => {
    const normalizedCode = normalizeLocaleCode(code)
    return structureLocales.value.find((option) => option.value === normalizedCode)?.label || code || '-'
  }
  const statusFilterOptions = computed(buildFaqStatusFilterOptions)
  const faqRefreshIncomplete = ref(false)
  let latestRefresh = 0

  const structure = useFaqStructure({
    languages: supportedLanguages.enabledLanguages,
    defaultLocale: supportedLanguages.defaultLocale,
    onChanged: () => refreshFAQs()
  })
  const list = useFaqList({
    faqStructures: structure.faqStructures,
    activeStructureLocale: structure.activeStructureLocale
  })
  const editor = useFaqEditor({
    faqStructures: structure.faqStructures,
    activeStructureLocale: structure.activeStructureLocale,
    defaultLocale: supportedLanguages.defaultLocale,
    onChanged: () => refreshFAQs()
  })

  async function refreshFAQs(): Promise<boolean> {
    const request = ++latestRefresh
    const results = await Promise.all([
      list.fetchFAQs(),
      structure.refreshFAQStructure(),
      structure.refreshFrontendMaintainedPageDirectory(),
    ])
    if (request !== latestRefresh) return false
    faqRefreshIncomplete.value = !results.every(Boolean)
    return !faqRefreshIncomplete.value
  }

  const switchStructureLocale = async (locale: string): Promise<void> => {
    await Promise.all([structure.switchStructureLocale(locale), list.setLocale(locale)])
  }

  const requestDelete = (faq: FAQItemLike): void => {
    Object.assign(confirmation, {
      open: true,
      type: 'delete',
      target: faq,
      title: t('faqAdmin.deleteTitle'),
      description: t('faqAdmin.deleteDescription', { question: faq.question || faq.id || '-' }),
      confirmLabel: t('faqAdmin.delete')
    })
  }

  const requestBatchDelete = (): void => {
    Object.assign(confirmation, {
      open: true,
      type: 'batch-delete',
      target: [...list.selectedFAQs.value],
      title: t('faqAdmin.batchDeleteTitle'),
      description: t('faqAdmin.batchDeleteDescription', { count: list.selectedFAQs.value.length }),
      confirmLabel: t('faqAdmin.batchDelete')
    })
  }

  const executeConfirmedAction = async (): Promise<void> => {
    const { type, target } = confirmation
    confirmation.open = false
    if (!target) return

    try {
      if (type === 'delete') {
        const faq = target as FAQItemLike
        await faqAdminApi.deleteFAQ(faq.id as FAQID)
        toast.success(t('faqAdmin.deleted'))
      } else if (type === 'batch-delete') {
        const faqs = Array.isArray(target) ? target : []
        const payload = await faqAdminApi.deleteFAQs(faqs.map((faq) => faq.id as FAQID)) as { deleted?: number }
        toast.success(t('faqAdmin.batchDeleted', { count: payload.deleted ?? faqs.length }))
      }
      await refreshFAQs()
    } catch (error) {
      console.error('Failed to delete FAQs:', error)
      toast.error(t('faqAdmin.deleteFailed'))
    }
  }

  onMounted(async () => {
    await supportedLanguages.fetchLanguages()
    list.setLocale(structure.activeStructureLocale.value, { fetch: false })
    await refreshFAQs()
  })

  return {
    loading: list.loading,
    frontendMaintainedPages: structure.frontendMaintainedPages,
    frontendPageDirectoryUnavailable: structure.frontendPageDirectoryUnavailable,
    faqRefreshIncomplete,
    refreshFAQs,
    adminLocale,
    faqGroups: list.faqGroups,
    structureLoading: structure.structureLoading,
    activeStructureLocale: structure.activeStructureLocale,
    selectedFAQs: list.selectedFAQs,
    dialogVisible: editor.dialogVisible,
    dialogMode: editor.dialogMode,
    submitting: editor.submitting,
    placementLocked: editor.placementLocked,
    pageDialogVisible: structure.pageDialogVisible,
    pageSubmitting: structure.pageSubmitting,
    formErrors: editor.formErrors,
    filters: list.filters,
    pagination: list.pagination,
    faqForm: editor.faqForm,
    pageForm: structure.pageForm,
    confirmation,
    statusFilterOptions,
    structureLocales,
    languageOptions: structureLocales,
    structurePageOptions: structure.structurePageOptions,
    faqPageOptions: editor.faqPageOptions,
    pageFilterOptions: list.pageFilterOptions,
    hasPermission,
    localeName: displayLocaleName,
    statusName,
    statusTone,
    visibilityName,
    visibilityTone,
    routeStatusName,
    routeStatusTone,
    domainName,
    plainTextFromHTML,
    clearFieldError: editor.clearFieldError,
    updateFAQAnswer: editor.updateFAQAnswer,
    switchStructureLocale,
    applyFilters: list.applyFilters,
    resetFilters: list.resetFilters,
    showCreateDialog: editor.showCreateDialog,
    showEditDialog: editor.showEditDialog,
    submitForm: editor.submitForm,
    showPageDialog: structure.showPageDialog,
    submitPageForm: structure.submitPageForm,
    syncStorefrontRoutes: structure.syncStorefrontRoutes,
    isSelected: list.isSelected,
    toggleFAQ: list.toggleFAQ,
    requestDelete,
    requestBatchDelete,
    executeConfirmedAction
  }
}
