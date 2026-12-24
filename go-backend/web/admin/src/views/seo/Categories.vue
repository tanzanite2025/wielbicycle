<template>
  <div class="space-y-4">
    <AdminPageHeader title="SEO / 分类" description="管理商品分类页的搜索标题、描述与导语">
      <template #actions>
        <Button variant="outline" as-child><a :href="storefrontHref('/shop')" target="_blank" rel="noreferrer"><ExternalLink class="size-4" />打开商城</a></Button>
        <Button variant="outline" :disabled="loading" @click="loadCategoryPage()"><RefreshCw class="size-4" :class="{ 'animate-spin': loading }" />刷新</Button>
      </template>
    </AdminPageHeader>

    <div class="grid items-start gap-4 md:grid-cols-[12rem_minmax(0,1fr)]">
      <aside aria-label="内容语言" class="min-w-0 rounded-2xl border bg-card p-3">
        <h2 class="mb-2 px-1 text-sm font-semibold">内容语言</h2>
        <div class="md:hidden"><StorefrontLocaleSelect v-model="selectedLocale" :language-options="languageOptions" /></div>
        <nav aria-label="分类内容语言" class="hidden max-h-[72dvh] space-y-1 overflow-y-auto md:block">
          <button v-for="language in languageOptions" :key="language.value" type="button"
            :aria-pressed="selectedLocale === language.value" @click="selectedLocale = language.value"
            class="flex w-full items-center justify-between gap-1 rounded-lg px-3 py-2 text-left text-sm hover:bg-muted focus-visible:ring-2 focus-visible:ring-ring"
            :class="{ 'bg-muted font-bold': selectedLocale === language.value }">
            {{ language.label }}<Check v-if="selectedLocale === language.value" class="size-4 shrink-0" />
          </button>
        </nav>
      </aside>

      <div class="min-w-0 space-y-4">
        <section aria-label="分类选择" class="space-y-3 rounded-2xl border bg-card p-4">
          <div class="grid items-end gap-3 lg:grid-cols-2">
            <AdminFormField label="选择分类" for-id="category-seo-selection">
              <Select :model-value="selectedCategory ? String(selectedCategory.id) : ''" :disabled="loading || !items.length" @update:model-value="selectCategoryById">
                <SelectTrigger id="category-seo-selection" class="min-w-0"><SelectValue placeholder="选择分类" class="truncate" /></SelectTrigger>
                <SelectContent><SelectItem v-for="item in items" :key="item.id" :value="String(item.id)">{{ item.title }} · ID {{ item.id }}</SelectItem></SelectContent>
              </Select>
            </AdminFormField>
            <form class="flex min-w-0 items-center gap-2" role="search" @submit.prevent="searchCategories">
              <Input v-model="searchInput" aria-label="搜索分类名称或 slug" placeholder="搜索分类名称或 slug" />
              <Button type="submit" variant="outline"><Search class="size-4" />查询</Button>
            </form>
          </div>
          <AdminPagination v-if="!loading && (pagination.total_pages > 1 || pagination.page_size !== 20)" compact
            :page="pagination.page" :page-size="pagination.page_size" :total="pagination.total"
            @update:page="changeCategoryPage" @update:page-size="changeCategoryPageSize" />
        </section>
        <CategorySEOInlineDetailsEditor v-if="selectedCategory" :key="selectedCategory.id + ':' + selectedLocale"
          :category="selectedCategory" :language-label="selectedLanguageLabel" :hierarchy-label="selectedHierarchyLabel"
          :fields="selectedFields" :unsaved-locale-count="unsavedLocaleCount" :saving="saving" :can-edit="canEdit"
          :translation-target-count="translationTargets.length" @preview-translations="openCategoryTranslationPreview"
          @edit="editSelectedCategoryField" @save="saveCategoryDetails" />
        <div v-else class="rounded-2xl border bg-card p-6 text-sm text-muted-foreground" role="status">
          <span v-if="loading">正在加载分类…</span>
          <span v-else-if="loadFailed">分类加载失败，请点击「刷新」重试。</span>
          <span v-else-if="items.length">请从当前结果中选择分类。</span>
          <span v-else>{{ appliedSearch ? '没有找到匹配的分类。' : '暂无分类。' }}</span>
        </div>
      </div>
    </div>
    <SEOMetadataTranslationPreviewDialog v-if="translationPreview" title="分类 SEO 翻译预览"
      :draft-label="translationPreview.label" :source="translationPreview.source" :target-languages="translationTargets"
      @confirm="fillCategoryDraftsFromPreview" @close="translationPreview = null" />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { toast } from 'vue-sonner'
