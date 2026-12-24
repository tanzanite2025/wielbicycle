import { computed, reactive, ref, watch } from 'vue'
import type { ComputedRef, Ref } from 'vue'
import { toast } from 'vue-sonner'
import { translateAdmin as t } from '@/i18n'
import { faqAdminApi } from '@/api/faq'
import { buildFAQPageOptions } from '@/lib/faqAdminPresentation'
import type { FAQID, FAQItemLike, FAQStructureMap, FAQStructurePage } from '@/lib/faqAdminPresentation'

interface UseFaqEditorOptions {
  faqStructures: FAQStructureMap
  activeStructureLocale?: Ref<string> | ComputedRef<string>
  defaultLocale?: Ref<string> | ComputedRef<string>
  onChanged: () => Promise<unknown> | unknown
}

export type FAQDialogMode = 'create' | 'edit'

export interface FAQPlacement {
  page?: FAQStructurePage | null
}

export interface FAQForm {
  id: FAQID | null
  question: string
  answer: string
  answer_image_url: string
  answer_image_alt: string
  answer_image_width: number
  answer_image_height: number
  page_id: string
  locale: string
  status: string
  order: number
}

export interface FAQPayload {
  question: string
  answer: string
  answer_image_url: string
  answer_image_alt: string
  answer_image_width: number
  answer_image_height: number
  page_id: string
  locale: string
  status: string
  order: number
}

export type FAQFormErrors = Partial<Record<keyof FAQForm, string>>

