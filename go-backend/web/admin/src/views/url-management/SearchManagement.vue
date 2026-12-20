<template>
  <div class="space-y-4">
    <AdminPageHeader
      :title="t('urlManagementTitles.search')"
      :description="t('urlSearchManagementPage.description')"
    >
      <template #actions>
        <p v-if="!canEdit" class="text-[14px] text-muted-foreground">
          {{ t('urlSearchManagementPage.missingEditPermission') }}
        </p>
        <Button variant="outline" :disabled="loading || profilesLoading" @click="reloadAll">
          <RefreshCw :class="['size-4', loading || profilesLoading ? 'animate-spin' : '']" />
          {{ t('urlSearchManagementPage.refresh') }}
        </Button>
      </template>
    </AdminPageHeader>

    <SearchManagementFilterPanel
      :filters="filters"
      :pagination-total="pagination.total"
      :locale-filter-options="localeFilterOptions"
      :loading="loading || profilesLoading"
      @apply="applyFilters"
      @reset="resetFilters"
    />

    <AdminStatsGrid :items="statItems" />

    <AdminTablePanel :loading="loading">
      <Table class="w-full min-w-[1120px] table-fixed">
        <TableHeader>
          <TableRow>
            <TableHead class="w-[34%]">{{ t('urlSearchManagementPage.table.url') }}</TableHead>
            <TableHead class="w-[10%]">{{ t('urlSearchManagementPage.table.sourceAndLanguage') }}</TableHead>
            <TableHead class="w-[15%]">{{ t('urlSearchManagementPage.table.configuration') }}</TableHead>
            <TableHead class="w-[13%]">{{ t('urlSearchManagementPage.table.keywords') }}</TableHead>
            <TableHead class="w-[14%]">{{ t('urlSearchManagementPage.table.displayCopy') }}</TableHead>
            <TableHead class="w-[14%]">{{ t('urlSearchManagementPage.table.syncStatus') }}</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow v-if="items.length === 0">
            <TableCell colspan="6" class="h-40 text-center text-sm text-muted-foreground">
              {{ loading ? t('urlSearchManagementPage.table.loading') : t('urlSearchManagementPage.table.empty') }}
            </TableCell>
          </TableRow>

          <TableRow v-for="item in items" :key="item.id">
            <TableCell>
              <div class="min-w-0">
                <p class="truncate font-bold">{{ item.title || t('urlSearchManagementPage.table.unnamedPage') }}</p>
                <p class="mt-1 truncate font-mono text-[14px] text-muted-foreground">
                  {{ item.path }}
                </p>
                <p v-if="item.source_key" class="mt-1 truncate text-[14px] text-muted-foreground">
                  {{ t('urlSearchManagementPage.table.sourceKey') }} · {{ item.source_key }}
                </p>
              </div>
            </TableCell>

            <TableCell>
              <AdminStatusBadge :tone="sourceTone(item.source_type)">
                {{ sourceLabel(item.source_type) }}
              </AdminStatusBadge>
              <p class="mt-1 font-mono text-[14px] text-muted-foreground">{{ item.locale }}</p>
            </TableCell>

            <TableCell>
              <Button
                v-if="canEdit"
                type="button"
                variant="ghost"
                size="sm"
                class="h-auto justify-start gap-2 rounded-md px-1 py-1"
                :aria-label="t('urlSearchManagementPage.table.editAriaLabel', { path: item.path, action: profileFor(item) ? t('urlSearchManagementPage.table.editConfiguration') : t('urlSearchManagementPage.table.configure') })"
                :disabled="editingRouteID === item.id"
                @click="openEditor(item)"
              >
                <AdminStatusBadge :tone="searchStatusTone(item)">
                  {{ searchStatusLabel(item) }}
                </AdminStatusBadge>
                <span class="text-[14px] font-bold text-primary">
                  {{ profileFor(item) ? t('urlSearchManagementPage.table.editConfiguration') : t('urlSearchManagementPage.table.configure') }}
                </span>
              </Button>
              <AdminStatusBadge v-else :tone="searchStatusTone(item)">
                {{ searchStatusLabel(item) }}
              </AdminStatusBadge>
              <p class="mt-1 text-[14px] text-muted-foreground">
                {{ searchConfigLabel(item) }}
              </p>
            </TableCell>

            <TableCell>
              <div class="flex flex-wrap gap-1">
                <span
                  v-for="keyword in profileFor(item)?.keywords || []"
                  :key="keyword"
                  class="rounded-full border border-border/70 bg-background px-2 py-0.5 font-mono text-[14px] text-muted-foreground"
                >
                  {{ keyword }}
                </span>
                <span v-if="!(profileFor(item)?.keywords || []).length" class="text-[14px] text-muted-foreground">
                  -
                </span>
              </div>
            </TableCell>

            <TableCell>
              <p class="truncate text-[14px] font-semibold">
                {{ displayTitle(item) }}
              </p>
              <p class="mt-1 line-clamp-2 text-[14px] text-muted-foreground">
                {{ displaySummary(item) }}
              </p>
            </TableCell>

            <TableCell class="text-[14px] text-muted-foreground">
              {{ formatRouteCatalogDate(item.last_seen_at, locale, t('urlSearchManagementPage.table.noSyncDate')) }}
            </TableCell>

          </TableRow>
        </TableBody>
      </Table>

      <template #footer>
        <AdminPagination
          :page="pagination.page"
          :page-size="pagination.page_size"
          :total="pagination.total"
          :page-sizes="[20, 50, 100]"
          @update:page="updatePage"
          @update:page-size="updatePageSize"
        />
      </template>
    </AdminTablePanel>

    <Dialog v-model:open="editorOpen">
      <DialogContent class="max-h-[calc(100dvh-1rem)] overflow-y-auto sm:max-w-3xl">
        <DialogHeader>
          <DialogTitle>{{ t('urlManagementTitles.searchProfile') }}</DialogTitle>
          <DialogDescription class="mt-1 break-all font-mono text-[14px]">
            {{ editingRoute?.path || t('urlSearchManagementPage.editor.loadingUrl') }}
          </DialogDescription>
        </DialogHeader>

        <div v-if="editorLoading" class="py-12 text-center text-sm text-muted-foreground">
          {{ t('urlSearchManagementPage.editor.loadingConfiguration') }}
        </div>

        <form v-else class="space-y-4" @submit.prevent="save">
          <div class="grid gap-3 md:grid-cols-2">
            <label class="block space-y-1.5">
              <span class="text-[14px] font-bold">{{ t('urlSearchManagementPage.editor.enabled') }}</span>
              <div class="flex items-center gap-2">
                <Switch v-model="form.enabled" />
                <span class="text-[14px] text-muted-foreground">
                  {{ t('urlSearchManagementPage.editor.enabledDescription') }}
                </span>
              </div>
            </label>

            <label class="block space-y-1.5">
              <span class="text-[14px] font-bold">{{ t('urlSearchManagementPage.editor.weight') }}</span>
              <Input v-model="form.search_weight" type="number" min="0" step="1" />
            </label>
          </div>

          <label class="block space-y-1.5">
            <span class="text-[14px] font-bold">{{ t('urlSearchManagementPage.editor.displayTitle') }}</span>
            <Input v-model="form.display_title" autocomplete="off" :placeholder="t('urlSearchManagementPage.editor.defaultUrlTitle')" />
          </label>

          <label class="block space-y-1.5">
            <span class="text-[14px] font-bold">{{ t('urlSearchManagementPage.editor.displaySummary') }}</span>
            <Textarea
              v-model="form.display_summary"
              class="min-h-24"
              :placeholder="t('urlSearchManagementPage.editor.defaultUrlSummary')"
            />
          </label>

          <label class="block space-y-1.5">
            <span class="text-[14px] font-bold">{{ t('urlSearchManagementPage.editor.keywords') }}</span>
            <Textarea
              v-model="keywordsModel"
              class="min-h-32 font-mono text-[14px]"
              :placeholder="t('urlSearchManagementPage.editor.keywordsPlaceholder')"
            />
            <p class="text-[14px] text-muted-foreground">
              {{ t('urlSearchManagementPage.editor.keywordMatchingDescription') }}
            </p>
          </label>

          <DialogFooter>
            <Button type="button" variant="outline" :disabled="saving" @click="editorOpen = false">
              {{ t('urlSearchManagementPage.editor.cancel') }}
            </Button>
            <Button type="submit" :disabled="saving || !canEdit">
              <PencilLine class="size-4" />
              {{ saving ? t('common.saving') : t('urlSearchManagementPage.editor.save') }}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { PencilLine, RefreshCw } from '@lucide/vue'
