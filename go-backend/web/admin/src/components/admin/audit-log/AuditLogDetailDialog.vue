<template>
  <Dialog :open="open" @update:open="emit('update:open', $event)">
    <DialogContent size="lg" class="max-h-[90dvh] overflow-y-auto" @open-auto-focus.prevent>
      <DialogHeader>
        <DialogTitle>{{ t('auditLogs.detail.title') }}</DialogTitle>
        <DialogDescription v-if="currentLog">{{ t('auditLogs.detail.description', { logId: currentLog.id }) }}</DialogDescription>
      </DialogHeader>

      <div v-if="detailLoading" class="flex h-52 items-center justify-center">
        <LoaderCircle class="size-5 animate-spin text-primary" :aria-label="t('auditLogs.detail.loading')" />
      </div>
      <div v-else-if="currentLog" class="space-y-6">
        <dl class="grid overflow-hidden rounded-lg border sm:grid-cols-2">
          <DetailItem :label="t('auditLogs.detail.user')">{{ t('auditLogs.detail.userValue', { name: currentLog.username || '-', userId: currentLog.user_id || '-' }) }}</DetailItem>
          <DetailItem :label="t('auditLogs.detail.status')"><AdminStatusBadge :tone="currentLog.status === 'success' ? 'green' : 'coral'">{{ currentLog.status === 'success' ? t('auditLogs.status.success') : t('auditLogs.status.failed') }}</AdminStatusBadge></DetailItem>
          <DetailItem :label="t('auditLogs.detail.action')"><AdminStatusBadge :tone="actionTone(currentLog.action)">{{ actionName(currentLog.action) }}</AdminStatusBadge></DetailItem>
          <DetailItem :label="t('auditLogs.detail.resource')">{{ t('auditLogs.detail.resourceValue', { name: resourceName(currentLog.resource), resourceId: currentLog.resource_id || '-' }) }}</DetailItem>
          <DetailItem :label="t('auditLogs.detail.method')"><AdminStatusBadge :tone="methodTone(currentLog.method)">{{ currentLog.method || '-' }}</AdminStatusBadge></DetailItem>
          <DetailItem :label="t('auditLogs.detail.duration')">{{ currentLog.duration || 0 }} ms</DetailItem>
          <DetailItem :label="t('auditLogs.detail.ipAddress')"><span class="font-mono text-[14px]">{{ currentLog.ip_address || '-' }}</span></DetailItem>
          <DetailItem :label="t('auditLogs.detail.time')">{{ formatDate(currentLog.created_at) }}</DetailItem>
          <DetailItem :label="t('auditLogs.detail.path')" class="sm:col-span-2"><span class="break-all font-mono text-[14px]">{{ currentLog.path || '-' }}</span></DetailItem>
          <DetailItem :label="t('auditLogs.detail.userAgent')" class="sm:col-span-2"><span class="break-all text-[14px]">{{ currentLog.user_agent || '-' }}</span></DetailItem>
        </dl>

        <Alert v-if="currentLog.error_message" variant="destructive">
          <CircleAlert class="size-4" />
          <AlertTitle>{{ t('auditLogs.detail.error') }}</AlertTitle>
          <AlertDescription class="whitespace-pre-wrap break-words">{{ currentLog.error_message }}</AlertDescription>
        </Alert>

        <JsonSection v-if="currentLog.changes" :title="t('auditLogs.detail.changes')" :value="currentLog.changes" />
        <div v-if="currentLog.old_value || currentLog.new_value" class="grid gap-4 md:grid-cols-2">
          <JsonSection v-if="currentLog.old_value" :title="t('auditLogs.detail.before')" :value="currentLog.old_value" />
          <JsonSection v-if="currentLog.new_value" :title="t('auditLogs.detail.after')" :value="currentLog.new_value" />
        </div>
      </div>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { defineComponent, h } from 'vue'
import type { PropType } from 'vue'
import { CircleAlert, LoaderCircle } from '@lucide/vue'
import AdminStatusBadge from '@/components/admin/AdminStatusBadge.vue'
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import type {
  AuditLogDateFormatter,
  AuditLogJsonValue,
  AuditLogLabelResolver,
  AuditLogRecord,
  AuditLogToneResolver
} from '@/modules/audit-log/auditLogTypes'
import { useAdminI18n } from '@/i18n'

withDefaults(defineProps<{
  open?: boolean
  detailLoading?: boolean
  currentLog?: AuditLogRecord | null
  actionName: AuditLogLabelResolver
  actionTone: AuditLogToneResolver
  resourceName: AuditLogLabelResolver
  methodTone: AuditLogToneResolver
  formatDate: AuditLogDateFormatter
}>(), {
  open: false,
  detailLoading: false,
  currentLog: null
})

const emit = defineEmits<{
  (event: 'update:open', value: boolean): void
}>()

const { t } = useAdminI18n()

const DetailItem = defineComponent({
  props: {
    label: { type: String, required: true },
    value: { type: [String, Number], default: '' }
  },
  setup(props, { slots }) {
 return () => h('div', { class: 'space-y-1'}, [
 h('dt', { class: 'text-[14px] font-black uppercase tracking-widest text-muted-foreground/70 block'}, props.label),
 h('dd', { class: 'text-[14px] font-bold'}, slots.default ? slots.default() : (props.value || '-'))
    ])
  }
})

const JsonSection = defineComponent({
  props: {
    title: { type: String, required: true },
    value: { type: null as unknown as PropType<AuditLogJsonValue>, required: true }
  },
  setup(props) {
 return () => h('section', { class: 'min-w-0 space-y-2'}, [
 h('h3', { class: 'text-sm font-black tracking-tighter uppercase text-foreground'}, props.title),
 h('pre', { class: 'max-h-80 overflow-auto rounded-lg border border-dashed bg-muted/40 p-3 font-mono text-[14px] leading-5 whitespace-pre-wrap break-words'}, formatJSON(props.value))
    ])
  }
})

const formatJSON = (value: AuditLogJsonValue): string => {
  if (typeof value !== 'string') return JSON.stringify(value, null, 2)
  try { return JSON.stringify(JSON.parse(value), null, 2) } catch { return value }
}
</script>

