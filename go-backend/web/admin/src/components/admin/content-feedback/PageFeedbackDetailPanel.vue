<template>
  <aside class="min-h-0 overflow-auto rounded-[24px] border border-dashed border-border/80 bg-card p-4">
    <div v-if="selected" class="space-y-5">
      <div class="flex items-start justify-between gap-3">
        <div class="min-w-0">
          <p class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">
            {{ t('pageFeedback.details.feedbackReference', { id: selected.id }) }}
          </p>
          <h2 class="mt-1 truncate text-base font-black">{{ displayPageFeedbackTitle(selected) }}</h2>
          <p class="mt-1 truncate font-mono text-[14px] text-muted-foreground">{{ displayPageFeedbackPath(selected) }}</p>
        </div>
        <Badge :variant="pageFeedbackStatusBadgeVariant(selected.status)">
          {{ pageFeedbackStatusLabel(selected.status) }}
        </Badge>
      </div>

      <div class="grid grid-cols-2 gap-2 text-[14px]">
        <div class="rounded-xl bg-muted/40 p-3">
          <p class="font-black uppercase text-muted-foreground">{{ t('pageFeedback.threadKey') }}</p>
          <p class="mt-1 truncate font-mono">{{ selected.thread_key }}</p>
          <p class="mt-1 text-[14px] text-muted-foreground">{{ selected.locale || '-' }}</p>
        </div>
        <div class="rounded-xl bg-muted/40 p-3">
          <p class="font-black uppercase text-muted-foreground">{{ t('pageFeedback.details.user') }}</p>
          <p class="mt-1 truncate">{{ selected.name || t('pageFeedback.noName') }}</p>
          <p class="truncate text-[14px] text-muted-foreground">{{ selected.email || t('pageFeedback.userReference', { id: selected.user_id }) }}</p>
          <p class="truncate font-mono text-[14px] text-muted-foreground/80">
            {{ t('pageFeedback.sourceReference', { source: displaySourceHashPreview(selected.source_hash_preview) }) }}
          </p>
        </div>
      </div>

      <div class="space-y-2">
        <p class="text-[14px] font-semibold">{{ t('pageFeedback.details.message') }}</p>
        <div class="rounded-xl border border-dashed border-border/80 bg-muted/20 p-3 text-sm leading-6 whitespace-pre-wrap">
          {{ selected.content }}
        </div>
      </div>

      <div class="border-y border-dashed py-3 text-[14px] text-muted-foreground">
        <p>{{ t('pageFeedback.details.submittedAt', { date: formatPageFeedbackDate(selected.created_at, locale) }) }}</p>
        <p v-if="selected.reviewed_at">{{ t('pageFeedback.details.reviewedAt', { date: formatPageFeedbackDate(selected.reviewed_at, locale) }) }}</p>
        <p v-if="selected.replied_at">{{ t('pageFeedback.details.repliedAt', { date: formatPageFeedbackDate(selected.replied_at, locale) }) }}</p>
      </div>

      <div class="space-y-2">
        <label for="feedback-reply-content" class="text-[14px] font-semibold">{{ t('pageFeedback.details.publicReply') }}</label>
        <Textarea
          id="feedback-reply-content"
          v-model="replyContent"
          class="min-h-32 resize-y"
          maxlength="3000"
          :placeholder="t('pageFeedback.details.replyPlaceholder')"
          :disabled="!canEdit"
        />
      </div>

      <div class="space-y-2">
        <label for="feedback-moderation-status" class="text-[14px] font-semibold">{{ t('pageFeedback.details.moderationStatus') }}</label>
        <select id="feedback-moderation-status" v-model="nextStatus" class="h-9 w-full rounded-md border border-dashed border-border bg-background px-3 text-sm" :disabled="!canEdit">
          <option v-for="status in pageFeedbackStatuses" :key="status" :value="status">{{ pageFeedbackStatusLabel(status) }}</option>
        </select>
      </div>

      <div v-if="canEdit" class="flex flex-wrap gap-2">
        <Button :disabled="submitting" @click="save">
          <Send class="size-4" />
          {{ t('pageFeedback.actions.save') }}
        </Button>
        <Button
          v-if="selected.status !== 'approved'"
          variant="outline"
          :disabled="submitting"
          @click="quickUpdate('approved')"
        >
          <CircleCheck class="size-4" />
          {{ t('pageFeedback.actions.approve') }}
        </Button>
        <Button
          v-if="selected.status !== 'hidden'"
          variant="outline"
          :disabled="submitting"
          @click="quickUpdate('hidden')"
        >
          <EyeOff class="size-4" />
          {{ t('pageFeedback.actions.hide') }}
        </Button>
        <Button
          v-if="selected.status !== 'pending'"
          variant="outline"
          :disabled="submitting"
          @click="quickUpdate('pending')"
        >
          <RotateCcw class="size-4" />
          {{ t('pageFeedback.actions.returnToPending') }}
        </Button>
      </div>

      <div v-else class="rounded-xl border border-dashed border-border/80 bg-muted/20 p-3 text-[14px] text-muted-foreground">
        {{ t('pageFeedback.details.readOnly', { permission: 'content:edit' }) }}
      </div>
    </div>

    <div v-else class="flex h-full min-h-64 items-center justify-center text-center text-sm text-muted-foreground">
      {{ t('pageFeedback.details.selectFeedback') }}
    </div>
  </aside>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { CircleCheck, EyeOff, RotateCcw, Send } from '@lucide/vue'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Textarea } from '@/components/ui/textarea'
import { useAdminI18n } from '@/i18n'
import {
  displayPageFeedbackPath,
  displayPageFeedbackTitle,
  displaySourceHashPreview,
  formatPageFeedbackDate,
  pageFeedbackStatusBadgeVariant,
  pageFeedbackStatusLabel,
  pageFeedbackStatuses,
  type PageFeedbackItem,
  type PageFeedbackStatus,
} from '@/modules/content-feedback/pageFeedbackTypes'

const { locale, t } = useAdminI18n()

const props = defineProps<{
  selected: PageFeedbackItem | null
  canEdit: boolean
  submitting: boolean
}>()

const emit = defineEmits<{
  save: [payload: { status: PageFeedbackStatus; reply_content: string }]
}>()

const replyContent = ref('')
const nextStatus = ref<PageFeedbackStatus>('pending')

watch(
  () => props.selected,
  (item) => {
    replyContent.value = item?.reply_content || ''
    nextStatus.value = item?.status || 'pending'
  },
  { immediate: true },
)

const save = (): void => {
  emit('save', {
    status: nextStatus.value,
    reply_content: replyContent.value.trim(),
  })
}

const quickUpdate = (status: PageFeedbackStatus): void => {
  nextStatus.value = status
  save()
}
</script>

