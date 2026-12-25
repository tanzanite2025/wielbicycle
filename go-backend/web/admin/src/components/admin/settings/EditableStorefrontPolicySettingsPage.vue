<template>
  <div class="space-y-4">
    <AdminPageHeader :title="t(navigationLabelKey)" :description="t(policyLabelNamespace + '.pageDescription')" />

    <div class="relative min-h-96">
      <RefundCancellationPolicySettingsPanel
        :policy="policyForm"
        :locale="policyLocale"
        :fallback="showingPolicyFallback"
        :translated-draft="policyDraftsByLocale.get(policyLocale)?.translated === true"
        :published-target-locales="publishedPolicyTargetLocales"
        :loading-publication-status="loadingPolicyPublicationStatus"
        :loading="loadingPolicy"
        :saving="savingPolicy"
        :can-edit="canEditPolicy && policyReady"
        :policy-load-error-message="policyLoadError?.message"
        :policy-version-conflict="currentPolicyHasVersionConflict"
        :uploading="uploadingPolicyImage"
        :section-anchor-prefix="sectionAnchorPrefix"
        :upload-image="policyApi.uploadImage"
        :content-language-label-key="policyLabelNamespace + '.contentLanguage'"
        :fallback-label-key="policyLabelNamespace + '.englishFallback'"
        :save-label-key="policyLabelNamespace + '.savePolicy'"
        :translation-start-label-key="translationStartLabelKey"
        @locale-change="changePolicyEditorLocale"
        @refresh-publication-status="fetchPolicyPublicationStatus"
        @retry-load="retryPolicyLoad"
        @reload-conflicted-policy="reloadConflictedPolicyVersion"
        @save="publishEditedPolicy"
        @translate="openPolicyTranslationReview"
        @discard-draft="discardPolicyTranslationDraft"
        @uploading-change="uploadingPolicyImage = $event"
      />
    </div>

    <RefundCancellationPolicyTranslationReviewDialog
      v-if="translationSourcePolicy && canEditPolicy"
      :source-policy="translationSourcePolicy"
      :locales-with-drafts="policyDraftLocales"
      :published-target-locales="publishedPolicyTargetLocales"
      :preview-translation="policyApi.previewTranslation"
      :title-label-key="translationReviewTitleLabelKey"
      :verify-terms-label-key="policyLabelNamespace + '.verifyTranslationTerms'"
      @close="translationSourcePolicy = null"
      @use-draft="applyReviewedPolicyTranslationDraft"
    />
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { EditableStorefrontPolicyApi } from '@/api/refundCancellationPolicy'
import AdminPageHeader from '@/components/admin/AdminPageHeader.vue'
import RefundCancellationPolicySettingsPanel from '@/components/admin/settings/RefundCancellationPolicySettingsPanel.vue'
import RefundCancellationPolicyTranslationReviewDialog from '@/components/admin/settings/RefundCancellationPolicyTranslationReviewDialog.vue'
import { useEditableStorefrontPolicy } from '@/composables/useEditableStorefrontPolicy'
import { useAdminI18n } from '@/i18n'
import { useAuthStore } from '@/stores/auth'

const props = defineProps<{
  policyApi: EditableStorefrontPolicyApi
  navigationLabelKey: string
  policyLabelNamespace: string
  sectionAnchorPrefix?: string
  translationStartLabelKey?: string
  translationReviewTitleLabelKey?: string
}>()

const { t } = useAdminI18n()
const authStore = useAuthStore()
const canEditPolicy = computed(() => authStore.hasPermission('content:edit'))

const {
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
} = useEditableStorefrontPolicy(props.policyApi, () => canEditPolicy.value, {
  loadFailed: props.policyLabelNamespace + '.loadFailed',
  saveFailed: props.policyLabelNamespace + '.saveFailed',
  saved: props.policyLabelNamespace + '.saved',
}, props.sectionAnchorPrefix)

void fetchPolicyForLocale()
void fetchPolicyPublicationStatus()
</script>
