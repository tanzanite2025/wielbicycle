import { ref } from 'vue'
import { describe, expect, it, vi } from 'vitest'
import type { SEOHomeApi, SEOSettings } from './types'
import { useHomeSEOMetadataLocaleDrafts } from './useHomeSEOMetadataLocaleDrafts'

const savedChinese = { meta_title: '旧标题', meta_description: '旧描述' }
const savedEnglish = { meta_title: 'Original title', meta_description: 'Original description' }

function createHomeSEOMetadataDraftTestEditor() {
  const selectedLocale = ref('zh_cn')
  const get = vi.fn<SEOHomeApi['get']>().mockImplementation(async locale =>
    locale === 'zh_cn' ? savedChinese : savedEnglish,
  )
  const update = vi.fn<SEOHomeApi['update']>()
  return { ...useHomeSEOMetadataLocaleDrafts({ get, update }, selectedLocale), selectedLocale, get, update }
}

describe('首页 SEO 按语言保留未保存的字段', () => {
  it('确认译文按语言及返回字段回填，首次读取其他语言时保留译文与原有标题', async () => {
    const editor = createHomeSEOMetadataDraftTestEditor()
    await editor.refreshHomeSEOMetadataForLocale('zh_cn')
    editor.editCurrentLocaleMetadataField('meta_title', '中文未保存标题')
    editor.selectedLocale.value = 'en'
    await editor.refreshHomeSEOMetadataForLocale('en')
    editor.editCurrentLocaleMetadataField('meta_title', 'Manually edited title')
    editor.selectedLocale.value = 'zh_cn'
    editor.applyConfirmedHomeSEOTranslations([
      { locale: 'fr', meta_description: 'Description française' },
      { locale: 'en', meta_description: 'Reviewed English description' },
    ])
    expect(editor.unsavedLocaleCount.value).toBe(3)
    expect(editor.currentSettings.value.meta_title).toBe('中文未保存标题')
    editor.selectedLocale.value = 'en'
    expect(editor.currentSettings.value).toEqual({ meta_title: 'Manually edited title', meta_description: 'Reviewed English description' })
    editor.selectedLocale.value = 'fr'
    editor.get.mockResolvedValueOnce({ meta_title: 'Titre existant', meta_description: 'Ancienne description' })
    await editor.refreshHomeSEOMetadataForLocale('fr')
    expect(editor.currentSettings.value).toEqual({ meta_title: 'Titre existant', meta_description: 'Description française' })
    expect(editor.update).not.toHaveBeenCalled()
  })

  it('刷新响应晚于修改和语言切换时，仅更新所属语言的已存字段', async () => {
    const editor = createHomeSEOMetadataDraftTestEditor()
    await editor.refreshHomeSEOMetadataForLocale('zh_cn')
    let finishChineseRead!: (settings: SEOSettings) => void
    editor.get.mockImplementationOnce(() => new Promise(resolve => { finishChineseRead = resolve }))
    const chineseRefresh = editor.refreshHomeSEOMetadataForLocale('zh_cn')
    editor.editCurrentLocaleMetadataField('meta_title', '中文草稿')
    editor.selectedLocale.value = 'en'
    await editor.refreshHomeSEOMetadataForLocale('en')
    editor.editCurrentLocaleMetadataField('meta_description', 'English draft')
    finishChineseRead({ meta_title: '服务端标题', meta_description: '最新描述' })
    await chineseRefresh
    expect(editor.currentSettings.value).toEqual({ ...savedEnglish, meta_description: 'English draft' })
    editor.selectedLocale.value = 'zh_cn'
    expect(editor.currentSettings.value).toEqual({ meta_title: '中文草稿', meta_description: '最新描述' })
    expect(editor.unsavedLocaleCount.value).toBe(2)
    editor.editCurrentLocaleMetadataField('meta_title', '服务端标题')
    expect(editor.unsavedLocaleCount.value).toBe(1)
    expect(editor.update).not.toHaveBeenCalled()
  })

  it('首次读取失败可重试，已有草稿在刷新失败后仍可取回', async () => {
    const editor = createHomeSEOMetadataDraftTestEditor()
    editor.get.mockRejectedValueOnce(new Error('offline'))
    await editor.refreshHomeSEOMetadataForLocale('zh_cn')
    expect(editor.currentDraft.value.loadFailed).toBe(true)
    editor.editCurrentLocaleMetadataField('meta_title', '未加载')
    expect(editor.canSaveCurrentLocale.value).toBe(false)
    await editor.refreshHomeSEOMetadataForLocale('zh_cn')
    editor.editCurrentLocaleMetadataField('meta_title', '草稿')
    editor.get.mockRejectedValueOnce(new Error('offline'))
    await editor.refreshHomeSEOMetadataForLocale('zh_cn')
    expect(editor.currentSettings.value).toEqual({ ...savedChinese, meta_title: '草稿' })
    expect(editor.unsavedLocaleCount.value).toBe(1)
  })

  it('保存失败保留修改，重试只发送当前语言改动的字段，包括有意清空的描述', async () => {
    const editor = createHomeSEOMetadataDraftTestEditor()
    await editor.refreshHomeSEOMetadataForLocale('zh_cn')
    editor.editCurrentLocaleMetadataField('meta_title', '中文草稿')
    editor.selectedLocale.value = 'en'
    await editor.refreshHomeSEOMetadataForLocale('en')
    editor.editCurrentLocaleMetadataField('meta_description', '')
    editor.update.mockRejectedValueOnce(new Error('offline'))
    await expect(editor.saveCurrentLocaleMetadataChanges()).rejects.toThrow('offline')
    expect(editor.currentSettings.value.meta_description).toBe('')
    expect(editor.unsavedLocaleCount.value).toBe(2)
    editor.update.mockResolvedValueOnce({ ...savedEnglish, meta_description: '' })
    expect(await editor.saveCurrentLocaleMetadataChanges()).toBe(true)
    expect(editor.update.mock.calls).toEqual([
      [{ locale: 'en', meta_description: '' }],
      [{ locale: 'en', meta_description: '' }],
    ])
    expect(editor.unsavedLocaleCount.value).toBe(1)
    expect(editor.canSaveCurrentLocale.value).toBe(false)
    editor.selectedLocale.value = 'zh_cn'
    expect(editor.currentSettings.value.meta_title).toBe('中文草稿')
  })
})
