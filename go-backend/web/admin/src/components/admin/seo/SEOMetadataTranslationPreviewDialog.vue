<template>
  <Dialog :open="true" @update:open="open => { if (!open) emit('close') }">
    <DialogContent size="xl" mobile-height="available" class="flex h-[min(90dvh,56rem)] flex-col gap-0 overflow-hidden p-0">
      <DialogHeader class="shrink-0 border-b px-5 py-4 pr-12">
        <DialogTitle>{{ title }}</DialogTitle>
        <DialogDescription>{{ draftLabel }} · 核对 {{ targetLanguages.length }} 种语言的译文。</DialogDescription>
      </DialogHeader>
      <section class="shrink-0 space-y-1 overflow-y-auto border-b bg-muted/30 px-5 py-3 max-h-[22dvh]">
        <h3 class="text-sm font-semibold">简体中文原文</h3>
        <p v-for="field in translatedFields" :key="field.key" class="whitespace-pre-wrap break-words">
          <span class="mr-2 text-muted-foreground">{{ field.label }}</span>{{ source[field.key] }}
        </p>
      </section>
      <div class="min-h-0 flex-1 overflow-y-auto px-5 py-4">
        <p v-if="loading" role="status" class="flex items-center gap-2">
          <LoaderCircle class="size-4 animate-spin" />正在翻译为 {{ targetLanguages.length }} 种语言…
        </p>
        <div v-else-if="errorMessage" class="space-y-3">
          <p role="alert" class="text-destructive">{{ errorMessage }}</p>
          <div class="flex flex-wrap gap-2">
            <Button variant="outline" @click="loadTranslationPreview">重新翻译</Button>
            <Button v-if="credentialError && auth.hasPermission('services:view')" variant="outline" as-child>
              <RouterLink to="/services/volcengine-translation" target="_blank" rel="noreferrer">查看火山引擎凭据</RouterLink>
            </Button>
          </div>
        </div>
        <div v-else class="divide-y">
          <section v-for="row in rows" :key="row.locale" class="space-y-2 py-4 first:pt-0" :lang="row.locale">
            <h3 class="text-sm font-bold">{{ languageLabels.get(row.locale) }}</h3>
            <div class="grid gap-3" :class="{ 'md:grid-cols-2': translatedFields.length === 2 }">
              <div v-for="field in translatedFields" :key="field.key" class="min-w-0 space-y-1">
                <label :for="`seo-preview-${row.locale}-${field.key}`" class="text-sm text-muted-foreground">{{ field.label }}</label>
                <Textarea
                  :id="`seo-preview-${row.locale}-${field.key}`"
                  v-model="row[field.key]"
                  dir="auto"
                  :aria-invalid="Boolean(translationFieldError(row[field.key], field.limit))"
                />
                <p v-if="translationFieldError(row[field.key], field.limit)" class="text-sm text-destructive">
                  {{ translationFieldError(row[field.key], field.limit) }}
                </p>
              </div>
            </div>
          </section>
        </div>
      </div>
      <DialogFooter class="mx-0 mb-0 shrink-0 flex-row flex-wrap justify-end">
        <Button variant="outline" @click="emit('close')">取消</Button>
        <Button :disabled="!canConfirm" @click="confirmTranslationPreview">确定回填</Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { isAxiosError } from 'axios'
import { LoaderCircle } from '@lucide/vue'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Textarea } from '@/components/ui/textarea'
import type { LanguageOption } from '@/lib/languages'
import { seoMetadataFields, previewChineseSEOMetadataTranslations } from '@/modules/seo/previewChineseSEOMetadataTranslations'
import type { SEOMetadataTranslationRow, SEOSettings } from '@/modules/seo/types'
import { useAuthStore } from '@/stores/auth'

const props = defineProps<{ title: string; draftLabel: string; source: SEOSettings; targetLanguages: LanguageOption[] }>()
const emit = defineEmits<{ close: []; confirm: [rows: SEOMetadataTranslationRow[]] }>()
const rows = ref<SEOMetadataTranslationRow[]>([])
const loading = ref(true)
const errorMessage = ref('')
const credentialError = ref(false)
const auth = useAuthStore()
const lifecycle = new AbortController()
const languageLabels = computed(() => new Map(props.targetLanguages.map(language => [language.value, language.label])))
const translatedFields = computed(() => seoMetadataFields.filter(field => props.source[field.key].trim()))
const canConfirm = computed(() => !loading.value && !errorMessage.value && rows.value.length > 0 &&
  rows.value.every(row => translatedFields.value.every(field => !translationFieldError(row[field.key], field.limit))))

function translationFieldError(value: string | undefined, limit: number): string {
  const length = Array.from(value?.trim() || '').length
  if (!length) return '请填写译文'
  return length > limit ? `当前 ${length} 字，上限 ${limit} 字，请缩短译文` : ''
}

async function loadTranslationPreview() {
  loading.value = true
  errorMessage.value = ''
  credentialError.value = false
  try {
    rows.value = await previewChineseSEOMetadataTranslations(props.source, [...languageLabels.value.keys()], lifecycle.signal)
  } catch (error) {
    if (!lifecycle.signal.aborted) {
      credentialError.value = isAxiosError(error) && error.response?.data?.error_kind === 'authentication'
      errorMessage.value = isAxiosError(error) && typeof error.response?.data?.error === 'string'
        ? error.response.data.error : '未能取得完整译文，请重试。'
    }
  } finally {
    loading.value = false
  }
}

function confirmTranslationPreview() {
  if (canConfirm.value) emit('confirm', rows.value)
}

onMounted(loadTranslationPreview)
onBeforeUnmount(() => lifecycle.abort())
</script>
