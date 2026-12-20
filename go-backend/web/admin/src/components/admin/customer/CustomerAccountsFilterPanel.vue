<template>
  <AdminFilterPanel>
    <form class="grid grid-cols-1 gap-3 md:grid-cols-[minmax(240px,1.4fr)_minmax(150px,0.7fr)_auto]" @submit.prevent="emit('apply')">
      <label class="space-y-1 block">
        <span class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/70 block">{{ t('customers.filter.search') }}</span>
        <div class="relative">
          <Search class="pointer-events-none absolute left-3 top-1/2 size-3.5 -translate-y-1/2 text-muted-foreground/60" />
          <Input v-model="filters.search" class="h-9 pl-9" :placeholder="t('customers.filter.searchPlaceholder')" />
        </div>
      </label>

      <AdminFilterSelect v-model="filters.status" :label="t('customers.filter.status')" :options="statusOptions" />

      <label class="space-y-1 block">
        <span class="block text-[14px] font-black uppercase tracking-widest text-transparent select-none">{{ t('customers.filter.searchAction') }}</span>
        <div class="flex items-center gap-2">
          <Button type="submit" class="h-9 rounded-full px-4 font-black text-[14px] uppercase tracking-wider">
            <Search class="size-3.5" />
            {{ t('customers.filter.searchAction') }}
          </Button>
          <Button type="button" variant="outline" class="h-9 rounded-full px-3 font-black text-[14px] uppercase tracking-wider" @click="emit('reset')">
            <RotateCcw class="size-3.5" />
            {{ t('customers.filter.reset') }}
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
import type { CustomerFilters } from '@/modules/customer/customerTypes'
import { useAdminI18n } from '@/i18n'

interface CustomerFilterOption {
  label: string
  value: string
}

defineProps<{
  filters: CustomerFilters
}>()

const emit = defineEmits<{
  (event: 'apply'): void
  (event: 'reset'): void
}>()

const { t } = useAdminI18n()
const statusOptions = computed<CustomerFilterOption[]>(() => [
  { label: t('customers.filter.allStatuses'), value: 'all' },
  ...(['active', 'inactive', 'suspended'] as const).map((status) => ({
    label: t(`customers.status.${status}`),
    value: status,
  })),
])
</script>

