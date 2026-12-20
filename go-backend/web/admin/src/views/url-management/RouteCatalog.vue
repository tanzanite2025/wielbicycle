<template>
 <div class="space-y-4">
    <AdminPageHeader
      :title="pageMeta.title"
      :description="pageMeta.description"
    >
      <template #actions>
        <Button variant="outline" title="重新读取当前台账和最近检查结果" :disabled="loading || statsLoading" @click="refreshAll">
 <RefreshCw :class="['size-4', loading || statsLoading ? 'animate-spin': '']" />
          刷新
        </Button>
      </template>
    </AdminPageHeader>

    <AdminStorefrontLanguageDisplayCard
      :model-value="filters.locale"
      :language-options="languageOptions"
      :disabled="loading || statsLoading"
      :loading="loading || statsLoading"
      aria-label="URL 路由台账语言"
      @update:model-value="selectLocale"
    />

    <AdminStatsGrid :items="statItems" @select="handleStatSelection" />

    <StorefrontRouteCatalogFilterPanel
      :filters="filters"
      :stats="stats"
      :pagination-total="pagination.total"
      :locale-label="selectedLocaleLabel"
      :mode="mode"
      :loading="loading"
 @apply="applyCatalogFilters"
      @reset="resetCatalogFilters"
    />

    <StorefrontRouteCatalogTable
      :items="items"
      :pagination="pagination"
      :loading="loading"
      :can-select="canEdit"
      :selected-entry-ids="selectedEntryIds"
      :selection-disabled="urlOperationStore.running"
      @open-detail="openDetail"
      @select-entries="updateEntrySelection"
      @run-check="checkSelectedEntries"
      @update-page="updatePage"
      @update-page-size="updatePageSize"
    />

    <StorefrontRouteCatalogDetailDialog
      v-model:open="detailOpen"
      :selected-entry="selectedEntry"
      :history-items="historyItems"
      :history-pagination="historyPagination"
      :latest-history-item="latestHistoryItem"
      :detail-loading="detailLoading"
      :history-loading="historyLoading"
      :can-edit="canEdit"
      @update-history-page="updateHistoryPage"
      @update-history-page-size="updateHistoryPageSize"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import {
  CircleCheck,
  Eye,
  RefreshCw,
  Search,
  TriangleAlert,
} from '@lucide/vue'
import AdminPageHeader from '@/components/admin/AdminPageHeader.vue'
import AdminStatsGrid from '@/components/admin/AdminStatsGrid.vue'
import AdminStorefrontLanguageDisplayCard from '@/components/admin/AdminStorefrontLanguageDisplayCard.vue'
import StorefrontRouteCatalogDetailDialog from '@/components/admin/url-management/route-catalog/StorefrontRouteCatalogDetailDialog.vue'
import StorefrontRouteCatalogFilterPanel from '@/components/admin/url-management/route-catalog/StorefrontRouteCatalogFilterPanel.vue'
import StorefrontRouteCatalogTable from '@/components/admin/url-management/route-catalog/StorefrontRouteCatalogTable.vue'
import { Button } from '@/components/ui/button'
import { useSupportedLanguages } from '@/composables/useSupportedLanguages'
import { type RouteCatalogMode, useStorefrontRouteCatalog } from '@/composables/url-management/useStorefrontRouteCatalog'
import { useAuthStore } from '@/stores/auth'
import { useURLOperationStore } from '@/stores/urlOperation'
import { translateAdmin as t } from '@/i18n'

const props = withDefaults(defineProps<{
  mode?: RouteCatalogMode
}>(), {
  mode: 'catalog',
})

const authStore = useAuthStore()
const urlOperationStore = useURLOperationStore()
const supportedLanguages = useSupportedLanguages()
const languageOptions = supportedLanguages.languageOptions
const canEdit = authStore.hasPermission('url:edit')
const selectedEntryIds = ref<number[]>([])

const {
  stats,
  mode,
  items,
  loading,
  statsLoading,
  detailLoading,
  historyLoading,
  detailOpen,
  selectedEntry,
  historyItems,
  filters,
  pagination,
  historyPagination,
  latestHistoryItem,
  applyPreset,
  refreshAll,
  applyFilters,
  resetFilters,
  updatePage,
  updatePageSize,
  openDetail,
  updateHistoryPage,
  updateHistoryPageSize,
} = useStorefrontRouteCatalog(canEdit)

