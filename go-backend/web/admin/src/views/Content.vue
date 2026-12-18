<template>
  <div class="space-y-4">
    <AdminPageHeader :title="t('contentManagement.title')" :description="t('contentManagement.description')">
      <template #actions>
        <Button v-if="hasPermission('content:create')" @click="showCreateDialog">
          <Plus class="size-4" />
          {{ t('contentManagement.addArticle') }}
        </Button>
      </template>
    </AdminPageHeader>

    <AdminStatsGrid :items="statItems" />

    <ContentFilterPanel
      :filters="filters"
      :status-filter-options="statusFilterOptions"
      :locale-filter-options="localeFilterOptions"
      @apply="applyFilters"
      @reset="resetFilters"
    />

    <section class="rounded-lg border bg-card p-4">
      <div class="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h2 class="text-sm font-semibold">{{ t('contentManagement.categories.title') }}</h2>
          <p class="mt-1 text-[14px] text-muted-foreground">{{ t('contentManagement.categories.description') }}</p>
        </div>
        <div class="flex flex-wrap items-end gap-2">
          <Input v-model="categoryDraft.name" class="w-44" :placeholder="t('contentManagement.categories.namePlaceholder')" />
          <Input v-model="categoryDraft.slug" class="w-44" :placeholder="t('contentManagement.categories.slugPlaceholder')" />
          <StorefrontLocaleSelect
            v-model="categoryDraft.locale"
            :language-options="languageOptions"
            class="w-44"
          />
          <Input v-model.number="categoryDraft.sort_order" class="w-24" type="number" :placeholder="t('contentManagement.categories.sortOrder')" />
          <Button :disabled="!categoryDraft.name.trim() || !categoryDraft.slug.trim()" @click="saveCategory">
            {{ editingCategoryId ? t('contentManagement.categories.save') : t('contentManagement.categories.add') }}
          </Button>
          <Button v-if="editingCategoryId" variant="outline" @click="resetCategoryDraft">{{ t('common.cancel') }}</Button>
        </div>
      </div>
      <div v-if="categories.length" class="mt-4 grid gap-2 sm:grid-cols-2 lg:grid-cols-3">
        <div v-for="category in categories" :key="category.id" class="flex items-center gap-2 rounded-md border px-3 py-2">
          <span class="min-w-0 flex-1 truncate text-sm font-medium">{{ category.name }}</span>
          <span class="text-[14px] text-muted-foreground">{{ localeName(category.locale) }} / {{ category.slug }}</span>
          <Button variant="ghost" size="sm" @click="editCategory(category)">{{ t('contentManagement.categories.edit') }}</Button>
          <Button variant="ghost" size="sm" class="text-destructive" @click="deleteCategory(category)">{{ t('contentManagement.categories.delete') }}</Button>
        </div>
      </div>
      <p v-else class="mt-4 text-sm text-muted-foreground">{{ t('contentManagement.categories.empty') }}</p>
    </section>

    <ContentTablePanel
      :loading="loading"
      :posts="posts"
      :selected-posts="selectedPosts"
      :pagination="pagination"
      :selection-state="selectionState"
      :can-edit="hasPermission('content:edit')"
      :can-delete="hasPermission('content:delete')"
      :get-status-name="getStatusName"
      :status-tone="statusTone"
      :locale-name="localeName"
      :format-date="formatDate"
      @batch-status="requestBatchStatus"
      @batch-delete="requestBatchDelete"
      @toggle-all-posts="toggleAllPosts"
      @toggle-post="togglePost"
      @edit="showEditDialog"
      @translations="showTranslationsDialog"
      @toggle-status="requestToggleStatus"
      @delete="requestDelete"
      @update-page="updatePage"
      @update-page-size="updatePageSize"
    />

    <ContentEditorDialog
      v-model:open="dialogVisible"
      :mode="dialogMode"
      :form="postForm"
      :errors="formErrors"
      :submitting="submitting"
      :language-options="languageOptions"
      :categories="categoryOptions"
      @submit="submitForm"
      @clear-error="clearFieldError"
    />

    <ContentTranslationsDialog
      v-model:open="translationsDialogVisible"
      :current-post="currentPost"
      :translations-loading="translationsLoading"
      :translations="translations"
      :locale-name="localeName"
      :status-tone="statusTone"
      :get-status-name="getStatusName"
      @edit="editTranslation"
    />

    <AdminConfirmDialog
      v-model:open="confirmation.open"
      :title="confirmation.title"
      :description="confirmation.description"
      :confirm-label="confirmation.confirmLabel"
      :cancel-label="t('common.cancel')"
      :destructive="confirmation.destructive"
      @confirm="executeConfirmedAction"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { toast } from 'vue-sonner'
