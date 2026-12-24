import { computed, reactive, type Ref } from 'vue'
import type { SEOMetadataTranslationRow, SEOHomeApi, SEOSettings } from './types'

interface HomeSEOMetadataLocaleDraft {
  saved: SEOSettings | null
  changes: Partial<SEOSettings>
  loading: boolean
  saving: boolean
  loadFailed: boolean
}

export function useHomeSEOMetadataLocaleDrafts(api: SEOHomeApi, selectedLocale: Ref<string>) {
  const draftsByLocale = reactive<Record<string, HomeSEOMetadataLocaleDraft>>({})
  const currentDraft = computed(() => draftsByLocale[selectedLocale.value])
  const currentSettings = computed(() => ({
    meta_title: currentDraft.value?.changes.meta_title ?? currentDraft.value?.saved?.meta_title ?? '',
    meta_description: currentDraft.value?.changes.meta_description ?? currentDraft.value?.saved?.meta_description ?? '',
  }))
  const unsavedLocaleCount = computed(() =>
    Object.values(draftsByLocale).filter(draft => Object.keys(draft.changes).length > 0).length,
  )
  const canSaveCurrentLocale = computed(() => {
    const draft = currentDraft.value
    return Boolean(draft?.saved && !draft.loading && !draft.saving && Object.keys(draft.changes).length)
  })

  function getOrCreateLocaleDraft(locale: string) {
    draftsByLocale[locale] ??= { saved: null, changes: {}, loading: false, saving: false, loadFailed: false }
    return draftsByLocale[locale]
  }

  async function refreshHomeSEOMetadataForLocale(locale: string) {
    const draft = getOrCreateLocaleDraft(locale)
    if (draft.loading || draft.saving) return
    draft.loading = true
    draft.loadFailed = false
    try {
      draft.saved = await api.get(locale)
      for (const field of ['meta_title', 'meta_description'] as const) {
        if (draft.changes[field] === draft.saved[field]) delete draft.changes[field]
      }
    } catch {
      draft.loadFailed = true
    } finally {
      draft.loading = false
    }
  }

  function setLocaleDraftField(draft: HomeSEOMetadataLocaleDraft, field: keyof SEOSettings, value: string) {
    if (value === draft.saved?.[field]) {
      delete draft.changes[field]
    } else {
      draft.changes[field] = value
    }
  }

  function editCurrentLocaleMetadataField(field: keyof SEOSettings, value: string) {
    const draft = currentDraft.value
    if (draft?.saved && !draft.saving) setLocaleDraftField(draft, field, value)
  }

  function applyConfirmedHomeSEOTranslations(rows: SEOMetadataTranslationRow[]) {
    for (const row of rows) {
      const draft = getOrCreateLocaleDraft(row.locale)
      for (const field of ['meta_title', 'meta_description'] as const) {
        if (row[field] !== undefined) setLocaleDraftField(draft, field, row[field].trim())
      }
    }
  }

  async function saveCurrentLocaleMetadataChanges() {
    if (!canSaveCurrentLocale.value) return false
    const locale = selectedLocale.value
    const draft = draftsByLocale[locale]
    draft.saving = true
    try {
      draft.saved = await api.update({ locale, ...draft.changes })
      draft.changes = {}
      draft.loadFailed = false
      return true
    } finally {
      draft.saving = false
    }
  }

  return {
    currentDraft,
    currentSettings,
    unsavedLocaleCount,
    canSaveCurrentLocale,
    refreshHomeSEOMetadataForLocale,
    editCurrentLocaleMetadataField,
    applyConfirmedHomeSEOTranslations,
    saveCurrentLocaleMetadataChanges,
  }
}
