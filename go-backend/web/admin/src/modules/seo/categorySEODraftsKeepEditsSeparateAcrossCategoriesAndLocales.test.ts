import { shallowRef } from 'vue'
import { expect, it, vi } from 'vitest'
import type { SEOResourceItem } from './types'
import { useCategorySEODraftsByCategoryAndLocale } from './useCategorySEODraftsByCategoryAndLocale'

function createCategorySEOResource(id: number, locale: string): SEOResourceItem {
  return { id, locale, title: 'Wheelsets', routePath: '', href: '', localeLabel: locale, status: 'active',
    metaTitle: 'Saved title', metaDescription: 'Saved description', intro: '<p>Intro</p>' }
}

it('同名分类按 ID 和语言分别保存草稿，重新读取时采用最新的未编辑字段', () => {
  const french = createCategorySEOResource(1, 'fr')
  const selected = shallowRef<SEOResourceItem | undefined>(french)
  const editor = useCategorySEODraftsByCategoryAndLocale(selected, vi.fn())
  editor.editSelectedCategoryField('meta_description', '')
  selected.value = undefined
  for (const other of [createCategorySEOResource(1, 'de'), createCategorySEOResource(2, 'fr')]) {
    selected.value = other
    expect(editor.selectedFields.value.meta_description).toBe('Saved description')
    expect(editor.unsavedLocaleCount.value).toBe(other.id === french.id ? 1 : 0)
  }
  selected.value = { ...french, metaTitle: 'Latest title' }
  expect(editor.selectedFields.value).toMatchObject({ meta_title: 'Latest title', meta_description: '' })
  expect(editor.unsavedLocaleCount.value).toBe(1)
  editor.editSelectedCategoryField('meta_description', 'Saved description')
  expect(editor.unsavedLocaleCount.value).toBe(0)
})

it('失败重试只提交目标字段，延迟的回执保留另一项草稿', async () => {
  const french = createCategorySEOResource(1, 'fr')
  const german = createCategorySEOResource(2, 'de')
  const selected = shallowRef(french)
  let finishSave!: () => void
  const persist = vi.fn().mockRejectedValueOnce(new Error('offline')).mockImplementationOnce(() =>
    new Promise<void>(resolve => { finishSave = resolve }),
  )
  const editor = useCategorySEODraftsByCategoryAndLocale(selected, persist)
  editor.editSelectedCategoryField('meta_description', '')
  await expect(editor.saveSelectedCategoryChanges()).rejects.toThrow('offline')
  expect(editor.unsavedLocaleCount.value).toBe(1)
  const pending = editor.saveSelectedCategoryChanges()
  selected.value = german
  editor.editSelectedCategoryField('intro', '<p>Deutsch</p>')
  selected.value = french
  expect(editor.saving.value).toBe(true)
  expect(await editor.saveSelectedCategoryChanges()).toBe(false)
  selected.value = german
  finishSave()
  expect(await pending).toBe(true)
  expect(editor.selectedFields.value.intro).toBe('<p>Deutsch</p>')
  expect(editor.unsavedLocaleCount.value).toBe(1)
  expect(persist.mock.calls).toEqual(Array(2).fill([1, [{ locale: 'fr', meta_description: '' }]]))
})

it('确认仅合并有原文的字段，一次提交当前分类所有语言及手工导语', async () => {
  const selected = shallowRef(createCategorySEOResource(9, 'fr'))
  const persist = vi.fn().mockResolvedValue(undefined)
  const editor = useCategorySEODraftsByCategoryAndLocale(selected, persist)
  editor.editSelectedCategoryField('intro', '<p>French draft</p>')
  selected.value = createCategorySEOResource(9, 'zh_cn')
  editor.editSelectedCategoryField('meta_title', '辐条帽')
  const translations = [{ locale: 'fr', meta_title: 'Écrous de rayon' }, { locale: 'en', meta_title: 'Spoke nipples' }]
  expect(editor.applyConfirmedCategoryTranslations(8, translations)).toBe(false)
  expect(editor.applyConfirmedCategoryTranslations(9, translations)).toBe(true)
  expect(persist).not.toHaveBeenCalled()
  selected.value = createCategorySEOResource(9, 'fr')
  expect(editor.selectedFields.value).toEqual({ meta_title: 'Écrous de rayon', meta_description: 'Saved description', intro: '<p>French draft</p>' })
  await editor.saveSelectedCategoryChanges()
  expect(persist.mock.calls).toEqual([[9, [
    { locale: 'fr', intro: '<p>French draft</p>', meta_title: 'Écrous de rayon' },
    { locale: 'zh_cn', meta_title: '辐条帽' }, { locale: 'en', meta_title: 'Spoke nipples' },
  ]]])
  expect(editor.unsavedLocaleCount.value).toBe(0)
})
