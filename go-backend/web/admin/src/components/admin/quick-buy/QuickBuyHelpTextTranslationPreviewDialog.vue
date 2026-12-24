<template>
  <Dialog :open="true" @update:open="open => { if (!open) emit('close') }">
    <DialogContent size="xl" mobile-height="available" class="flex h-[min(90dvh,56rem)] flex-col gap-0 overflow-hidden p-0">
      <DialogHeader class="shrink-0 border-b px-5 py-4 pr-12">
        <DialogTitle>QUICK 统一弹层说明翻译预览</DialogTitle>
        <DialogDescription>可逐项修改 {{ targetLanguages.length }} 种译文。确认后将替换草稿中对应语言的说明。</DialogDescription>
      </DialogHeader>
      <section class="max-h-[22dvh] shrink-0 space-y-1 overflow-y-auto border-b bg-muted/30 px-5 py-3">
        <h3 class="text-sm font-semibold">中文原文（{{ sourceLabel }}）</h3>
        <p class="whitespace-pre-wrap break-words">{{ sourceText }}</p>
      </section>
      <div class="min-h-0 flex-1 overflow-y-auto px-5 py-4">
        <p v-if="loading" role="status" class="flex items-center gap-2">
          <LoaderCircle class="size-4 animate-spin" />正在翻译…
        </p>
        <div v-else-if="errorMessage" class="space-y-3">
          <p role="alert" class="text-destructive">{{ errorMessage }}</p>
          <Button variant="outline" @click="loadQuickBuyHelpTextTranslationPreview">重新翻译</Button>
        </div>
        <div v-else class="space-y-4">
          <label v-for="row in rows" :key="row.locale" class="block space-y-1.5">
            <span class="text-sm font-bold">{{ targetLanguageLabels.get(row.locale) }}</span>
            <Textarea v-model="row.help_text" :lang="row.locale" dir="auto" class="min-h-20 resize-y" :aria-invalid="!row.help_text.trim()" />
            <span v-if="!row.help_text.trim()" class="text-sm text-destructive">请填写译文</span>
          </label>
        </div>
      </div>
      <DialogFooter class="mx-0 mb-0 shrink-0 flex-row flex-wrap justify-end">
        <Button variant="outline" @click="emit('close')">取消</Button>
        <Button :disabled="!canConfirm" @click="emit('confirm', rows)">确定回填</Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { isAxiosError } from 'axios'
import { LoaderCircle } from '@lucide/vue'
import quickBuyApi, { type QuickBuyHelpTextTranslationPreviewRow } from '@/api/quickBuy'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Textarea } from '@/components/ui/textarea'
import type { LanguageOption } from '@/lib/languages'

const props = defineProps<{ sourceText: string; sourceLabel: string; targetLanguages: LanguageOption[] }>()
const emit = defineEmits<{ close: []; confirm: [rows: QuickBuyHelpTextTranslationPreviewRow[]] }>()
const targetLanguageLabels = computed(() => new Map(props.targetLanguages.map(option => [option.value, option.label])))
const rows = ref<QuickBuyHelpTextTranslationPreviewRow[]>([])
const loading = ref(true)
const errorMessage = ref('')
const previewRequest = new AbortController()
const canConfirm = computed(() => !loading.value && !errorMessage.value && rows.value.length > 0 && rows.value.every(row => row.help_text.trim()))

async function loadQuickBuyHelpTextTranslationPreview() {
  loading.value = true
  errorMessage.value = ''
  try {
    rows.value = await quickBuyApi.previewQuickBuyHelpTextTranslations(props.sourceText, [...targetLanguageLabels.value.keys()], previewRequest.signal)
  } catch (error) {
    if (!previewRequest.signal.aborted) {
      errorMessage.value = quickBuyTranslationPreviewErrorMessage(error)
    }
  } finally {
    loading.value = false
  }
}

function quickBuyTranslationPreviewErrorMessage(error: unknown): string {
  if (!isAxiosError(error)) return '预览数据不完整，请重新翻译。'
  if (error.response?.status === 404) return '当前后台找不到 QUICK 说明翻译接口，请检查后台版本（HTTP 404）。'
  if (error.code === 'ECONNABORTED' || error.code === 'ETIMEDOUT') return '翻译请求超时，请重新翻译。'
  if (!error.response) return '暂时无法连接后台，请检查连接后重试。'
  const detail = error.response.data?.message || error.response.data?.error
  return typeof detail === 'string' && detail.trim() ? detail : `翻译请求失败（HTTP ${error.response.status}），请重试。`
}

onMounted(loadQuickBuyHelpTextTranslationPreview)
onBeforeUnmount(() => previewRequest.abort())
</script>