const pageMeta = computed(() => ({
  catalog: {
    title: t('urlManagementTitles.routeCatalog'),
    description: '查看路由台账、筛选检查状态并批量检查 URL',
  },
  canonical: {
    title: t('urlManagementTitles.canonicalConflicts'),
    description: '检查 Canonical 不一致与同路径来源冲突',
  },
}[props.mode]))

const statItems = computed(() => props.mode === 'canonical'
  ? [
      { key: 'total', label: '冲突 URL', value: stats.value.total, icon: Eye, tone: 'blue' },
      { key: 'canonical', label: 'Canonical 不一致', value: stats.value.canonical_mismatch, icon: TriangleAlert, tone: stats.value.canonical_mismatch ? 'amber' : 'gray' },
      { key: 'duplicate', label: '路径重复', value: stats.value.duplicate, icon: Eye, tone: stats.value.duplicate ? 'amber' : 'gray' },
      { key: 'checked', label: '已检查', value: stats.value.checked, icon: CircleCheck, tone: 'green' },
      { key: 'unchecked', label: '未检查', value: stats.value.unchecked, icon: RefreshCw, tone: stats.value.unchecked ? 'amber' : 'gray', action: true },
    ]
  : [
      { key: 'total', label: 'URL 总量', value: stats.value.total, icon: Eye, tone: 'blue' },
      { key: 'healthy', label: '正常可用', value: stats.value.ok, icon: CircleCheck, tone: 'green' },
      { key: 'attention', label: '待优化路由', value: stats.value.needs_attention, icon: TriangleAlert, tone: stats.value.needs_attention ? 'amber' : 'gray' },
      { key: 'not-found', label: '404', value: stats.value.not_found, icon: Search, tone: stats.value.not_found ? 'coral' : 'gray' },
      { key: 'unchecked', label: '未检查', value: stats.value.unchecked, icon: RefreshCw, tone: stats.value.unchecked ? 'amber' : 'gray', action: true },
      { key: 'duplicate', label: '路径重复', value: stats.value.duplicate, icon: Eye, tone: stats.value.duplicate ? 'amber' : 'gray' },
    ])
const selectedLocaleLabel = computed(() => supportedLanguages.localeName(filters.locale))

const selectLocale = (locale: string | number): void => {
  const nextLocale = String(locale)
  if (!nextLocale || nextLocale === filters.locale) return
  filters.locale = nextLocale
  selectedEntryIds.value = []
  pagination.page = 1
  void refreshAll()
}

const handleStatSelection = (key: string): void => {
  if (key !== 'unchecked') return
  if (mode.value === 'catalog') {
    filters.search = ''
    filters.source_type = 'all'
    filters.entry_status = 'all'
    filters.searchable = 'all'
    filters.search_profile_status = 'all'
    filters.includeAliases = true
  }
  filters.check_status = 'unchecked'
  selectedEntryIds.value = []
  pagination.page = 1
  void applyFilters()
}

const applyCatalogFilters = (): void => {
  selectedEntryIds.value = []
  applyFilters()
}

const resetCatalogFilters = (): void => {
  selectedEntryIds.value = []
  resetFilters()
}

const updateEntrySelection = (ids: number[], selected: boolean): void => {
  const nextSelection = new Set(selectedEntryIds.value)
  for (const id of ids) {
    if (selected) nextSelection.add(id)
    else nextSelection.delete(id)
  }
  selectedEntryIds.value = [...nextSelection]
}

const checkSelectedEntries = async (): Promise<void> => {
  if (!canEdit || urlOperationStore.running || selectedEntryIds.value.length === 0) return

  const checkLocale = filters.locale !== 'all' ? filters.locale : ''
  await urlOperationStore.run(
    { locale: checkLocale || undefined, include_aliases: true, sync_latest: true },
    checkLocale,
    [...selectedEntryIds.value],
  )
  if (!urlOperationStore.taskId) return
  selectedEntryIds.value = []
  await refreshAll()
}

watch(
  () => props.mode,
  () => {
    selectedEntryIds.value = []
  },
)

watch(
  () => props.mode,
  (mode, previousMode) => {
    applyPreset(mode, Boolean(previousMode))
  },
  { immediate: true },
)

onMounted(async () => {
  await supportedLanguages.fetchLanguages()
  if (!filters.locale && supportedLanguages.defaultLocale.value) {
    filters.locale = supportedLanguages.defaultLocale.value
  }
  await refreshAll()
})
</script>