import { Eye, FilePenLine, FileText, Plus, Send } from '@lucide/vue'
import AdminConfirmDialog from '@/components/admin/AdminConfirmDialog.vue'
import ContentEditorDialog from '@/components/admin/content/ContentEditorDialog.vue'
import ContentFilterPanel from '@/components/admin/content/ContentFilterPanel.vue'
import ContentTablePanel from '@/components/admin/content/ContentTablePanel.vue'
import ContentTranslationsDialog from '@/components/admin/content/ContentTranslationsDialog.vue'
import type {
  BlogCategory,
  ContentBadgeTone,
  ContentConfirmation,
  ContentDialogMode,
  ContentFilters,
  ContentFormErrors,
  ContentListResponse,
  ContentPagination,
  ContentPost,
  ContentPostForm,
  ContentPostId,
  ContentPostPayload,
  ContentSelectionState,
  ContentStats,
  ContentStatus,
  ContentTranslationsResponse
} from '@/modules/content/contentTypes'
import AdminPageHeader from '@/components/admin/AdminPageHeader.vue'
import AdminStatsGrid from '@/components/admin/AdminStatsGrid.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import StorefrontLocaleSelect from '@/components/admin/StorefrontLocaleSelect.vue'
import { useSupportedLanguages } from '@/composables/useSupportedLanguages'
import { normalizeLocaleCode } from '@/lib/languages'
import { useAuthStore } from '@/stores/auth'
import axios from '@/utils/axios'
import { useAdminI18n } from '@/i18n'

const authStore = useAuthStore()
const { locale, t } = useAdminI18n()
const loading = ref(false)
const posts = ref<ContentPost[]>([])
const categories = ref<BlogCategory[]>([])
const editingCategoryId = ref<number | null>(null)
const categoryDraft = reactive({
  name: '',
  slug: '',
  description: '',
  locale: 'en',
  sort_order: 0
})
const selectedPosts = ref<ContentPost[]>([])
const dialogVisible = ref(false)
const translationsDialogVisible = ref(false)
const translationsLoading = ref(false)
const dialogMode = ref<ContentDialogMode>('create')
const submitting = ref(false)
const currentPost = ref<ContentPost | null>(null)
const translations = ref<ContentPost[]>([])
const stats = ref<ContentStats>({})
const formErrors = reactive<ContentFormErrors>({})
const supportedLanguages = useSupportedLanguages()
const languageOptions = computed(() => supportedLanguages.enabledLanguages.value.map((language) => ({
  label: locale.value === 'en-US'
    ? language.name || language.code
    : language.native_name || language.name || language.code,
  value: language.code
})))
const resolveDefaultLocale = (): string => supportedLanguages.defaultLocale.value || ''

const filters = reactive<ContentFilters>({ search: '', status: 'all', locale: 'all' })
const pagination = reactive<ContentPagination>({ page: 1, pageSize: 20, total: 0 })
const localeFilterOptions = computed(() => [
  { label: t('contentManagement.filters.allLanguages'), value: 'all' },
  ...languageOptions.value
])
const postForm = reactive<ContentPostForm>({
  id: null,
  title: '',
  slug: '',
  content: '',
  excerpt: '',
  status: 'draft',
  locale: resolveDefaultLocale(),
  featured_image: '',
  tags: '',
  category_ids: [],
  translation_group_id: null
})
const confirmation = reactive<ContentConfirmation>({
  open: false,
  type: '',
  target: null,
  status: '',
  title: '',
  description: '',
  confirmLabel: '',
  destructive: false
})

const statusFilterOptions = computed(() => [
  { label: t('contentManagement.filters.allStatuses'), value: 'all' },
  { label: t('contentManagement.status.draft'), value: 'draft' },
  { label: t('contentManagement.status.published'), value: 'published' },
  { label: t('contentManagement.status.archived'), value: 'archived' }
])
const categoryOptions = computed(() => categories.value.filter((category) => category.locale === postForm.locale))