export function useFaqEditor({ faqStructures, activeStructureLocale, defaultLocale, onChanged }: UseFaqEditorOptions) {
  const dialogVisible = ref(false)
  const dialogMode = ref<FAQDialogMode>('create')
  const submitting = ref(false)
  const lockedEditLocale = ref('')
  const boundPageId = ref('')
  const placementLocked = computed(() => Boolean(boundPageId.value))
  let latestDialogRequest = 0
  const formErrors = reactive<FAQFormErrors>({})
  const resolveDefaultLocale = (): string => activeStructureLocale?.value || defaultLocale?.value || ''
  const faqForm = reactive<FAQForm>({
    id: null,
    question: '',
    answer: '',
    answer_image_url: '',
    answer_image_alt: '',
    answer_image_width: 0,
    answer_image_height: 0,
    page_id: '',
    locale: resolveDefaultLocale(),
    status: 'published',
    order: 0
  })

  const faqPageOptions = computed(() => buildFAQPageOptions(faqStructures, faqForm.locale))

  const clearFormErrors = (): void => Object.keys(formErrors).forEach((key) => delete formErrors[key as keyof FAQForm])
  const clearFieldError = (field: keyof FAQForm): void => { delete formErrors[field] }
  const updateFAQAnswer = (value: string): void => {
    faqForm.answer = value
    clearFieldError('answer')
  }

  const buildFAQPayload = (): FAQPayload => ({
    question: faqForm.question.trim(),
    answer: faqForm.answer.trim(),
    answer_image_url: faqForm.answer_image_url.trim(),
    answer_image_alt: faqForm.answer_image_alt.trim(),
    answer_image_width: faqForm.answer_image_url ? 800 : 0,
    answer_image_height: faqForm.answer_image_url ? 800 : 0,
    page_id: boundPageId.value || faqForm.page_id.trim(),
    locale: dialogMode.value === 'edit' ? lockedEditLocale.value : faqForm.locale,
    status: faqForm.status,
    order: Math.max(0, Number(faqForm.order || 0))
  })

  const validateForm = (payload: FAQPayload): boolean => {
    clearFormErrors()
    if (!payload.question) formErrors.question = t('faqAdmin.questionRequired')
    if (!payload.answer) formErrors.answer = t('faqAdmin.answerRequired')
    if (payload.answer_image_url && !payload.answer_image_alt) formErrors.answer = t('faqAdmin.imageAltRequired')
    if (!payload.locale) formErrors.locale = t('faqAdmin.languageRequired')
    if (!payload.page_id) formErrors.page_id = t('faqAdmin.pageRequired')
    if (Object.keys(formErrors).length > 0) {
      toast.error(t('faqAdmin.checkRequiredFields'))
      return false
    }
    return true
  }

  const resetForm = (): void => {
    Object.assign(faqForm, {
      id: null,
      question: '',
      answer: '',
      answer_image_url: '',
      answer_image_alt: '',
      answer_image_width: 0,
      answer_image_height: 0,
      page_id: '',
      locale: resolveDefaultLocale(),
      status: 'published',
      order: 0
    })
    lockedEditLocale.value = ''
    boundPageId.value = ''
    clearFormErrors()
  }

  const ensureFAQPageSelection = (): void => {
    const pages = (faqStructures[faqForm.locale] || []).filter((page) => (
      page.route_status === 'current' || page.route_status === 'alias'
    ))
    if (pages.length === 0) return
    if (!pages.some((page) => page.page_id === faqForm.page_id)) {
      faqForm.page_id = pages[0].page_id
    }
    clearFieldError('page_id')
  }

  const ensureFAQSelection = (): void => {
    ensureFAQPageSelection()
  }

  const showCreateDialog = (placement: FAQPlacement | null = null): void => {
    latestDialogRequest++
    dialogMode.value = 'create'
    resetForm()
    if (placement?.page) {
      if (placement.page.route_status !== 'current' && placement.page.route_status !== 'alias') return
      faqForm.locale = placement.page.locale || resolveDefaultLocale()
      faqForm.page_id = placement.page.page_id || ''
      faqForm.order = ((placement.page.faqs || []).length + 1) * 10
      boundPageId.value = faqForm.page_id
    } else {
      ensureFAQSelection()
    }
    dialogVisible.value = true
  }

  const showEditDialog = async (faq: FAQItemLike): Promise<void> => {
    if (faq.id == null) return
    const request = ++latestDialogRequest
    try {
      const detail = await faqAdminApi.getFAQ(faq.id)
      if (request !== latestDialogRequest) return
      dialogMode.value = 'edit'
      const locale = detail.locale || resolveDefaultLocale()
      lockedEditLocale.value = locale
      boundPageId.value = detail.page_id || ''
      Object.assign(faqForm, {
        id: faq.id,
        question: detail.question || '',
        answer: detail.answer || '',
        answer_image_url: detail.answer_image_url || '',
        answer_image_alt: detail.answer_image_alt || '',
        answer_image_width: Number(detail.answer_image_width || 0),
        answer_image_height: Number(detail.answer_image_height || 0),
        page_id: boundPageId.value,
        locale,
        status: detail.status || 'published',
        order: Number(detail.order ?? detail.sort_order ?? 0)
      })
      clearFormErrors()
      dialogVisible.value = true
    } catch (error) {
      if (request !== latestDialogRequest) return
      console.error('Failed to fetch FAQ detail:', error)
      toast.error(t('faqAdmin.detailLoadFailed'))
    }
  }

  const submitForm = async (): Promise<void> => {
    const payload = buildFAQPayload()
    if (!validateForm(payload)) return

    submitting.value = true
    try {
      if (dialogMode.value === 'create') {
        await faqAdminApi.createFAQ(payload)
        toast.success(t('faqAdmin.created'))
      } else {
        const changes: Partial<FAQPayload> = { ...payload }
        if (placementLocked.value) delete changes.page_id
        await faqAdminApi.updateFAQ(faqForm.id as FAQID, changes)
        toast.success(t('faqAdmin.updated'))
      }
      dialogVisible.value = false
      await onChanged()
    } catch (error) {
      console.error('Failed to save FAQ:', error)
      toast.error(t('faqAdmin.saveFailed'))
    } finally {
      submitting.value = false
    }
  }

  watch(() => faqForm.locale, () => {
    if (dialogMode.value !== 'create' || placementLocked.value) return
    ensureFAQPageSelection()
  })

  watch(resolveDefaultLocale, (locale) => {
    if (!faqForm.locale && locale) {
      faqForm.locale = locale
      if (dialogMode.value === 'create' && !placementLocked.value) ensureFAQSelection()
    }
  })

  return {
    dialogVisible,
    dialogMode,
    submitting,
    placementLocked,
    formErrors,
    faqForm,
    faqPageOptions,
    clearFieldError,
    updateFAQAnswer,
    showCreateDialog,
    showEditDialog,
    submitForm
  }
}
