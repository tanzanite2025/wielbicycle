<template>
  <AdminFilterPanel>
    <div class="flex flex-col gap-3 xl:flex-row xl:items-start xl:justify-between">
      <div class="min-w-0">
        <p class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/60">
          {{ t('urlSearchManagementFilter.controlPanel') }}
        </p>
        <h2 class="mt-1 text-sm font-black">
          {{ t('urlSearchManagementFilter.title') }}
        </h2>
        <p class="mt-1 text-[14px] text-muted-foreground">
          {{ t('urlSearchManagementFilter.description') }}
        </p>
      </div>

      <div class="shrink-0 text-left text-[14px] font-mono text-muted-foreground xl:text-right">
        <p>{{ t('urlSearchManagementFilter.showing', { count: paginationTotal }) }}</p>
        <p class="mt-1">{{ t('urlSearchManagementFilter.language') }} · {{ currentLocaleLabel }}</p>
        <p class="mt-1">{{ t('urlSearchManagementFilter.configuration') }} · {{ currentProfileStatusLabel }}</p>
      </div>
    </div>

    <form
      class="mt-4 grid grid-cols-1 gap-3 md:grid-cols-2 xl:grid-cols-[minmax(220px,1.6fr)_repeat(3,minmax(150px,1fr))_auto]"
      @submit.prevent="emit('apply')"
    >
      <label class="block space-y-1">
        <span class="block text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">
          {{ t('urlSearchManagementFilter.search') }}
        </span>
        <Input
          v-model="filters.search"
          autocomplete="off"
          :placeholder="t('urlSearchManagementFilter.searchPlaceholder')"
        />
      </label>

      <AdminFilterSelect
        v-model="filters.locale"
        :label="t('urlSearchManagementFilter.language')"
        :options="localeOptions"
      />

      <AdminFilterSelect
        v-model="filters.source_type"
        :label="t('urlSearchManagementFilter.source')"
        :options="sourceOptions"
      />

      <AdminFilterSelect
        v-model="filters.search_profile_status"
        :label="t('urlSearchManagementFilter.profile')"
        :options="profileStatusOptions"
      />

      <label class="block space-y-1">
        <span class="block text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">
          {{ t('urlSearchManagementFilter.aliases') }}
        </span>
        <div class="flex h-9 items-center gap-2 rounded-md border border-input bg-background px-3">
          <Switch v-model="filters.includeAliases" size="sm" />
          <span class="text-[14px] text-muted-foreground">{{ t('urlSearchManagementFilter.aliasesDescription') }}</span>
        </div>
      </label>

      <div class="flex items-end gap-2 md:col-span-2 xl:col-span-5 xl:justify-end">
        <Button
          type="submit"
          class="h-9 px-3 text-[14px] font-black uppercase tracking-wider"
          :disabled="loading"
        >
          <Search class="size-3.5" />
          {{ t('urlSearchManagementFilter.apply') }}
        </Button>
        <Button
          type="button"
          variant="outline"
          class="h-9 px-3 text-[14px] font-black uppercase tracking-wider"
          :disabled="loading"
          @click="emit('reset')"
        >
          {{ t('urlSearchManagementFilter.reset') }}
        </Button>
      </div>
    </form>
  </AdminFilterPanel>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { Search } from '@lucide/vue'
import AdminFilterPanel from '@/components/admin/AdminFilterPanel.vue'
import AdminFilterSelect from '@/components/admin/AdminFilterSelect.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Switch } from '@/components/ui/switch'
import type { StorefrontRouteCatalogFilters } from '@/composables/url-management/useStorefrontRouteCatalog'
import { useAdminI18n } from '@/i18n'

const { t } = useAdminI18n()

const props = defineProps<{
  filters: StorefrontRouteCatalogFilters
  paginationTotal: number
  localeFilterOptions: Array<{ value: string, label: string }>
  loading?: boolean
}>()

const emit = defineEmits<{
  (event: 'apply'): void
  (event: 'reset'): void
}>()

const localeOptions = computed(() => [
  { value: 'all', label: t('urlSearchManagementFilter.allLanguages') },
  ...props.localeFilterOptions,
])

const sourceOptions = computed(() => [
  { value: 'all', label: t('urlSearchManagementFilter.sourceOptions.all') },
  { value: 'static', label: t('urlSearchManagementFilter.sourceOptions.static') },
  { value: 'product', label: t('urlSearchManagementFilter.sourceOptions.product') },
  { value: 'blog', label: t('urlSearchManagementFilter.sourceOptions.blog') },
  { value: 'alias', label: t('urlSearchManagementFilter.sourceOptions.alias') },
])

const profileStatusOptions = computed(() => [
  { value: 'all', label: t('urlSearchManagementFilter.profileStatusOptions.all') },
  { value: 'configured', label: t('urlSearchManagementFilter.profileStatusOptions.configured') },
  { value: 'unconfigured', label: t('urlSearchManagementFilter.profileStatusOptions.unconfigured') },
])

const currentLocaleLabel = computed(() => {
  const selectedLocale = props.filters.locale
  if (selectedLocale === 'all') return t('urlSearchManagementFilter.allLanguages')
  return localeOptions.value.find(option => option.value === selectedLocale)?.label || selectedLocale
})

const currentProfileStatusLabel = computed(() => {
  const selectedStatus = props.filters.search_profile_status
  return profileStatusOptions.value.find(option => option.value === selectedStatus)?.label || selectedStatus
})
</script>