const statItems = computed(() => [
  { key: 'total', label: t('contentManagement.stats.totalArticles'), value: stats.value.total || 0, icon: FileText, tone: 'gray' },
  { key: 'published', label: t('contentManagement.status.published'), value: stats.value.published || 0, icon: Send, tone: 'green' },
  { key: 'draft', label: t('contentManagement.status.draft'), value: stats.value.draft || 0, icon: FilePenLine, tone: 'amber' },
  { key: 'views', label: t('contentManagement.stats.totalViews'), value: Number(stats.value.total_views || 0).toLocaleString(locale.value), icon: Eye, tone: 'blue' }
])
const selectionState = computed<ContentSelectionState>(() => {
  if (posts.value.length === 0 || selectedPosts.value.length === 0) return false
  return selectedPosts.value.length === posts.value.length ? true : 'indeterminate'
})

const statusTones: Record<string, ContentBadgeTone> = { draft: 'gray', published: 'green', archived: 'amber' }

const hasPermission = (permission: string): boolean => authStore.hasPermission(permission)
const getStatusName = (status?: string | null): string => {
  if (status === 'draft' || status === 'published' || status === 'archived') return t(`contentManagement.status.${status}`)
  return status || '-'
}
const statusTone = (status?: string | null): ContentBadgeTone => statusTones[status || ''] || 'gray'
const localeName = (code?: string | null): string => {
  const normalizedCode = normalizeLocaleCode(code)
  const language = supportedLanguages.enabledLanguages.value.find((item) => item.code === normalizedCode)
  if (!language) return code || '-'
  return locale.value === 'en-US'
    ? language.name || language.code
    : language.native_name || language.name || language.code
}
const formatDate = (dateString?: string | null): string => dateString
  ? new Date(dateString).toLocaleString(locale.value)
  : '-'

const contentStatuses: ContentStatus[] = ['draft', 'published', 'archived']
const normalizeContentStatus = (status?: string | null): ContentStatus => (
  contentStatuses.includes(status as ContentStatus) ? status as ContentStatus : 'draft'
)
const isContentPost = (target: ContentConfirmation['target']): target is ContentPost => (
  Boolean(target) && !Array.isArray(target)
)

const clearFormErrors = (): void => Object.keys(formErrors).forEach((key) => delete formErrors[key])
const clearFieldError = (field: string): void => { delete formErrors[field] }
const buildPostPayload = (): ContentPostPayload => ({
  title: postForm.title.trim(),
  slug: postForm.slug.trim(),
  content: postForm.content,
  excerpt: postForm.excerpt,
  status: postForm.status,
  locale: postForm.locale,
  featured_image: postForm.featured_image.trim(),
  tags: postForm.tags,
  category_ids: postForm.category_ids,
  translation_group_id: postForm.translation_group_id
})
const validateForm = (payload: ContentPostPayload): boolean => {
  clearFormErrors()
  if (!payload.title) formErrors.title = t('contentManagement.validation.titleRequired')
  if (!payload.slug) formErrors.slug = t('contentManagement.validation.slugRequired')
  if (!payload.locale) formErrors.locale = t('contentManagement.validation.languageRequired')
  if (Object.keys(formErrors).length > 0) {
    toast.error(t('contentManagement.validation.requiredFields'))
    return false
  }
  return true
}
const resetForm = (): void => {
  Object.assign(postForm, {
    id: null,
    title: '',
    slug: '',
    content: '',
    excerpt: '',
    status: 'draft',
    locale: resolveDefaultLocale(),
    featured_image: '',
    tags: '',
    category_ids: [],
    translation_group_id: null
  })
  clearFormErrors()
}

const buildFilterParams = (): Record<string, string> => ({
  ...(filters.search.trim() ? { search: filters.search.trim() } : {}),
  ...(filters.status !== 'all' ? { status: filters.status } : {}),
  ...(filters.locale !== 'all' ? { locale: filters.locale } : {})
})
const fetchStats = async (): Promise<void> => {
  try {
    const response = await axios.get<ContentStats>('/api/admin/content/posts/stats')
    stats.value = response.data || {}
  } catch (error) {
    console.error('Failed to fetch content stats:', error)
  }
}
const fetchCategories = async (): Promise<void> => {
  try {
    const response = await axios.get<{ categories?: BlogCategory[] }>('/api/admin/content/categories')
    categories.value = response.data.categories || []
  } catch (error) {
    console.error('Failed to fetch blog categories:', error)
  }
}
const fetchPosts = async (): Promise<void> => {
  loading.value = true
  try {
    const response = await axios.get<ContentListResponse>('/api/admin/content/posts', {
      params: { page: pagination.page, page_size: pagination.pageSize, ...buildFilterParams() }
    })
    posts.value = response.data.posts || []
    pagination.total = response.data.pagination?.total || 0
    selectedPosts.value = []
  } catch (error) {
    console.error('Failed to fetch posts:', error)
  } finally {
    loading.value = false
  }
}
const refreshContent = async (): Promise<void> => {
  await Promise.all([fetchPosts(), fetchStats(), fetchCategories()])
}
const applyFilters = (): void => {
  pagination.page = 1
  void fetchPosts()
}
const resetFilters = (): void => {
  Object.assign(filters, { search: '', status: 'all', locale: 'all' })
  pagination.page = 1
  void fetchPosts()
}
const updatePage = (page: number): void => {
  pagination.page = page
  void fetchPosts()
}
const updatePageSize = (pageSize: number): void => {
  pagination.pageSize = pageSize
  pagination.page = 1
  void fetchPosts()
}

