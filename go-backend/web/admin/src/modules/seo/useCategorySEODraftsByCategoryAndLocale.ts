import { computed, reactive, type Ref } from 'vue'
import type { CategorySEOChanges, CategorySEOLocaleChanges, SEOMetadataTranslationRow, SEOResourceItem } from './types'

export function useCategorySEODraftsByCategoryAndLocale(
  selectedCategory: Readonly<Ref<SEOResourceItem | undefined>>,
  persistChanges: (id: SEOResourceItem['id'], changes: CategorySEOLocaleChanges[]) => Promise<void>,
) {
  const drafts = reactive(new Map<string, Map<string, CategorySEOChanges>>())
  const pendingSaves = reactive(new Set<string>())
  const categoryId = computed(() => String(selectedCategory.value?.id ?? ''))
  const selectedDrafts = computed(() => drafts.get(categoryId.value))
  const selectedDraft = computed(() => selectedDrafts.value?.get(selectedCategory.value?.locale ?? ''))
  const savedFields = computed(() => ({
    meta_title: selectedCategory.value?.metaTitle ?? '',
    meta_description: selectedCategory.value?.metaDescription ?? '',
    intro: selectedCategory.value?.intro ?? '',
  }))
  const selectedFields = computed(() => ({ ...savedFields.value, ...selectedDraft.value }))
  const unsavedLocaleCount = computed(() => selectedDrafts.value?.size ?? 0)
  const saving = computed(() => pendingSaves.has(categoryId.value))

  function setLocaleDraft(id: string, locale: string, changes: CategorySEOChanges) {
    if (!drafts.has(id)) drafts.set(id, new Map())
    const categoryDrafts = drafts.get(id)!
    if (Object.keys(changes).length) categoryDrafts.set(locale, changes)
    else categoryDrafts.delete(locale)
    if (!categoryDrafts.size) drafts.delete(id)
  }

  function editSelectedCategoryField(field: keyof CategorySEOChanges, value: string) {
    const locale = selectedCategory.value?.locale
    if (!locale || saving.value) return
    const changes = { ...selectedDraft.value }
    if (value === savedFields.value[field]) delete changes[field]
    else changes[field] = value
    setLocaleDraft(categoryId.value, locale, changes)
  }

  function applyConfirmedCategoryTranslations(id: SEOResourceItem['id'], rows: SEOMetadataTranslationRow[]) {
    if (categoryId.value !== String(id) || selectedCategory.value?.locale !== 'zh_cn' || saving.value) return false
    for (const { locale, meta_title, meta_description } of rows) {
      const changes = { ...selectedDrafts.value?.get(locale) }
      if (meta_title !== undefined) changes.meta_title = meta_title
      if (meta_description !== undefined) changes.meta_description = meta_description
      setLocaleDraft(String(id), locale, changes)
    }
    return true
  }

  async function saveSelectedCategoryChanges() {
    const category = selectedCategory.value
    const id = categoryId.value
    const localeDrafts = selectedDrafts.value
    if (!category || !localeDrafts?.size || saving.value) return false
    const changes = Array.from(localeDrafts, ([locale, fields]) => ({ locale, ...fields }))
    pendingSaves.add(id)
    try {
      await persistChanges(category.id, changes)
      drafts.delete(id)
      return true
    } finally {
      pendingSaves.delete(id)
    }
  }

  return { selectedFields, unsavedLocaleCount, saving, editSelectedCategoryField, applyConfirmedCategoryTranslations, saveSelectedCategoryChanges }
}
