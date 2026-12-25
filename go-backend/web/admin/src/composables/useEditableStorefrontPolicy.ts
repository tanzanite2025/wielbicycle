import { computed, onScopeDispose, reactive, ref } from 'vue'
import { isAxiosError } from 'axios'
import { toast } from 'vue-sonner'
import { REFUND_CANCELLATION_POLICY_BODY_SECTION_ID } from '@/api/refundCancellationPolicy'
import type {
  EditableStorefrontPolicyApi,
  RefundCancellationPolicy,
  RefundCancellationPolicyEditor,
  RefundCancellationPolicySection,
  RefundCancellationPolicyTranslationPreview,
} from '@/api/refundCancellationPolicy'
import { useAdminI18n } from '@/i18n'

const refundCancellationPolicyLabels = {
  loadFailed: 'refundCancellationPolicy.errors.loadFailed',
  saveFailed: 'refundCancellationPolicy.errors.saveFailed',
  saved: 'refundCancellationPolicy.saved',
}

export function useEditableStorefrontPolicy(
  policyApi: EditableStorefrontPolicyApi,
  canEditPolicy: () => boolean,
  labels = refundCancellationPolicyLabels,
  sectionAnchorPrefix = 'refund-cancellation-',
) {
  const { t } = useAdminI18n()

  const policyLocale = ref('en')
  const showingPolicyFallback = ref(false)
  const loadedPolicyVersion = ref<string | null>(null)
  const translationSourcePolicy = ref<RefundCancellationPolicy | null>(null)
  const policyDraftsByLocale = ref(new Map<string, { policy: RefundCancellationPolicy; version: string; fallback: boolean; translated: boolean }>())
  const policyDraftLocales = computed(() => [...policyDraftsByLocale.value.keys()])
  const policyVersionConflicts = reactive(new Set<string>())
  const currentPolicyHasVersionConflict = computed(() => policyVersionConflicts.has(policyLocale.value))
  const publishedPolicyTargetLocales = ref<string[] | null>(null)
  const loadingPolicyPublicationStatus = ref(false)
  let policyPublicationStatusRequest: AbortController | undefined
  let loadedPolicySnapshot = ''
  const loadingPolicy = ref(false)
  const policyLoadError = ref<{ locale: string; message: string; discardDraftOnSuccess: boolean } | null>(null)
  const policyReady = computed(() => loadedPolicyVersion.value !== null)
  const savingPolicy = ref(false)
  const uploadingPolicyImage = ref(false)
  const policyOperationInProgress = computed(() => (
    loadingPolicy.value
    || savingPolicy.value
    || uploadingPolicyImage.value
  ))

  const createEmptyStorefrontPolicyForm = (): RefundCancellationPolicyEditor => ({
    body: '',
    contact_label: '',
    contact_url: '/company/contact',
    updated_at: '',
  })

  const policyForm = reactive<RefundCancellationPolicyEditor>(createEmptyStorefrontPolicyForm())

  const escapePolicyHTML = (value: string): string => value
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;')

  const legacyPolicyTextToHTML = (value: string): string => {
    const text = value.trim()
    if (!text || /<\/?[a-z][^>]*>/i.test(text)) return text
    return text.split(/\r?\n+/).map(line => line.trim()).filter(Boolean).map(line => `<p>${escapePolicyHTML(line)}</p>`).join('')
  }

  const hasRichTextContent = (value: string): boolean => {
    const text = value
      .replace(/<[^>]*>/g, '')
      .replace(/&nbsp;|&#160;/gi, ' ')
      .replace(/\u00a0/g, ' ')
      .trim()
    return Boolean(text || /<(?:img|hr)\b/i.test(value))
  }

  const renderLegacyStorefrontPolicySection = (section: RefundCancellationPolicySection, index: number): string => {
    const legacyTitle = section.title?.trim()
    const legacyListItems = (section.bullets || []).map(item => `<li>${escapePolicyHTML(item.trim())}</li>`)
    const legacyBody = legacyPolicyTextToHTML(String(section.body || ''))
    const legacyImage = section.image?.url
      ? `<figure><img src="${escapePolicyHTML(section.image.url)}" alt="${escapePolicyHTML(section.image.alt || '')}" loading="lazy">${section.image.caption ? `<figcaption>${escapePolicyHTML(section.image.caption)}</figcaption>` : ''}</figure>`
      : ''
    const heading = legacyTitle ? `<h2>${escapePolicyHTML(legacyTitle)}</h2>` : ''
    const bullets = legacyListItems.length ? `<ul>${legacyListItems.join('')}</ul>` : ''
    const sectionId = section.id.trim().toLowerCase().replace(/[^a-z0-9_-]+/g, '-').replace(/^-+|-+$/g, '') || `section-${index + 1}`
    return `<div id="${sectionAnchorPrefix}${sectionId}">${heading}${legacyBody}${bullets}${legacyImage}</div>`
  }

  const populateStorefrontPolicyForm = (policy: Partial<RefundCancellationPolicy> = {}) => {
    const sections = Array.isArray(policy.sections) ? policy.sections : []
    const firstSection = sections[0]
    const isConsolidatedBody = sections.length === 1 && firstSection?.id === REFUND_CANCELLATION_POLICY_BODY_SECTION_ID
      && !firstSection.title && !firstSection.bullets?.length && !firstSection.image
    const body = isConsolidatedBody
      ? legacyPolicyTextToHTML(firstSection.body)
      : legacyPolicyTextToHTML(policy.intro || '') + sections.map(renderLegacyStorefrontPolicySection).join('')
    Object.assign(policyForm, {
      body,
      contact_label: String(policy.contact_label || '').trim(),
      contact_url: String(policy.contact_url ?? '').trim(),
      updated_at: String(policy.updated_at || '').trim(),
    })
  }

  async function fetchPolicyPublicationStatus() {
    policyPublicationStatusRequest?.abort()
    const request = new AbortController()
    policyPublicationStatusRequest = request
    loadingPolicyPublicationStatus.value = true
    try {
      const publishedLocales = await policyApi.getPublishedTargetLocales(request.signal)
      if (!request.signal.aborted) publishedPolicyTargetLocales.value = publishedLocales
    } catch {
      if (!request.signal.aborted) publishedPolicyTargetLocales.value = null
    } finally {
      if (policyPublicationStatusRequest === request) {
        policyPublicationStatusRequest = undefined
        loadingPolicyPublicationStatus.value = false
      }
    }
  }

  const fetchPolicyForLocale = async (requestedLocale = policyLocale.value, discardDraftOnSuccess = false) => {
    if (policyOperationInProgress.value) return false
    policyLoadError.value = null
    const draft = policyDraftsByLocale.value.get(requestedLocale)
    if (draft && !discardDraftOnSuccess) {
      populateStorefrontPolicyForm(draft.policy)
      loadedPolicyVersion.value = draft.version
      showingPolicyFallback.value = draft.fallback
      policyLocale.value = requestedLocale
      return true
    }
    loadingPolicy.value = true
    try {
      const response = await policyApi.get(requestedLocale)
      if (response.requested_locale !== requestedLocale || typeof response.version !== 'string') {
        throw new Error('Unexpected storefront policy locale or version')
      }
      populateStorefrontPolicyForm(response.policy || {})
      loadedPolicySnapshot = JSON.stringify(buildPolicyFromEditorForm())
      loadedPolicyVersion.value = response.version
      showingPolicyFallback.value = Boolean(response.fallback)
      policyLocale.value = requestedLocale
      if (discardDraftOnSuccess) policyDraftsByLocale.value.delete(requestedLocale)
      policyVersionConflicts.delete(requestedLocale)
      return true
    } catch (error) {
      console.error('Failed to fetch storefront policy:', error)
      const message = isAxiosError(error) && error.response?.status === 403
        ? 'refundCancellationPolicy.errors.forbidden'
        : labels.loadFailed
      policyLoadError.value = { locale: requestedLocale, message: t(message), discardDraftOnSuccess }
      return false
    } finally {
      loadingPolicy.value = false
    }
  }

  const buildPolicyFromEditorForm = (): RefundCancellationPolicy => ({
    sections: hasRichTextContent(policyForm.body) ? [{
      id: REFUND_CANCELLATION_POLICY_BODY_SECTION_ID,
      title: '',
      body: policyForm.body.trim(),
      bullets: [],
    }] : [],
    contact_label: policyForm.contact_label.trim(),
    contact_url: policyForm.contact_url.trim(),
    updated_at: policyForm.updated_at,
  })

  function openPolicyTranslationReview() {
    if (!canEditPolicy() || policyOperationInProgress.value || policyLocale.value !== 'zh_cn' || showingPolicyFallback.value) return
    translationSourcePolicy.value = buildPolicyFromEditorForm()
  }

  function applyReviewedPolicyTranslationDraft(preview: RefundCancellationPolicyTranslationPreview) {
    if (!canEditPolicy() || typeof preview.target.version !== 'string') return
    const locale = preview.target.requested_locale
    if (policyDraftsByLocale.value.has(locale)) return
    const version = preview.target.version
    rememberUnsavedPolicyForCurrentLocale()
    populateStorefrontPolicyForm(preview.policy)
    policyLocale.value = locale
    loadedPolicyVersion.value = version
    showingPolicyFallback.value = false
    policyDraftsByLocale.value.set(locale, { policy: buildPolicyFromEditorForm(), version, fallback: false, translated: true })
    translationSourcePolicy.value = null
  }

  function rememberUnsavedPolicyForCurrentLocale() {
    const version = loadedPolicyVersion.value
    if (version === null) return
    const locale = policyLocale.value
    const policy = buildPolicyFromEditorForm()
    const draft = policyDraftsByLocale.value.get(locale)
    if (!draft && JSON.stringify(policy) === loadedPolicySnapshot) return
    policyDraftsByLocale.value.set(locale, { policy, version, fallback: showingPolicyFallback.value, translated: draft?.translated ?? false })
  }

  async function discardPolicyTranslationDraft() {
    if (policyOperationInProgress.value) return
    const locale = policyLocale.value
    if (!policyDraftsByLocale.value.get(locale)?.translated) return
    await fetchPolicyForLocale(locale, true)
  }

  async function reloadConflictedPolicyVersion() {
    if (!currentPolicyHasVersionConflict.value || policyOperationInProgress.value) return
    await fetchPolicyForLocale(policyLocale.value, true)
  }

  const translatePolicySaveError = (error: unknown): string => {
    const response = isAxiosError<{ error?: string }>(error) ? error.response : undefined
    if (response?.status === 403) return t('refundCancellationPolicy.errors.forbidden')
    if (response?.status === 409) return t('refundCancellationPolicy.translation.versionChanged')

    const message = response?.status === 400 ? response.data?.error : undefined
    switch (message) {
      case 'policy cannot contain more than 51 sections':
        return t('refundCancellationPolicy.errors.tooManySections')
      case 'contact URL must be a relative path, mailto URL, or absolute HTTP(S) URL':
        return t('refundCancellationPolicy.errors.invalidContactUrl')
      case 'contact URL must not contain credentials':
        return t('refundCancellationPolicy.errors.contactUrlCredentials')
    }

    const sectionError = typeof message === 'string' && message.match(/^section(?: id)? "(.*)" (.+)$/)
    if (sectionError) {
      const [, sectionId, reason] = sectionError
      switch (reason) {
        case 'is duplicated':
          return t('refundCancellationPolicy.errors.duplicateSectionId', { sectionId })
        case 'produces a duplicated page anchor':
          return t('refundCancellationPolicy.errors.duplicateSectionAnchor', { sectionId })
        case 'must contain text, bullets, or an image':
          return t('refundCancellationPolicy.errors.sectionContentRequired', { sectionId })
      }
    }
    return t(labels.saveFailed)
  }

  const publishEditedPolicy = async () => {
    const expectedVersion = loadedPolicyVersion.value
    if (!canEditPolicy() || policyOperationInProgress.value || currentPolicyHasVersionConflict.value || expectedVersion === null) return
    const locale = policyLocale.value
    savingPolicy.value = true
    try {
      const response = await policyApi.update(locale, buildPolicyFromEditorForm(), expectedVersion)
      if (response.requested_locale !== locale || typeof response.version !== 'string') {
        throw new Error('Unexpected storefront policy save result')
      }
      populateStorefrontPolicyForm(response.policy || {})
      loadedPolicySnapshot = JSON.stringify(buildPolicyFromEditorForm())
      loadedPolicyVersion.value = response.version
      policyDraftsByLocale.value.delete(locale)
      policyVersionConflicts.delete(locale)
      showingPolicyFallback.value = Boolean(response.fallback)
      toast.success(t(labels.saved))
      void fetchPolicyPublicationStatus()
    } catch (error) {
      console.error('Failed to save storefront policy:', error)
      toast.error(translatePolicySaveError(error))
      if (isAxiosError(error) && error.response?.status === 409) {
        rememberUnsavedPolicyForCurrentLocale()
        policyVersionConflicts.add(locale)
        void fetchPolicyPublicationStatus()
      }
    } finally {
      savingPolicy.value = false
    }
  }

  const changePolicyEditorLocale = async (locale: string) => {
    const nextLocale = locale.trim()
    if (!nextLocale || nextLocale === policyLocale.value || policyOperationInProgress.value) return
    rememberUnsavedPolicyForCurrentLocale()
    await fetchPolicyForLocale(nextLocale)
  }

  const retryPolicyLoad = async () => {
    const loadError = policyLoadError.value
    if (!loadError || policyOperationInProgress.value) return
    if (loadError.locale === policyLocale.value) {
      await fetchPolicyForLocale(loadError.locale, loadError.discardDraftOnSuccess)
      return
    }
    await changePolicyEditorLocale(loadError.locale)
  }

  onScopeDispose(() => policyPublicationStatusRequest?.abort())

  return {
    policyForm,
    policyLocale,
    showingPolicyFallback,
    translationSourcePolicy,
    policyDraftsByLocale,
    policyDraftLocales,
    publishedPolicyTargetLocales,
    loadingPolicyPublicationStatus,
    loadingPolicy,
    policyLoadError,
    currentPolicyHasVersionConflict,
    policyReady,
    savingPolicy,
    uploadingPolicyImage,
    fetchPolicyPublicationStatus,
    fetchPolicyForLocale,
    retryPolicyLoad,
    reloadConflictedPolicyVersion,
    openPolicyTranslationReview,
    applyReviewedPolicyTranslationDraft,
    discardPolicyTranslationDraft,
    publishEditedPolicy,
    changePolicyEditorLocale,
  }
}