const showCreateDialog = (): void => {
  dialogMode.value = 'create'
  resetForm()
  dialogVisible.value = true
}
const showEditDialog = (post: ContentPost): void => {
  dialogMode.value = 'edit'
  Object.assign(postForm, {
    id: post.id,
    title: post.title || '',
    slug: post.slug || '',
    content: post.content || '',
    excerpt: post.excerpt || '',
    status: normalizeContentStatus(post.status),
    locale: post.locale || resolveDefaultLocale(),
    featured_image: post.featured_image || '',
    tags: post.tags || '',
    category_ids: (post.categories || []).map((category) => category.id),
    translation_group_id: post.translation_group_id || null
  })
  clearFormErrors()
  dialogVisible.value = true
}
const submitForm = async (): Promise<void> => {
  const payload = buildPostPayload()
  if (!validateForm(payload)) return
  submitting.value = true
  try {
    if (dialogMode.value === 'create') {
      await axios.post('/api/admin/content/posts', payload)
      toast.success(t('contentManagement.messages.articleCreated'))
    } else if (postForm.id !== null) {
      await axios.put(`/api/admin/content/posts/${postForm.id}`, payload)
      toast.success(t('contentManagement.messages.articleUpdated'))
    }
    dialogVisible.value = false
    await refreshContent()
  } catch (error) {
    console.error('Failed to save post:', error)
  } finally {
    submitting.value = false
  }
}

const showTranslationsDialog = async (post: ContentPost): Promise<void> => {
  currentPost.value = post
  translations.value = []
  translationsDialogVisible.value = true
  translationsLoading.value = true
  try {
    const response = await axios.get<ContentTranslationsResponse>(`/api/admin/content/posts/${post.id}/translations`)
    if (!Array.isArray(response.data?.translations)) throw new Error('Missing translations array in response')
    translations.value = response.data.translations
  } catch (error) {
    console.error('Failed to fetch translations:', error)
    translationsDialogVisible.value = false
  } finally {
    translationsLoading.value = false
  }
}
const editTranslation = (translation: ContentPost): void => {
  translationsDialogVisible.value = false
  showEditDialog(translation)
}

const resetCategoryDraft = (): void => {
  editingCategoryId.value = null
  Object.assign(categoryDraft, {
    name: '',
    slug: '',
    description: '',
    locale: resolveDefaultLocale() || 'en',
    sort_order: 0
  })
}

const editCategory = (category: BlogCategory): void => {
  editingCategoryId.value = category.id
  Object.assign(categoryDraft, {
    name: category.name,
    slug: category.slug,
    description: category.description || '',
    locale: category.locale || resolveDefaultLocale() || 'en',
    sort_order: category.sort_order || 0
  })
}

const saveCategory = async (): Promise<void> => {
  const payload = {
    ...categoryDraft,
    name: categoryDraft.name.trim(),
    slug: categoryDraft.slug.trim()
  }
  try {
    if (editingCategoryId.value) {
      await axios.put(`/api/admin/content/categories/${editingCategoryId.value}`, payload)
      toast.success(t('contentManagement.messages.categoryUpdated'))
    } else {
      await axios.post('/api/admin/content/categories', payload)
      toast.success(t('contentManagement.messages.categoryCreated'))
    }
    resetCategoryDraft()
    await fetchCategories()
  } catch (error) {
    console.error('Failed to save blog category:', error)
  }
}

const deleteCategory = async (category: BlogCategory): Promise<void> => {
  if (!window.confirm(t('contentManagement.confirm.deleteCategory', { name: category.name }))) return
  try {
    await axios.delete(`/api/admin/content/categories/${category.id}`)
    toast.success(t('contentManagement.messages.categoryDeleted'))
    await fetchCategories()
  } catch (error) {
    console.error('Failed to delete blog category:', error)
  }
}

