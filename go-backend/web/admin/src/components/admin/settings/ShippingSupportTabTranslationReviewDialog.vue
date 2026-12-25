<template>
  <Dialog :open="true" @update:open="open => { if (!open) emit('close') }">
    <DialogContent size="xl" mobile-height="available" class="flex max-h-[90dvh] flex-col overflow-hidden">
      <DialogHeader>
        <DialogTitle>{{ t('shippingSupportContent.translation.title', { tab: tabLabel }) }}</DialogTitle>
        <DialogDescription>{{ t('shippingSupportContent.translation.description') }}</DialogDescription>
      </DialogHeader>
      <div class="min-h-0 space-y-4 overflow-y-auto px-1 pb-2">
        <label class="block space-y-1 text-sm font-medium">
          <span>{{ t('refundCancellationPolicy.translation.targetLanguage') }}</span>
          <select v-model="targetLocale" :disabled="loading" class="block w-full rounded-md border bg-background px-3 py-2">
            <option v-for="language in languages" :key="language.value" :value="language.value" :disabled="localesWithTabDrafts.includes(language.value)">
              {{ language.label }}{{ localesWithTabDrafts.includes(language.value) ? ' · ' + t('refundCancellationPolicy.translation.hasDraft') : '' }}
            </option>
          </select>
        </label>
        <Button type="button" variant="outline" :disabled="loading || !targetLocale" @click="generateShippingSupportTabTranslation">
          <LoaderCircle v-if="loading" class="size-4 animate-spin" />
          {{ t(loading ? 'refundCancellationPolicy.translation.generating' : 'refundCancellationPolicy.translation.generate') }}
        </Button>
        <p v-if="errorMessage" role="alert" class="text-sm text-destructive">{{ errorMessage }}</p>
        <template v-if="preview">
          <p v-if="preview.has_target_content" class="text-sm text-muted-foreground">{{ t('shippingSupportContent.translation.existingVersion') }}</p>
          <div class="grid gap-4 md:grid-cols-2">
            <article class="min-w-0 space-y-2 rounded-md border p-4">
              <h3 class="text-xs font-semibold text-muted-foreground">{{ t('refundCancellationPolicy.translation.chineseSource') }}</h3>
              <p lang="zh-CN" class="whitespace-pre-wrap break-words text-sm">{{ readShippingSupportPreviewText(sourceHtml) }}</p>
            </article>
            <article class="min-w-0 space-y-2 rounded-md border p-4">
              <h3 class="text-xs font-semibold text-muted-foreground">{{ t('refundCancellationPolicy.translation.generatedText') }}</h3>
              <p :lang="targetLocale" dir="auto" class="whitespace-pre-wrap break-words text-sm">{{ readShippingSupportPreviewText(preview.html) }}</p>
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
import shippingSupportContentApi, { type ShippingSupportContentTab, type ShippingSupportTabTranslationPreview } from '@/api/shippingSupportContent'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { useAdminI18n } from '@/i18n'
import { buildLocalizedStorefrontLanguageOptions, STOREFRONT_SUPPORTED_LANGUAGES } from '@/lib/languages'

const props = defineProps<{ tab: ShippingSupportContentTab; tabLabel: string; sourceHtml: string; localesWithTabDrafts: string[] }>()
const emit = defineEmits<{ close: []; 'use-draft': [preview: ShippingSupportTabTranslationPreview] }>()
const { locale, t } = useAdminI18n()
const languages = computed(() => buildLocalizedStorefrontLanguageOptions(STOREFRONT_SUPPORTED_LANGUAGES, locale.value).filter(language => language.value !== 'zh_cn'))
const targetLocale = ref(languages.value.find(language => !props.localesWithTabDrafts.includes(language.value))?.value || '')
const loading = ref(false)
const preview = ref<ShippingSupportTabTranslationPreview | null>(null)
const errorMessage = ref('')
const previewRequest = new AbortController()

watch(targetLocale, () => {
  preview.value = null
  errorMessage.value = ''
})

function readShippingSupportPreviewText(html: string): string {
  if (!/<[a-z][^>]*>/i.test(html)) return html
  const template = document.createElement('template')
  template.innerHTML = html
  for (const element of template.content.querySelectorAll('script, style, template')) element.remove()
  for (const image of template.content.querySelectorAll('img')) image.replaceWith(image.alt ? '[' + image.alt + ']' : '')
  for (const element of template.content.querySelectorAll('br, p, div, li, h2, h3, h4, blockquote, figcaption, tr')) element.append('\n')
  return template.content.textContent?.trim() ?? ''
}

async function generateShippingSupportTabTranslation() {
  if (loading.value || !targetLocale.value || props.localesWithTabDrafts.includes(targetLocale.value)) return
  loading.value = true
  preview.value = null
  errorMessage.value = ''
  try {
    preview.value = await shippingSupportContentApi.previewTabTranslation(props.tab, props.sourceHtml, targetLocale.value, previewRequest.signal)
  } catch (error) {
    if (previewRequest.signal.aborted) return
    const response = isAxiosError(error) ? error.response : undefined
    const code = response?.data?.code
    errorMessage.value = t(code === 'translation_unavailable' || code === 'translation_credentials_invalid' || code === 'authentication'
      ? 'refundCancellationPolicy.translation.credentialsError'
      : response?.status === 400 ? 'shippingSupportContent.translation.invalidSource' : 'refundCancellationPolicy.translation.failed')
  } finally {
    loading.value = false
  }
}

onBeforeUnmount(() => previewRequest.abort())
</script>
