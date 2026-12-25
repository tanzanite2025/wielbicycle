<template>
  <section class="w-full max-w-none space-y-3">
    <div class="max-w-3xl">
      <h2 class="text-sm font-black uppercase text-foreground">{{ t('refundCancellationPolicy.editorTitle') }}</h2>
      <p class="mt-1 text-[14px] font-black uppercase tracking-widest text-muted-foreground/60">{{ t('refundCancellationPolicy.editorDescription') }}</p>
    </div>
    <div class="space-y-5">
      <div class="space-y-3 border-b border-dashed border-border pb-4">
        <AdminStorefrontLanguageDisplayCard
          :model-value="locale"
          :language-options="languageOptions"
          :disabled="operationInProgress"
          :loading="loading || saving"
          :aria-label="t(contentLanguageLabelKey ?? 'refundCancellationPolicy.contentLanguage')"
          @update:model-value="emit('locale-change', $event)"
        />
        <div class="flex flex-wrap items-center gap-x-3 gap-y-1 text-sm">
          <p v-if="publishedTargetLocales !== null" role="status" class="font-medium text-foreground">
            {{ t('refundCancellationPolicy.publicationProgress.summary', { published: publishedTargetCount, total: targetLanguages.length }) }}
          </p>
          <p v-else-if="loadingPublicationStatus" role="status" class="text-muted-foreground">
            {{ t('refundCancellationPolicy.publicationProgress.loading') }}
          </p>
          <Button v-else type="button" variant="ghost" size="sm" @click="emit('refresh-publication-status')">
            {{ t('refundCancellationPolicy.publicationProgress.retry') }}
          </Button>
          <DropdownMenu v-if="publishedTargetLocales !== null && pendingTargetLanguages.length">
            <DropdownMenuTrigger as-child>
              <Button type="button" variant="outline" size="sm" :disabled="operationInProgress || loadingPublicationStatus">
                {{ t('refundCancellationPolicy.publicationProgress.showPending', { count: pendingTargetLanguages.length }) }}
                <ChevronDown class="size-4" aria-hidden="true" />
              </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="start" class="max-h-72 min-w-40 overflow-y-auto">
              <DropdownMenuItem v-for="language in pendingTargetLanguages" :key="language.value" @select="emit('locale-change', language.value)">
                {{ language.label }}
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
        </div>
        <div class="text-[14px] text-muted-foreground">
          <span v-if="loading">{{ t('common.loading') }}</span>
          <span v-else-if="translatedDraft">{{ t('refundCancellationPolicy.translation.draftStatus') }}</span>
          <span v-else-if="fallback">{{ t(fallbackLabelKey ?? 'refundCancellationPolicy.englishFallback') }}</span>
          <span v-else-if="policy.body || policy.updated_at">{{ t('refundCancellationPolicy.localizedContent') }}</span>
        </div>
        <div v-if="policyLoadErrorMessage" role="alert" class="flex flex-wrap items-center gap-2 text-sm text-destructive">
          <span>{{ policyLoadErrorMessage }}</span>
          <Button type="button" variant="outline" size="sm" :disabled="operationInProgress" @click="emit('retry-load')">
            {{ t('common.retry') }}
          </Button>
        </div>
        <Button v-if="canEdit && locale === 'zh_cn' && !fallback" type="button" variant="outline" size="sm" :disabled="operationInProgress || !policy.body.trim()" @click="emit('translate')">
          <Languages class="size-4" />
          {{ t(translationStartLabelKey ?? 'refundCancellationPolicy.translation.start') }}
        </Button>
      </div>

      <AdminFormField :label="t('refundCancellationPolicy.body')">
        <RefundCancellationPolicyRichTextEditor
          :key="locale"
          v-model="policy.body"
          :disabled="!canEdit || saving || loading"
          :aria-label="t('refundCancellationPolicy.body')"
          :upload-image="uploadImage"
          :section-anchor-prefix="sectionAnchorPrefix ?? 'refund-cancellation-'"
          @uploading-change="emit('uploading-change', $event)"
        />
      </AdminFormField>

      <div v-if="policyVersionConflict && canEdit" role="alert" class="flex flex-wrap items-center gap-2 text-sm text-destructive">
        <p>{{ t('refundCancellationPolicy.translation.versionChanged') }}</p>
        <Button type="button" variant="outline" size="sm" :disabled="operationInProgress" @click="emit('reload-conflicted-policy')">
          {{ t('refundCancellationPolicy.translation.discardAndReload') }}
        </Button>
      </div>
      <div class="flex flex-wrap items-center justify-end gap-2 border-t border-dashed border-border pt-5">
        <p v-if="policy.updated_at" class="me-auto text-sm text-muted-foreground">
          {{ t('refundCancellationPolicy.updatedAt') }} {{ formattedUpdatedAt }}
        </p>
        <Button v-if="translatedDraft && !policyVersionConflict" type="button" variant="outline" :disabled="operationInProgress" @click="emit('discard-draft')">
          {{ t('refundCancellationPolicy.translation.discardDraft') }}
        </Button>
        <Button type="button" :disabled="!canEdit || operationInProgress || policyVersionConflict" @click="emit('save')">
          <LoaderCircle v-if="saving" class="size-4 animate-spin" />
          <Save v-else class="size-4" />
          {{ saving ? t('common.saving') : t(saveLabelKey ?? 'refundCancellationPolicy.savePolicy') }}
        </Button>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { ChevronDown, Languages, LoaderCircle, Save } from '@lucide/vue'