import { toast } from 'vue-sonner'
import AdminPageHeader from '@/components/admin/AdminPageHeader.vue'
import AdminPagination from '@/components/admin/AdminPagination.vue'
import AdminStatsGrid from '@/components/admin/AdminStatsGrid.vue'
import AdminStatusBadge, { type AdminStatusTone } from '@/components/admin/AdminStatusBadge.vue'
import AdminTablePanel from '@/components/admin/AdminTablePanel.vue'
import SearchManagementFilterPanel from '@/components/admin/url-management/search-management/SearchManagementFilterPanel.vue'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Switch } from '@/components/ui/switch'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { Textarea } from '@/components/ui/textarea'
import { formatRouteCatalogDate } from '@/modules/url-management/routeCatalogPresentation'
import { useSupportedLanguages } from '@/composables/useSupportedLanguages'
import { useStorefrontRouteCatalog } from '@/composables/url-management/useStorefrontRouteCatalog'
import type { StorefrontRouteCatalogEntry } from '@/modules/url-management/routeCatalogTypes'
import {
  storefrontURLSearchProfilesApi,
  type StorefrontURLSearchProfile,
  type StorefrontURLSearchProfileStats,
} from '@/modules/url-management/searchProfiles'
import { useAuthStore } from '@/stores/auth'
import { useAdminI18n } from '@/i18n'

