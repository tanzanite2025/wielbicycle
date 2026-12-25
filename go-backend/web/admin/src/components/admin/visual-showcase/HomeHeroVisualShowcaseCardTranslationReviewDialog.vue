<template>
  <Dialog :open="true" @update:open="open => { if (!open) emit('close') }">
    <DialogContent size="xl" mobile-height="available" class="flex h-[min(90dvh,56rem)] flex-col gap-0 overflow-hidden p-0">
      <DialogHeader class="shrink-0 border-b px-5 py-4 pr-12">
        <DialogTitle>{{ t('visualShowcase.translation.previewTitle') }}</DialogTitle>
        <DialogDescription>{{ t('visualShowcase.translation.previewDescription') }}</DialogDescription>
      </DialogHeader>

      <div class="min-h-0 flex-1 overflow-y-auto p-5">
        <p v-if="loading" role="status" class="flex items-center gap-2">
          <LoaderCircle class="size-4 animate-spin" />{{ t('visualShowcase.translation.translating') }}
        </p>
        <div v-else-if="errorMessage" class="space-y-3">
          <p role="alert" class="text-destructive">{{ errorMessage }}</p>
          <Button variant="outline" @click="loadHomeHeroCardTranslationPreview">{{ t('visualShowcase.translation.retry') }}</Button>
        </div>
        <div v-else class="space-y-4">
          <label class="block space-y-1.5">
            <span class="text-sm font-semibold">{{ t('visualShowcase.translation.reviewLanguage') }}</span>
            <select v-model="reviewLocale" class="block max-w-full rounded-md border border-input bg-background px-3 py-2 text-sm">
              <option v-for="language in reviewLanguages" :key="language.value" :value="language.value">{{ language.label }}</option>
            </select>
          </label>
          <div v-for="row in visibleRows" :key="row.desktop_order" class="space-y-3 rounded-lg border p-4">
            <label class="flex items-center gap-2 text-sm font-semibold">
              <input type="checkbox" :checked="selectedRows.has(translationRowKey(row))" @change="toggleTranslationRow(row)" />
              {{ t('visualShowcase.translation.cardPosition', { position: row.desktop_order }) }}
              <span class="font-normal text-muted-foreground">
                {{ t(row.create ? 'visualShowcase.translation.createCard' : 'visualShowcase.translation.updateCard') }}
              </span>
            </label>
            <p v-if="row.create" class="text-sm text-muted-foreground">{{ t('visualShowcase.translation.saveSourceImageFirst') }}</p>
            <template v-for="field in translationFields" :key="field.key">
              <label v-if="row.text[field.key] !== undefined" class="block space-y-1.5">
                <span class="text-sm font-semibold">{{ t(field.label) }}</span>
                <span class="block whitespace-pre-wrap break-words text-sm text-muted-foreground" lang="zh-CN">{{ sourceCardsBySlot.get(row.desktop_order)?.[field.key] }}</span>
                <span v-if="row.current_text?.[field.key]" class="block whitespace-pre-wrap break-words text-sm text-muted-foreground">
                  {{ t('visualShowcase.translation.currentText') }} <span :lang="row.locale" dir="auto">{{ row.current_text[field.key] }}</span>
                </span>
                <Textarea v-model="row.text[field.key]" :lang="row.locale" dir="auto" :aria-invalid="Boolean(translationFieldError(row, field.key))" />
                <span v-if="translationFieldError(row, field.key)" class="text-sm text-destructive">{{ translationFieldError(row, field.key) }}</span>
              </label>
            </template>
          </div>
        </div>
      </div>

      <DialogFooter class="mx-0 mb-0 shrink-0 flex-row flex-wrap justify-end">
        <Button variant="outline" @click="emit('close')">{{ t('common.cancel') }}</Button>
        <Button :disabled="!canConfirm" @click="emit('confirm', chosenRows)">
          {{ t('visualShowcase.translation.confirm', { count: chosenRows.length }) }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { isAxiosError } from 'axios'
import { LoaderCircle } from '@lucide/vue'
import visualShowcaseApi from '@/api/visualShowcase'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Textarea } from '@/components/ui/textarea'
import { translateAdmin as t } from '@/i18n'
import type { LanguageOption } from '@/lib/languages'
import type { HomeHeroCardTranslationDraft, HomeHeroTranslationSourceCard } from '@/modules/visual-showcase/homeHeroVisualShowcaseCardTranslationTypes'

