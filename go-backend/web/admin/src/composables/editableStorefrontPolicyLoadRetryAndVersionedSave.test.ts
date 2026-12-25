import { effectScope } from 'vue'
import { describe, expect, it, vi } from 'vitest'
import type { EditableStorefrontPolicyApi, RefundCancellationPolicyResponse } from '@/api/refundCancellationPolicy'
import { useEditableStorefrontPolicy } from '@/composables/useEditableStorefrontPolicy'

vi.mock('@/i18n', () => ({ useAdminI18n: () => ({ t: (key: string) => key }) }))
vi.mock('vue-sonner', () => ({ toast: { success: vi.fn(), error: vi.fn() } }))

function createStorefrontPolicyResponse(locale: string, version: string, body: string): RefundCancellationPolicyResponse {
  return {
    locale, requested_locale: locale, fallback: false, version,
    policy: {
      sections: [{ id: 'policy-body', title: '', body, bullets: [] }],
      contact_label: '', contact_url: '', updated_at: '',
    },
  }
}

describe('editable storefront policy load retry', () => {
  it('blocks saving before the initial load and preserves unsaved text when retrying a language switch', async () => {
    const publishedResponse = createStorefrontPolicyResponse('en', 'english-version', '<p>English policy</p>')
    const frenchResponse = createStorefrontPolicyResponse('fr', 'french-version', '<p>French policy</p>')
    const requestFailure = { response: { status: 503 }, isAxiosError: true }
    const policyApi = {
      get: vi.fn()
        .mockRejectedValueOnce(requestFailure)
        .mockResolvedValueOnce(publishedResponse)
        .mockRejectedValueOnce(requestFailure)
        .mockResolvedValueOnce(frenchResponse),
      getPublishedTargetLocales: vi.fn().mockResolvedValue([]),
      update: vi.fn().mockResolvedValue(publishedResponse),
      previewTranslation: vi.fn(),
      uploadImage: vi.fn(),
    } satisfies EditableStorefrontPolicyApi
    const scope = effectScope()
    const editor = scope.run(() => useEditableStorefrontPolicy(policyApi, () => true))!
    const logFailedRequests = vi.spyOn(console, 'error').mockImplementation(() => {})

    try {
      await editor.fetchPolicyForLocale()
      expect(editor.policyReady.value).toBe(false)
      expect(editor.policyLoadError.value?.locale).toBe('en')
      await editor.publishEditedPolicy()
      expect(policyApi.update).not.toHaveBeenCalled()

      await editor.retryPolicyLoad()
      expect(editor.policyReady.value).toBe(true)
      expect(editor.policyLoadError.value).toBe(null)
      await editor.changePolicyEditorLocale('fr')
      expect(editor.policyLoadError.value?.locale).toBe('fr')
      expect(editor.policyLocale.value).toBe('en')

      editor.policyForm.body = '<p>Unsaved English change</p>'
      await editor.retryPolicyLoad()
      expect(editor.policyLocale.value).toBe('fr')
      expect(editor.policyLoadError.value).toBe(null)
      await editor.changePolicyEditorLocale('en')
      expect(editor.policyForm.body).toBe('<p>Unsaved English change</p>')

      await editor.publishEditedPolicy()
      expect(policyApi.update).toHaveBeenCalledWith('en', expect.objectContaining({
        sections: [expect.objectContaining({ body: '<p>Unsaved English change</p>' })],
      }), 'english-version')
    } finally {
      logFailedRequests.mockRestore()
      scope.stop()
    }
  })

  it('retains a conflicted language draft until a reload succeeds and uses the new version when saving', async () => {
    const initialEnglish = createStorefrontPolicyResponse('en', 'english-v1', '<p>Initial English policy</p>')
    const latestEnglish = createStorefrontPolicyResponse('en', 'english-v2', '<p>Updated by another editor</p>')
    const savedEnglish = createStorefrontPolicyResponse('en', 'english-v3', '<p>Reviewed English policy</p>')
    const initialFrench = createStorefrontPolicyResponse('fr', 'french-v1', '<p>Initial French policy</p>')
    const policyApi = {
      get: vi.fn()
        .mockResolvedValueOnce(initialEnglish)
        .mockResolvedValueOnce(initialFrench)
        .mockRejectedValueOnce({ response: { status: 503 }, isAxiosError: true })
        .mockResolvedValueOnce(latestEnglish),
      getPublishedTargetLocales: vi.fn().mockResolvedValue(['fr']),
      update: vi.fn()
        .mockRejectedValueOnce({ response: { status: 409 }, isAxiosError: true })
        .mockResolvedValueOnce(savedEnglish),
      previewTranslation: vi.fn(),
      uploadImage: vi.fn(),
    } satisfies EditableStorefrontPolicyApi
    const scope = effectScope()
    const editor = scope.run(() => useEditableStorefrontPolicy(policyApi, () => true))!
    const logFailedRequests = vi.spyOn(console, 'error').mockImplementation(() => {})

    try {
      await editor.fetchPolicyForLocale()
      editor.policyForm.body = '<p>Local English change</p>'
      await editor.publishEditedPolicy()
      expect(editor.currentPolicyHasVersionConflict.value).toBe(true)
      expect(editor.publishedPolicyTargetLocales.value).toEqual(['fr'])
      await editor.publishEditedPolicy()
      expect(policyApi.update).toHaveBeenCalledTimes(1)

      await editor.changePolicyEditorLocale('fr')
      expect(editor.currentPolicyHasVersionConflict.value).toBe(false)
      editor.policyForm.body = '<p>Local French change</p>'
      await editor.changePolicyEditorLocale('en')
      expect(editor.currentPolicyHasVersionConflict.value).toBe(true)
      expect(editor.policyForm.body).toBe('<p>Local English change</p>')

      await editor.reloadConflictedPolicyVersion()
      expect(editor.policyLoadError.value?.locale).toBe('en')
      expect(editor.currentPolicyHasVersionConflict.value).toBe(true)
      expect(editor.policyForm.body).toBe('<p>Local English change</p>')

      await editor.retryPolicyLoad()
      expect(editor.currentPolicyHasVersionConflict.value).toBe(false)
      expect(editor.policyLoadError.value).toBeNull()
      expect(editor.policyForm.body).toBe('<p>Updated by another editor</p>')
      expect(editor.policyDraftLocales.value).toEqual(['fr'])

      policyApi.getPublishedTargetLocales.mockResolvedValue(['en', 'fr'])
      editor.policyForm.body = '<p>Reviewed English policy</p>'
      await editor.publishEditedPolicy()
      expect(policyApi.update).toHaveBeenLastCalledWith('en', savedEnglish.policy, 'english-v2')
      expect(editor.publishedPolicyTargetLocales.value).toEqual(['en', 'fr'])

      await editor.changePolicyEditorLocale('fr')
      expect(editor.policyForm.body).toBe('<p>Local French change</p>')
    } finally {
      logFailedRequests.mockRestore()
      scope.stop()
    }
  })

  it('keeps a reviewed translation draft separate from published content until it is saved or discarded', async () => {
    const chinese = createStorefrontPolicyResponse('zh_cn', 'chinese-v1', '<p>Chinese source</p>')
    const publishedFrench = createStorefrontPolicyResponse('fr', 'french-v1', '<p>Published French policy</p>')
    const reviewedFrench = createStorefrontPolicyResponse('fr', 'french-v1', '<p>Reviewed French translation</p>')
    const policyApi = {
      get: vi.fn().mockResolvedValueOnce(chinese).mockResolvedValueOnce(publishedFrench),
      getPublishedTargetLocales: vi.fn().mockResolvedValue(['fr']),
      update: vi.fn(),
      previewTranslation: vi.fn(),
      uploadImage: vi.fn(),
    } satisfies EditableStorefrontPolicyApi
    const scope = effectScope()
    const editor = scope.run(() => useEditableStorefrontPolicy(policyApi, () => true))!

    try {
      await editor.changePolicyEditorLocale('zh_cn')
      await editor.fetchPolicyPublicationStatus()
      editor.policyForm.body = '<p>Local source change</p>'
      editor.openPolicyTranslationReview()
      expect(editor.translationSourcePolicy.value?.sections[0]?.body).toBe('<p>Local source change</p>')
      editor.applyReviewedPolicyTranslationDraft({ policy: reviewedFrench.policy, target: publishedFrench })
      expect(editor.policyLocale.value).toBe('fr')
      expect(editor.policyForm.body).toBe('<p>Reviewed French translation</p>')
      expect(editor.policyDraftsByLocale.value.get('fr')?.translated).toBe(true)
      expect(editor.publishedPolicyTargetLocales.value).toEqual(['fr'])

      await editor.discardPolicyTranslationDraft()
      expect(policyApi.get).toHaveBeenLastCalledWith('fr')
      expect(editor.policyForm.body).toBe('<p>Published French policy</p>')
      expect(editor.policyDraftLocales.value).toEqual(['zh_cn'])
      expect(policyApi.update).not.toHaveBeenCalled()

      await editor.changePolicyEditorLocale('zh_cn')
      expect(editor.policyForm.body).toBe('<p>Local source change</p>')
    } finally {
      scope.stop()
    }
  })
})