import { Check, ExternalLink, RefreshCw, Search } from '@lucide/vue'
import AdminFormField from '@/components/admin/AdminFormField.vue'
import AdminPageHeader from '@/components/admin/AdminPageHeader.vue'
import AdminPagination from '@/components/admin/AdminPagination.vue'
import StorefrontLocaleSelect from '@/components/admin/StorefrontLocaleSelect.vue'
import CategorySEOInlineDetailsEditor from '@/components/admin/seo/CategorySEOInlineDetailsEditor.vue'
import SEOMetadataTranslationPreviewDialog from '@/components/admin/seo/SEOMetadataTranslationPreviewDialog.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { useSupportedLanguages } from '@/composables/useSupportedLanguages'
import { useAdminI18n } from '@/i18n'
import { buildLocalizedStorefrontLanguageOptions } from '@/lib/languages'
import { seoCategoriesApi } from '@/modules/seo/resources'
import { buildCategoryPath, storefrontHref } from '@/modules/seo/routes'
import { useCategorySEODraftsByCategoryAndLocale } from '@/modules/seo/useCategorySEODraftsByCategoryAndLocale'
import type { SEOMetadataTranslationRow, SEOCategoryResource, SEOResourceItem, SEOResourcePagination, SEOSettings } from '@/modules/seo/types'
import { useAuthStore } from '@/stores/auth'

const authStore = useAuthStore()
const canEdit = computed(() => authStore.hasPermission('seo:edit'))
const { enabledLanguages, defaultLocale, fetchLanguages } = useSupportedLanguages()
const { locale: adminLocale } = useAdminI18n()
const languageOptions = computed(() => buildLocalizedStorefrontLanguageOptions(enabledLanguages.value, adminLocale.value))
const selectedLocale = ref(defaultLocale.value)
const selectedLanguageLabel = computed(() => languageOptions.value.find(option => option.value === selectedLocale.value)?.label || selectedLocale.value)
const items = ref<SEOResourceItem[]>([])
const selectedCategoryId = ref('')
const selectedCategory = computed(() => items.value.find(item => String(item.id) === selectedCategoryId.value && item.locale === selectedLocale.value))
const selectedHierarchyLabel = computed(() => {
  const parentId = selectedCategory.value?.parentId
  if (parentId === undefined) return ''
  if (parentId === null) return '顶级分类'
  const parent = items.value.find(item => String(item.id) === String(parentId))
  return parent ? '上级：' + parent.title + '（ID ' + parentId + '）' : '上级 ID ' + parentId
})
const searchInput = ref('')
const appliedSearch = ref('')
const loading = ref(false)
const loadFailed = ref(false)
const pagination = reactive<SEOResourcePagination>({ page: 1, page_size: 20, total: 0, total_pages: 0 })
let latestListRequest = 0
const { selectedFields, unsavedLocaleCount, saving, editSelectedCategoryField, applyConfirmedCategoryTranslations, saveSelectedCategoryChanges } =
  useCategorySEODraftsByCategoryAndLocale(selectedCategory, seoCategoriesApi.saveCategoryLocales)

