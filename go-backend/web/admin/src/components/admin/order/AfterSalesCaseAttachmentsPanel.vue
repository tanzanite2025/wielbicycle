<template>
  <section class="space-y-3 border-t border-dashed pt-5">
    <div class="flex items-center justify-between gap-3">
      <h3 class="text-sm font-black uppercase text-foreground">{{ t('afterSales.attachments.title') }}</h3>
      <span class="text-[14px] text-muted-foreground">{{ t('afterSales.attachments.count', { count: attachments.length }) }}</span>
    </div>

    <div v-if="loading" class="rounded-lg border border-dashed p-5 text-center text-sm text-muted-foreground">
      {{ t('afterSales.attachments.loading') }}
    </div>
    <div v-else-if="!attachments.length" class="rounded-lg border border-dashed p-5 text-center text-sm text-muted-foreground">
      {{ t('afterSales.attachments.empty') }}
    </div>
    <div v-else class="grid gap-3 sm:grid-cols-2">
      <article
        v-for="attachment in attachments"
        :key="String(attachment.id)"
        class="overflow-hidden rounded-lg border bg-background"
      >
        <AuthorizedPrivateOrderAttachmentPreviewAndDownload class="p-3" :path="attachmentUrl(attachment)" :label="attachment.filename || t('afterSales.attachments.fallbackLabel')" :filename="attachment.filename || 'attachment'" />
        <p class="px-3 pb-3 text-[14px] text-muted-foreground">{{ attachment.content_type || attachment.kind || t('afterSales.attachments.fallbackType') }} · {{ attachment.size_bytes || 0 }} {{ t('afterSales.attachments.byteUnit') }}</p>
      </article>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import AuthorizedPrivateOrderAttachmentPreviewAndDownload from '@/components/admin/AuthorizedPrivateOrderAttachmentPreviewAndDownload.vue'
import type { AfterSalesCaseAttachment, AfterSalesCaseID } from '@/api/afterSales'
import { useAdminI18n } from '@/i18n'

const { t } = useAdminI18n()

const props = withDefaults(defineProps<{
  caseId?: AfterSalesCaseID | null
  attachments?: AfterSalesCaseAttachment[] | null
  loading?: boolean
}>(), {
  caseId: null,
  attachments: () => [],
  loading: false,
})

const attachments = computed(() => props.attachments || [])

const attachmentUrl = (attachment: AfterSalesCaseAttachment): string => {
  if (!props.caseId || !attachment.id) return '#'
  return `/api/admin/after-sales/${encodeURIComponent(String(props.caseId))}/attachments/${encodeURIComponent(String(attachment.id))}`
}
</script>