const { locale, t } = useAdminI18n()

const authStore = useAuthStore()
const canEdit = authStore.hasPermission('url:edit')
const supportedLanguages = useSupportedLanguages()
const {
  items,
  loading,
  pagination,
  refreshCatalogList,
  updatePage,
  updatePageSize,
  filters,
} = useStorefrontRouteCatalog(canEdit)

const profiles = ref<StorefrontURLSearchProfile[]>([])
const profilesLoading = ref(false)
const searchStats = ref<StorefrontURLSearchProfileStats>(emptySearchStats())
const editorOpen = ref(false)
const editorLoading = ref(false)
const saving = ref(false)
const editingRoute = ref<StorefrontRouteCatalogEntry | null>(null)
const editingRouteID = ref<number | null>(null)
const localeFilterOptions = computed(() => supportedLanguages.localeFilterOptions.value)

const form = reactive({
  enabled: true,
  search_weight: 0,
  display_title: '',
  display_summary: '',
})
const keywordsModel = ref('')

const profileMap = computed(() => new Map(profiles.value.map((profile) => [profile.route_entry_id, profile])))

function emptySearchStats(): StorefrontURLSearchProfileStats {
  return {
    total_routes: 0,
    public_indexed: 0,
    explicit_profiles: 0,
    explicit_enabled: 0,
    keyword_count: 0,
    unconfigured: 0,
  }
}

const profileFor = (entry: StorefrontRouteCatalogEntry) => profileMap.value.get(entry.id)

const parseKeywords = (value: string): string[] => (
  value
    .split(/[\n,，;；]/)
    .map((item) => item.trim())
    .filter(Boolean)
)

const stringifyKeywords = (keywords: string[] | undefined): string => {
  if (!Array.isArray(keywords) || keywords.length === 0) return ''
  return keywords.join('\n')
}

const isPublicSearchEntry = (entry: StorefrontRouteCatalogEntry): boolean => (
  entry.entry_status === 'active' &&
  !entry.is_alias &&
  entry.is_searchable &&
  entry.is_indexable
)

const searchStatusLabel = (entry: StorefrontRouteCatalogEntry): string => {
  const profile = profileFor(entry)
  if (!profile) return t('urlSearchManagementPage.table.unconfigured')
  return profile.enabled
    ? t('urlSearchManagementPage.table.configured')
    : t('urlSearchManagementPage.table.disabled')
}