const translationTargets = computed(() => languageOptions.value.filter(language => language.value !== 'zh_cn'))
const translationPreview = ref<{ categoryId: SEOResourceItem['id']; label: string; source: SEOSettings } | null>(null)

function openCategoryTranslationPreview() {
  const category = selectedCategory.value
  const { meta_title, meta_description } = selectedFields.value
  if (!canEdit.value || saving.value || category?.locale !== 'zh_cn' || !(meta_title.trim() || meta_description.trim())) return
  translationPreview.value = { categoryId: category.id, label: category.title + ' · ID ' + category.id, source: { meta_title, meta_description } }
}

watch([selectedCategoryId, selectedLocale, canEdit], () => { translationPreview.value = null }, { flush: 'sync' })

function fillCategoryDraftsFromPreview(rows: SEOMetadataTranslationRow[]) {
  const preview = translationPreview.value
  if (!canEdit.value || !preview || !applyConfirmedCategoryTranslations(preview.categoryId, rows)) return
  translationPreview.value = null
  toast.success(`已将 ${rows.length} 种语言填入${preview.label}的草稿`)
}

function normalizeCategory(category: SEOCategoryResource): SEOResourceItem {
  const routePath = buildCategoryPath(category)
  return {
    id: category.id, parentId: category.parent_id, title: category.name?.trim() || '(未命名分类)',
    routePath, href: routePath ? storefrontHref(routePath) : '', locale: category.locale || undefined,
    localeLabel: languageOptions.value.find(option => option.value === category.locale)?.label ?? '',
    status: category.status || 'inactive', metaTitle: category.meta_title || '', metaDescription: category.meta_description || '', intro: category.intro || '',
  }
}

async function loadCategoryPage() {
  const requestNumber = ++latestListRequest
  const locale = selectedLocale.value
  items.value = []
  loading.value = true
  loadFailed.value = false
  try {
    const response = await seoCategoriesApi.list({ page: pagination.page, page_size: pagination.page_size, locale, search: appliedSearch.value || undefined })
    if (requestNumber !== latestListRequest) return
    if (response.items.some(item => item.locale !== locale)) throw new Error('分类响应与选中的语言不一致')
    const lastPage = Math.max(1, response.pagination.total_pages)
    if (pagination.page > lastPage) {
      pagination.page = lastPage
      await loadCategoryPage()
      return
    }
    items.value = response.items.map(normalizeCategory)
    Object.assign(pagination, response.pagination)
    if (!selectedCategoryId.value && items.value[0]) selectedCategoryId.value = String(items.value[0].id)
  } catch (error) {
    if (requestNumber !== latestListRequest) return
    loadFailed.value = true
    pagination.total = pagination.total_pages = 0
    console.error('Failed to load category SEO resources:', error)
  } finally {
    if (requestNumber === latestListRequest) loading.value = false
  }
}

function selectCategoryById(value: unknown) {
  if (items.value.some(item => String(item.id) === value)) selectedCategoryId.value = String(value)
}

function changeCategoryPage(page: number) {
  selectedCategoryId.value = ''
  pagination.page = page
  void loadCategoryPage()
}

function searchCategories() {
  appliedSearch.value = searchInput.value.trim()
  changeCategoryPage(1)
}

function changeCategoryPageSize(pageSize: number) {
  pagination.page_size = pageSize
  changeCategoryPage(1)
}

async function saveCategoryDetails() {
  if (!canEdit.value || !selectedCategory.value) return
  const label = selectedCategory.value.title + ' · ID ' + selectedCategory.value.id
  const count = unsavedLocaleCount.value
  try {
    if (await saveSelectedCategoryChanges()) {
      toast.success(`${label} 已保存 ${count} 种语言`)
      await loadCategoryPage()
    }
  } catch {
    toast.error(label + ' 保存失败，草稿已保留')
  }
}

watch(selectedLocale, () => { void loadCategoryPage() }, { immediate: true, flush: 'sync' })
onMounted(fetchLanguages)
</script>
