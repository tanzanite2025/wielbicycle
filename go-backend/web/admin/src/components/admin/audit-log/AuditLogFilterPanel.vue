<template>
  <AdminFilterPanel>
    <form class="grid grid-cols-1 gap-3 md:grid-cols-2 xl:grid-cols-4" @submit.prevent="emit('apply')">
      <label class="space-y-1 block xl:col-span-2">
        <span class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/70 block">{{ t('auditLogs.filter.keyword') }}</span>
        <div class="relative">
          <Search class="pointer-events-none absolute left-3 top-1/2 size-3.5 -translate-y-1/2 text-muted-foreground/60" />
          <Input v-model="filters.keyword" class="h-9 pl-9" :placeholder="t('auditLogs.filter.keywordPlaceholder')" />
        </div>
      </label>
      <AdminFilterSelect v-model="filters.action" :label="t('auditLogs.filter.action')" :options="actionFilterOptions" />
      <AdminFilterSelect v-model="filters.resource" :label="t('auditLogs.filter.resource')" :options="resourceFilterOptions" />
      <label class="space-y-1 block">
        <span class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/70 block">{{ t('auditLogs.filter.userId') }}</span>
        <Input v-model="filters.user_id" type="number" min="1" class="h-9" :placeholder="t('auditLogs.filter.allUsers')" />
      </label>
      <label class="space-y-1 block">
        <span class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/70 block">{{ t('auditLogs.filter.ipAddress') }}</span>
        <Input v-model="filters.ip_address" class="h-9 font-mono" :placeholder="t('auditLogs.filter.allAddresses')" />
      </label>
      <label class="space-y-1 block">
        <span class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/70 block">{{ t('auditLogs.filter.startDate') }}</span>
        <Input v-model="filters.start_date" type="date" class="h-9" />
      </label>
      <label class="space-y-1 block">
        <span class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/70 block">{{ t('auditLogs.filter.endDate') }}</span>
        <Input v-model="filters.end_date" type="date" class="h-9" />
      </label>
      <label class="space-y-1 block xl:col-span-4">
        <span class="block text-[14px] font-black uppercase tracking-widest text-transparent select-none">{{ t('auditLogs.filter.action') }}</span>
        <div class="flex items-center gap-2">
          <Button type="submit" class="h-9 rounded-full px-4 font-black text-[14px] uppercase tracking-wider">
            <Search class="size-3.5" />
            {{ t('auditLogs.filter.search') }}
          </Button>
          <Button type="button" variant="outline" class="h-9 rounded-full px-3 font-black text-[14px] uppercase tracking-wider" @click="emit('reset')">
            <RotateCcw class="size-3.5" />
            {{ t('auditLogs.filter.reset') }}
          </Button>
        </div>
      </label>
    </form>
  </AdminFilterPanel>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { RotateCcw, Search } from '@lucide/vue'
import AdminFilterPanel from '@/components/admin/AdminFilterPanel.vue'
import AdminFilterSelect from '@/components/admin/AdminFilterSelect.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import type { AuditLogFilters } from '@/modules/audit-log/auditLogTypes'
import { useAdminI18n } from '@/i18n'

interface AuditLogFilterOption {
  label: string
  value: string
}

defineProps<{
  filters: AuditLogFilters
}>()

const emit = defineEmits<{
  (event: 'apply'): void
  (event: 'reset'): void
}>()

const { t } = useAdminI18n()
const actionFilterOptions = computed<AuditLogFilterOption[]>(() => [
  { label: t('auditLogs.actionOptions.all'), value: 'all' },
  ...(['create', 'update', 'delete', 'view'] as const).map((action) => ({
    label: t(`auditLogs.actionOptions.${action}`),
    value: action,
  })),
])
const resourceFilterOptions = computed<AuditLogFilterOption[]>(() => [
  { label: t('auditLogs.resourceOptions.all'), value: 'all' },
  ...(['user', 'product', 'order', 'post', 'ticket', 'faq', 'gallery', 'subscription', 'marketing', 'setting'] as const).map((resource) => ({
    label: t(`auditLogs.resources.${resource}`),
    value: resource,
  })),
])
</script>