const searchStatusTone = (entry: StorefrontRouteCatalogEntry): AdminStatusTone => {
  const profile = profileFor(entry)
  if (!profile) return 'gray'
  if (!profile.enabled) return 'amber'
  return isPublicSearchEntry(entry) ? 'green' : 'blue'
}

const searchConfigLabel = (entry: StorefrontRouteCatalogEntry): string => {
  const profile = profileFor(entry)
  const publicIndexLabel = isPublicSearchEntry(entry) && (profile?.enabled ?? true)
    ? t('urlSearchManagementPage.table.publicIndexed')
    : t('urlSearchManagementPage.table.notPublicIndexed')
  if (!profile) {
    return t('urlSearchManagementPage.table.defaultRuleSummary', {
      publicIndex: publicIndexLabel,
      weight: 0,
    })
  }
  return t('urlSearchManagementPage.table.explicitConfigurationSummary', {
    status: profile.enabled
      ? t('urlSearchManagementPage.table.enabled')
      : t('urlSearchManagementPage.table.disabled'),
    publicIndex: publicIndexLabel,
    weight: profile.search_weight,
  })
}

const sourceLabel = (value: string): string => {
  const source = String(value || '').toLowerCase()
  return source
    ? t(`urlSearchManagementFilter.sourceOptions.${source}`, {}, value)
    : '-'
}

const sourceTone = (value: string): AdminStatusTone => {
  switch (value) {
    case 'product':
      return 'blue'
    case 'blog':
      return 'amber'
    case 'alias':
      return 'gray'
    default:
      return 'green'
  }
}

const displayTitle = (entry: StorefrontRouteCatalogEntry): string => {
  const profile = profileFor(entry)
  return profile?.display_title || entry.title || t('urlSearchManagementPage.table.unnamedPage')
}

const displaySummary = (entry: StorefrontRouteCatalogEntry): string => {
  const profile = profileFor(entry)
  return profile?.display_summary || entry.summary || t('urlSearchManagementPage.table.noSummary')
}

let profilesRequestSequence = 0
let searchStatsRequestSequence = 0
let editorRequestSequence = 0

watch(editorOpen, (isOpen) => {
  if (isOpen) return
  editorRequestSequence += 1
  editorLoading.value = false
  editingRouteID.value = null
  editingRoute.value = null
})

const loadProfiles = async (): Promise<void> => {
  const requestSequence = ++profilesRequestSequence
  const localeSnapshot = filters.locale === 'all' ? undefined : filters.locale
  profilesLoading.value = true
  try {
    const nextProfiles = await storefrontURLSearchProfilesApi.list(localeSnapshot)
    if (requestSequence === profilesRequestSequence) profiles.value = nextProfiles
  } catch (error) {
    console.error('Failed to load storefront URL search profiles:', error)
    if (requestSequence === profilesRequestSequence) toast.error(t('urlSearchManagementPage.messages.profilesLoadFailed'))
  } finally {
    if (requestSequence === profilesRequestSequence) profilesLoading.value = false
  }
}

const loadSearchStats = async (): Promise<void> => {
  const requestSequence = ++searchStatsRequestSequence
  const localeSnapshot = filters.locale === 'all' ? undefined : filters.locale
  try {
    const nextStats = await storefrontURLSearchProfilesApi.stats(localeSnapshot)
    if (requestSequence === searchStatsRequestSequence) {
      searchStats.value = { ...emptySearchStats(), ...nextStats }
    }
  } catch (error) {
    console.error('Failed to load storefront URL search profile stats:', error)
    if (requestSequence === searchStatsRequestSequence) toast.error(t('urlSearchManagementPage.messages.statsLoadFailed'))
  }
}

const reloadAll = async (): Promise<void> => {
  await Promise.all([refreshCatalogList(), loadProfiles(), loadSearchStats()])
}

const applyFilters = async (): Promise<void> => {
  pagination.page = 1
  await Promise.all([refreshCatalogList(), loadProfiles(), loadSearchStats()])
}