const isSelected = (postId: ContentPostId): boolean => selectedPosts.value.some((post) => post.id === postId)
const toggleAllPosts = (checked: ContentSelectionState): void => { selectedPosts.value = checked === true ? [...posts.value] : [] }
const togglePost = (post: ContentPost, checked: ContentSelectionState): void => {
  if (checked === true && !isSelected(post.id)) selectedPosts.value = [...selectedPosts.value, post]
  else if (checked !== true) selectedPosts.value = selectedPosts.value.filter((selected) => selected.id !== post.id)
}
const setConfirmation = (values: Partial<ContentConfirmation>): void => {
  Object.assign(confirmation, {
    open: true,
    type: '',
    target: null,
    status: '',
    confirmLabel: t('contentManagement.confirm.confirm'),
    destructive: false,
    ...values
  })
}
const requestToggleStatus = (post: ContentPost): void => {
  const status = post.status === 'published' ? 'draft' : 'published'
  const isPublished = status === 'published'
  setConfirmation({
    type: 'status', target: post, status,
    title: t(isPublished ? 'contentManagement.confirm.publishArticleTitle' : 'contentManagement.confirm.draftArticleTitle'),
    description: t(isPublished ? 'contentManagement.confirm.publishArticleDescription' : 'contentManagement.confirm.draftArticleDescription', { title: post.title }),
    confirmLabel: t(isPublished ? 'contentManagement.confirm.publish' : 'contentManagement.confirm.convertToDraft')
  })
}
const requestDelete = (post: ContentPost): void => setConfirmation({
  type: 'delete', target: post,
  title: t('contentManagement.confirm.deleteArticleTitle'),
  description: t('contentManagement.confirm.deleteArticleDescription', { title: post.title }),
  confirmLabel: t('contentManagement.confirm.delete'), destructive: true
})
const requestBatchStatus = (status: ContentStatus): void => {
  const isPublished = status === 'published'
  const count = selectedPosts.value.length
  setConfirmation({
    type: 'batch-status', target: [...selectedPosts.value], status,
    title: t(isPublished ? 'contentManagement.confirm.publishArticlesTitle' : 'contentManagement.confirm.draftArticlesTitle'),
    description: t(isPublished ? 'contentManagement.confirm.publishArticlesDescription' : 'contentManagement.confirm.draftArticlesDescription', { count }),
    confirmLabel: t(isPublished ? 'contentManagement.confirm.publishSelected' : 'contentManagement.confirm.draftSelected', { count })
  })
}
const requestBatchDelete = (): void => {
  const count = selectedPosts.value.length
  setConfirmation({
    type: 'batch-delete', target: [...selectedPosts.value],
    title: t('contentManagement.confirm.deleteArticlesTitle'),
    description: t('contentManagement.confirm.deleteArticlesDescription', { count }),
    confirmLabel: t('contentManagement.confirm.deleteSelected', { count }), destructive: true
  })
}
const executeConfirmedAction = async (): Promise<void> => {
  const { type, target, status } = confirmation
  confirmation.open = false
  try {
    if (type === 'status' && isContentPost(target)) {
      await axios.patch(`/api/admin/content/posts/${target.id}/status`, { status })
      toast.success(t(status === 'published' ? 'contentManagement.messages.articlePublished' : 'contentManagement.messages.articleDrafted'))
    } else if (type === 'delete' && isContentPost(target)) {
      await axios.delete(`/api/admin/content/posts/${target.id}`)
      toast.success(t('contentManagement.messages.articleDeleted'))
    } else if (type === 'batch-status' && Array.isArray(target)) {
      await axios.post('/api/admin/content/posts/batch-status', { post_ids: target.map((post) => post.id), status })
      toast.success(t(status === 'published' ? 'contentManagement.messages.articlesPublished' : 'contentManagement.messages.articlesDrafted', { count: Array.isArray(target) ? target.length : 0 }))
    } else if (type === 'batch-delete' && Array.isArray(target)) {
      await axios.post('/api/admin/content/posts/batch-delete', { post_ids: target.map((post) => post.id) })
      toast.success(t('contentManagement.messages.articlesDeleted', { count: Array.isArray(target) ? target.length : 0 }))
    }
    await refreshContent()
  } catch (error) {
    console.error('Failed to update posts:', error)
  }
}

onMounted(() => {
  void Promise.all([supportedLanguages.fetchLanguages(), fetchStats(), fetchPosts(), fetchCategories()])
})
</script>