import AdminFormField from '@/components/admin/AdminFormField.vue'
import AdminStorefrontLanguageDisplayCard from '@/components/admin/AdminStorefrontLanguageDisplayCard.vue'
import RefundCancellationPolicyRichTextEditor from '@/components/admin/settings/RefundCancellationPolicyRichTextEditor.vue'
import { Button } from '@/components/ui/button'
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from '@/components/ui/dropdown-menu'
import { useAdminI18n } from '@/i18n'
import { STOREFRONT_SUPPORTED_LANGUAGES, buildLocalizedStorefrontLanguageOptions } from '@/lib/languages'
import type { EditableStorefrontPolicyApi, RefundCancellationPolicyEditor } from '@/api/refundCancellationPolicy'

const props = withDefaults(defineProps<{
  policy: RefundCancellationPolicyEditor
  locale: string
  fallback?: boolean
  loading?: boolean
  saving?: boolean
  canEdit?: boolean
  policyLoadErrorMessage?: string
  policyVersionConflict?: boolean
  uploading?: boolean
  translatedDraft?: boolean
  publishedTargetLocales: string[] | null
  loadingPublicationStatus: boolean
  contentLanguageLabelKey?: string
  fallbackLabelKey?: string
  saveLabelKey?: string
  uploadImage?: EditableStorefrontPolicyApi['uploadImage']
  sectionAnchorPrefix?: string
  translationStartLabelKey?: string
}>(), {
  fallback: false,
  loading: false,
  saving: false,
  canEdit: false,
  uploading: false,
})

const emit = defineEmits<{
  (event: 'locale-change', value: string): void
  (event: 'refresh-publication-status'): void
  (event: 'retry-load'): void
  (event: 'reload-conflicted-policy'): void
  (event: 'save'): void
  (event: 'translate'): void
  (event: 'discard-draft'): void
  (event: 'uploading-change', value: boolean): void
}>()

const { locale: adminLocale, t } = useAdminI18n()
const languageOptions = computed(() => buildLocalizedStorefrontLanguageOptions(STOREFRONT_SUPPORTED_LANGUAGES, adminLocale.value))
const targetLanguages = computed(() => languageOptions.value.filter(language => language.value !== 'zh_cn'))
const pendingTargetLanguages = computed(() => {
  const publishedLocales = new Set(props.publishedTargetLocales)
  return targetLanguages.value.filter(language => !publishedLocales.has(language.value))
})
const publishedTargetCount = computed(() => targetLanguages.value.length - pendingTargetLanguages.value.length)
const operationInProgress = computed(() => props.loading || props.saving || props.uploading)
const formattedUpdatedAt = computed(() => {
  const date = new Date(props.policy.updated_at)
  return Number.isNaN(date.getTime()) ? '-' : date.toLocaleString(adminLocale.value)
})

</script>