const resetFilters = async (): Promise<void> => {
  const previousLocale = filters.locale
  const nextLocale = supportedLanguages.defaultLocale.value || 'all'
  filters.search = ''
  filters.locale = nextLocale
  filters.source_type = 'all'
  filters.searchable = 'all'
  filters.search_profile_status = 'all'
  filters.includeAliases = false
  pagination.page = 1
  await refreshCatalogList()
  if (previousLocale !== nextLocale) {
    await Promise.all([loadProfiles(), loadSearchStats()])
  }
}

const openEditor = async (entry: StorefrontRouteCatalogEntry): Promise<void> => {
  const requestSequence = ++editorRequestSequence
  editingRouteID.value = entry.id
  editingRoute.value = entry
  editorOpen.value = true
  editorLoading.value = true
  try {
    const profile = await storefrontURLSearchProfilesApi.get(entry.id)
    if (requestSequence !== editorRequestSequence) return
    editingRoute.value = profile.route_entry || entry
    form.enabled = profile.enabled ?? true
    form.search_weight = profile.search_weight ?? 0
    form.display_title = profile.display_title || ''
    form.display_summary = profile.display_summary || ''
    keywordsModel.value = stringifyKeywords(profile.keywords)
  } catch (error) {
    console.error('Failed to load URL search profile:', error)
    if (requestSequence === editorRequestSequence) {
      toast.error(t('urlSearchManagementPage.messages.profileLoadFailed'))
      editorOpen.value = false
    }
  } finally {
    if (requestSequence === editorRequestSequence) editorLoading.value = false
  }
}

const save = async (): Promise<void> => {
  if (!canEdit || saving.value || !editingRouteID.value) return
  saving.value = true
  try {
    await storefrontURLSearchProfilesApi.upsert(editingRouteID.value, {
      enabled: form.enabled,
      search_weight: Number(form.search_weight) || 0,
      display_title: form.display_title.trim(),
      display_summary: form.display_summary.trim(),
      keywords: parseKeywords(keywordsModel.value),
    })
    toast.success(t('urlSearchManagementPage.messages.profileSaved'))
    editorOpen.value = false
    await reloadAll()
  } catch (error) {
    console.error('Failed to save URL search profile:', error)
    toast.error(t('urlSearchManagementPage.messages.profileSaveFailed'))
  } finally {
    saving.value = false
  }
}

const statItems = computed(() => {
  return [
    { key: 'total', label: t('urlSearchManagementPage.stats.manageableUrls'), value: searchStats.value.total_routes, icon: RefreshCw, tone: 'blue' },
    { key: 'public-indexed', label: t('urlSearchManagementPage.stats.publicIndexed'), value: searchStats.value.public_indexed, icon: RefreshCw, tone: searchStats.value.public_indexed ? 'green' : 'gray' },
    { key: 'explicit-profiles', label: t('urlSearchManagementPage.stats.explicitProfiles'), value: searchStats.value.explicit_profiles, icon: PencilLine, tone: searchStats.value.explicit_profiles ? 'green' : 'gray' },
    { key: 'explicit-enabled', label: t('urlSearchManagementPage.stats.explicitlyEnabled'), value: searchStats.value.explicit_enabled, icon: RefreshCw, tone: searchStats.value.explicit_enabled ? 'green' : 'gray' },
    { key: 'keywords', label: t('urlSearchManagementPage.stats.keywords'), value: searchStats.value.keyword_count, icon: PencilLine, tone: searchStats.value.keyword_count ? 'amber' : 'gray' },
    { key: 'unconfigured', label: t('urlSearchManagementPage.stats.unconfigured'), value: searchStats.value.unconfigured, icon: RefreshCw, tone: searchStats.value.unconfigured ? 'amber' : 'gray' },
  ]
})

onMounted(() => {
  void (async () => {
    await supportedLanguages.fetchLanguages()
    if ((!filters.locale || filters.locale === 'all') && supportedLanguages.defaultLocale.value) {
      filters.locale = supportedLanguages.defaultLocale.value
    }
    await reloadAll()
  })()
})
</script>