const props = defineProps<{
  sourceCards: HomeHeroTranslationSourceCard[]
  targetLanguages: LanguageOption[]
  drafts?: HomeHeroCardTranslationDraft[]
  initialReviewLocale: string
}>()
const emit = defineEmits<{ close: []; confirm: [drafts: HomeHeroCardTranslationDraft[]] }>()
const translationFields = [
  { key: 'title', label: 'visualShowcase.card.title' },
  { key: 'caption', label: 'visualShowcase.card.caption' },
  { key: 'alt_text', label: 'visualShowcase.card.altText' },
] as const

const rows = ref(props.drafts?.map(row => ({ ...row, text: { ...row.text } })) ?? [])
const selectedRows = ref(new Set(rows.value.map(translationRowKey)))
const reviewLocale = ref(rows.value.some(row => row.locale === props.initialReviewLocale)
  ? props.initialReviewLocale
  : rows.value[0]?.locale ?? props.targetLanguages[0]?.value ?? '')
const loading = ref(!props.drafts)
const errorMessage = ref('')
const previewRequest = new AbortController()
const sourceCardsBySlot = computed(() => new Map(props.sourceCards.map(card => [card.desktop_order, card])))
const reviewLanguages = computed(() => props.targetLanguages.filter(language => rows.value.some(row => row.locale === language.value)))
const visibleRows = computed(() => rows.value.filter(row => row.locale === reviewLocale.value))
const chosenRows = computed(() => rows.value.filter(row => selectedRows.value.has(translationRowKey(row))))
const canConfirm = computed(() => !loading.value && !errorMessage.value && chosenRows.value.length > 0 &&
  chosenRows.value.every(row => translationFields.every(field => !translationFieldError(row, field.key))))

function translationFieldError(row: HomeHeroCardTranslationDraft, field: keyof HomeHeroCardTranslationDraft['text']): string {
  const value = row.text[field]?.trim() ?? ''
  if (field === 'title' && !value) return t('visualShowcase.validation.titleRequired', { position: row.desktop_order })
  const limit = field === 'title' ? 255 : field === 'alt_text' ? 500 : 0
  return limit && Array.from(value).length > limit ? t('visualShowcase.translation.textTooLong', { limit }) : ''
}

function translationRowKey(row: HomeHeroCardTranslationDraft): string {
  return row.locale + '/' + row.desktop_order
}

function toggleTranslationRow(row: HomeHeroCardTranslationDraft) {
  const key = translationRowKey(row)
  if (!selectedRows.value.delete(key)) selectedRows.value.add(key)
}

async function loadHomeHeroCardTranslationPreview() {
  loading.value = true
  errorMessage.value = ''
  try {
    rows.value = await visualShowcaseApi.previewHomeHeroCardTranslations(props.sourceCards, props.targetLanguages.map(language => language.value), previewRequest.signal)
    selectedRows.value = new Set(rows.value.filter(row => row.create).map(translationRowKey))
    reviewLocale.value = rows.value[0]?.locale ?? ''
  } catch (error) {
    if (previewRequest.signal.aborted) return
    const code = isAxiosError(error) ? error.response?.data?.code : undefined
    errorMessage.value = t(code === 'translation_unavailable' || code === 'translation_credentials_invalid' || code === 'authentication'
      ? 'visualShowcase.translation.credentialsError'
      : 'visualShowcase.translation.previewFailed')
  } finally {
    loading.value = false
  }
}

onMounted(() => { if (!props.drafts) void loadHomeHeroCardTranslationPreview() })
onBeforeUnmount(() => previewRequest.abort())
</script>
