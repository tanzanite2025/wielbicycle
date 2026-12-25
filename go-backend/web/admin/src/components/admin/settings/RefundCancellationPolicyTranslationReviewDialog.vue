<template>
  <Dialog :open="true" @update:open="open => { if (!open) emit('close') }">
    <DialogContent size="xl" mobile-height="available" class="flex max-h-[90dvh] flex-col overflow-hidden">
      <DialogHeader>
        <DialogTitle>{{ t(titleLabelKey ?? 'refundCancellationPolicy.translation.title') }}</DialogTitle>
        <DialogDescription>{{ t('refundCancellationPolicy.translation.description') }}</DialogDescription>
      </DialogHeader>
      <div class="min-h-0 space-y-4 overflow-y-auto px-1 pb-2">
        <label class="block space-y-1 text-sm font-medium">
          <span>{{ t('refundCancellationPolicy.translation.targetLanguage') }}</span>
          <select v-model="targetLocale" :disabled="loading" class="block w-full rounded-md border bg-background px-3 py-2">
            <option v-for="language in languages" :key="language.value" :value="language.value" :disabled="localesWithDrafts.includes(language.value)">
              {{ language.label }}{{ refundPolicyTranslationTargetStatus(language.value) }}
            </option>
          </select>
        </label>
        <Button type="button" variant="outline" :disabled="loading || !targetLocale" @click="generateRefundPolicyTranslation">
          <LoaderCircle v-if="loading" class="size-4 animate-spin" />
          {{ t(loading ? 'refundCancellationPolicy.translation.generating' : 'refundCancellationPolicy.translation.generate') }}
        </Button>
        <p v-if="errorMessage" role="alert" class="text-sm text-destructive">{{ errorMessage }}</p>
        <template v-if="preview">
          <p class="text-sm font-medium">{{ t(verifyTermsLabelKey ?? 'refundCancellationPolicy.translation.verifyTerms') }}</p>
          <p v-if="preview.target.version !== ''" class="text-sm text-muted-foreground">
            {{ t('refundCancellationPolicy.translation.existingVersion') }}
          </p>
          <div class="grid gap-4 md:grid-cols-2">
            <article v-for="column in reviewColumns" :key="column.label" class="min-w-0 space-y-3 rounded-md border p-4" :lang="column.language" dir="auto">
              <h3 class="text-xs font-semibold text-muted-foreground">{{ t(column.label) }}</h3>
              <section v-for="section in column.policy.sections" :key="section.id" class="space-y-1 border-t pt-3 text-sm">
                <h4 v-if="section.title" class="break-words font-semibold">{{ section.title }}</h4>
                <p v-if="section.body" class="whitespace-pre-wrap break-words">{{ readPolicyPreviewText(section.body) }}</p>
                <ul v-if="section.bullets?.length" class="list-disc space-y-1 ps-5">
                  <li v-for="(bullet, index) in section.bullets" :key="index">{{ bullet }}</li>
                </ul>
                <p v-if="section.image?.caption">{{ section.image.caption }}</p>
              </section>
              <p v-if="column.policy.contact_label" class="break-words text-sm">{{ column.policy.contact_label }}</p>
            </article>
          </div>
        </template>
      </div>
      <DialogFooter>
        <Button type="button" variant="outline" @click="emit('close')">{{ t('common.cancel') }}</Button>
        <Button type="button" :disabled="!preview || loading" @click="preview && emit('use-draft', preview)">
          {{ t('refundCancellationPolicy.translation.useDraft') }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { isAxiosError } from 'axios'
import { LoaderCircle } from '@lucide/vue'
import refundCancellationPolicyApi, { type EditableStorefrontPolicyApi, type RefundCancellationPolicy, type RefundCancellationPolicyTranslationPreview } from '@/api/refundCancellationPolicy'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { useAdminI18n } from '@/i18n'
import { buildLocalizedStorefrontLanguageOptions, STOREFRONT_SUPPORTED_LANGUAGES } from '@/lib/languages'

const props = defineProps<{
  sourcePolicy: RefundCancellationPolicy
  localesWithDrafts: string[]
  publishedTargetLocales: string[] | null
  previewTranslation?: EditableStorefrontPolicyApi['previewTranslation']
  verifyTermsLabelKey?: string
  titleLabelKey?: string
}>()
const emit = defineEmits<{ close: []; 'use-draft': [preview: RefundCancellationPolicyTranslationPreview] }>()
const { locale, t } = useAdminI18n()
const languages = computed(() => buildLocalizedStorefrontLanguageOptions(STOREFRONT_SUPPORTED_LANGUAGES, locale.value).filter(language => language.value !== 'zh_cn'))
const availableTargetLanguages = languages.value.filter(language => !props.localesWithDrafts.includes(language.value))
const firstPendingLanguage = props.publishedTargetLocales === null
  ? undefined
  : availableTargetLanguages.find(language => !props.publishedTargetLocales?.includes(language.value))
const targetLocale = ref(firstPendingLanguage?.value || availableTargetLanguages[0]?.value || '')
const loading = ref(false)
const preview = ref<RefundCancellationPolicyTranslationPreview | null>(null)
const errorMessage = ref('')
const previewRequest = new AbortController()
const reviewColumns = computed(() => preview.value ? [
  { label: 'refundCancellationPolicy.translation.chineseSource', language: 'zh-CN', policy: props.sourcePolicy },
  { label: 'refundCancellationPolicy.translation.generatedText', language: targetLocale.value, policy: preview.value.policy },
] : [])

watch(targetLocale, () => {
  preview.value = null
  errorMessage.value = ''
})

function refundPolicyTranslationTargetStatus(language: string): string {
  if (props.localesWithDrafts.includes(language)) return ` · ${t('refundCancellationPolicy.translation.hasDraft')}`
  if (props.publishedTargetLocales === null) return ''
  const status = props.publishedTargetLocales.includes(language) ? 'published' : 'pending'
  return ` · ${t(`refundCancellationPolicy.publicationProgress.${status}`)}`
}

function readPolicyPreviewText(richText: string): string {
  if (!/<[a-z][^>]*>/i.test(richText)) return richText
  const template = document.createElement('template')
  template.innerHTML = richText
  for (const image of template.content.querySelectorAll('img')) image.replaceWith(image.alt ? '[' + image.alt + ']' : '')
  for (const element of template.content.querySelectorAll('br, p, div, li, h2, h3, h4, blockquote, figcaption, tr')) element.append('\n')
  return template.content.textContent?.trim() ?? ''
}

async function generateRefundPolicyTranslation() {
  if (loading.value || !targetLocale.value || props.localesWithDrafts.includes(targetLocale.value)) return
  loading.value = true
  preview.value = null
  errorMessage.value = ''
  try {
    const previewTranslation = props.previewTranslation ?? refundCancellationPolicyApi.previewTranslation
    preview.value = await previewTranslation(props.sourcePolicy, targetLocale.value, previewRequest.signal)
  } catch (error) {
    if (previewRequest.signal.aborted) return
    const response = isAxiosError(error) ? error.response : undefined
    const code = response?.data?.code
    if (code === 'translation_unavailable' || code === 'translation_credentials_invalid' || code === 'authentication') {
      errorMessage.value = t('refundCancellationPolicy.translation.credentialsError')
    } else {
      errorMessage.value = t(response?.status === 400 ? 'refundCancellationPolicy.translation.invalidSource' : 'refundCancellationPolicy.translation.failed')
    }
  } finally {
    loading.value = false
  }
}

onBeforeUnmount(() => previewRequest.abort())
</script>
