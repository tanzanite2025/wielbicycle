<template>
  <div class="flex flex-wrap items-center justify-between gap-2 text-[14px] text-muted-foreground">
    <span>
      {{ t('common.paginationTotal', { count: pagination.total || 0 }) }} ·
      {{ t('riskDisputesPage.pagination.currentPage', { page: pagination.page || 1, totalPages: pagination.total_pages || 1 }) }}
    </span>
    <div class="flex items-center gap-2">
      <button
        type="button"
        class="rounded-full border border-dashed px-3 py-1 font-bold disabled:opacity-40"
        :disabled="(pagination.page || 1) <= 1"
        @click="emit('page', Math.max(1, (pagination.page || 1) - 1))"
      >
        {{ t('common.previousPage') }}
      </button>
      <button
        type="button"
        class="rounded-full border border-dashed px-3 py-1 font-bold disabled:opacity-40"
        :disabled="(pagination.page || 1) >= (pagination.total_pages || 1)"
        @click="emit('page', (pagination.page || 1) + 1)"
      >
        {{ t('common.nextPage') }}
      </button>
      <select
        class="h-7 rounded-full border border-dashed bg-background px-2"
        :value="pagination.page_size || 20"
        @change="emitPageSize"
      >
        <option v-for="size in pageSizes" :key="size" :value="size">{{ t('common.itemsPerPage', { count: size }) }}</option>
      </select>
    </div>
  </div>
</template>

<script setup lang="ts">
interface RiskStrategyPagination {
  page?: number
  page_size?: number
  total?: number
  total_pages?: number
}

import { useAdminI18n } from '@/i18n'

const { t } = useAdminI18n()

withDefaults(defineProps<{
  pagination: RiskStrategyPagination
  pageSizes?: number[]
}>(), {
  pageSizes: () => [10, 20, 50, 100],
})

const emit = defineEmits<{
  (event: 'page', page: number): void
  (event: 'page-size', pageSize: number): void
}>()

const emitPageSize = (event: Event) => {
  const target = event.target
  if (target instanceof HTMLSelectElement) {
    emit('page-size', Number(target.value))
  }
}
</script>
