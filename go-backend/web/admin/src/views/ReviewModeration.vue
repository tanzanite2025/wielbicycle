<template>
  <div class="flex h-full min-h-0 flex-col gap-4 overflow-hidden">
    <AdminPageHeader
      class="shrink-0"
      :title="t('nav.content-reviews')"
      :description="t('reviewModeration.description')"
    >
      <template #actions>
        <Button variant="outline" size="sm" :disabled="loading" @click="fetchReviews">
          <RefreshCw :class="['size-3.5', loading && 'animate-spin']" />
          {{ t('common.refresh') }}
        </Button>
      </template>
    </AdminPageHeader>

    <AdminFilterPanel class="shrink-0">
      <form class="grid grid-cols-1 gap-3 md:grid-cols-[180px_minmax(0,1fr)_auto]" @submit.prevent="applyFilters">
        <label class="block space-y-1">
          <span class="block text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">{{ t('reviewModeration.statusLabel') }}</span>
          <select v-model="status" class="h-9 w-full rounded-md border border-dashed border-border bg-background px-3 text-sm">
            <option v-for="option in statusOptions" :key="option" :value="option">{{ statusLabel(option) }}</option>
          </select>
        </label>
        <label class="block space-y-1">
          <span class="block text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">{{ t('reviewModeration.filters.search') }}</span>
          <Input v-model="searchInput" :placeholder="t('reviewModeration.filters.searchPlaceholder')" />
        </label>
        <div class="flex items-end gap-2">
          <Button type="submit" class="h-9 px-3 text-[14px] font-black uppercase tracking-wider" :disabled="loading">
            <Search class="size-3.5" />
            {{ t('reviewModeration.filters.search') }}
          </Button>
          <Button type="button" variant="outline" class="h-9 px-3 text-[14px] font-black uppercase tracking-wider" @click="resetFilters">
            {{ t('reviewModeration.filters.reset') }}
          </Button>
        </div>
      </form>
    </AdminFilterPanel>

    <section class="grid min-h-0 flex-1 grid-cols-1 gap-3 overflow-hidden xl:grid-cols-[minmax(0,1fr)_380px]">
      <AdminTablePanel :loading="loading" scroll-body>
        <Table class="min-w-[860px]">
          <TableHeader>
            <TableRow>
              <TableHead class="w-20">{{ t('reviewModeration.table.id') }}</TableHead>
              <TableHead class="w-28">{{ t('reviewModeration.table.rating') }}</TableHead>
              <TableHead class="w-48">{{ t('reviewModeration.product') }}</TableHead>
              <TableHead class="w-36">{{ t('reviewModeration.user') }}</TableHead>
              <TableHead>{{ t('reviewModeration.table.review') }}</TableHead>
              <TableHead class="w-28">{{ t('reviewModeration.statusLabel') }}</TableHead>
              <TableHead class="w-40">{{ t('reviewModeration.table.submittedAt') }}</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-if="!loading && reviews.length === 0">
              <TableCell colspan="7" class="h-40 text-center text-sm text-muted-foreground">
                {{ t('reviewModeration.table.empty') }}
              </TableCell>
            </TableRow>
            <TableRow
              v-for="item in reviews"
              :key="item.id"
              class="cursor-pointer"
              :class="selected?.id === item.id ? 'bg-primary/5' : ''"
              @click="selectReview(item)"
            >
              <TableCell class="font-mono text-[14px]">#{{ item.id }}</TableCell>
              <TableCell>
                <div class="flex items-center gap-0.5 text-amber-500" role="img" :aria-label="t('reviewModeration.ratingOutOfFive', { rating: item.rating })">
                  <Star
                    v-for="star in 5"
                    :key="star"
                    :class="['size-3', star <= item.rating ? 'fill-current' : 'text-muted-foreground/30']"
                    aria-hidden="true"
                  />
                </div>
              </TableCell>
              <TableCell>
                <p class="truncate text-[14px] font-semibold">{{ item.product?.name || t('reviewModeration.productDeleted') }}</p>
                <p class="font-mono text-[14px] text-muted-foreground">{{ item.product?.sku || '-' }}</p>
              </TableCell>
              <TableCell>
                <p class="truncate text-[14px] font-semibold">{{ item.user?.display_name || t('reviewModeration.unknownUser') }}</p>
                <p class="truncate text-[14px] text-muted-foreground">{{ item.user?.email || '-' }}</p>
              </TableCell>
              <TableCell>
                <p class="truncate text-[14px] font-semibold">{{ item.title || t('reviewModeration.noTitle') }}</p>
                <p class="max-w-[300px] truncate text-[14px] text-muted-foreground">{{ item.content || t('reviewModeration.noContent') }}</p>
              </TableCell>
              <TableCell>
                <Badge :variant="statusBadgeVariant(item.status)">
                  {{ statusLabel(item.status) }}
                </Badge>
              </TableCell>
              <TableCell class="text-[14px] text-muted-foreground">
                {{ formatDate(item.created_at) }}
              </TableCell>
            </TableRow>
          </TableBody>
        </Table>

        <template #footer>
          <AdminPagination
            :page="pagination.page"
            :page-size="pagination.page_size"
            :total="pagination.total"
            :page-sizes="[10, 20, 50]"
            @update:page="updatePage"
            @update:page-size="updatePageSize"
          />
        </template>
      </AdminTablePanel>

      <aside class="min-h-0 overflow-auto rounded-[24px] border border-dashed border-border/80 bg-card p-4">
        <div v-if="selected" class="space-y-5">
          <div class="flex items-start justify-between gap-3">
            <div class="min-w-0">
              <p class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">{{ t('reviewModeration.details.reviewReference', { id: selected.id }) }}</p>
              <h2 class="mt-1 truncate text-base font-black">{{ selected.title || t('reviewModeration.noTitle') }}</h2>
            </div>
            <Badge :variant="statusBadgeVariant(selected.status)">
              {{ statusLabel(selected.status) }}
            </Badge>
          </div>

          <div class="grid grid-cols-2 gap-2 text-[14px]">
            <div class="rounded-xl bg-muted/40 p-3">
              <p class="font-black uppercase text-muted-foreground">{{ t('reviewModeration.product') }}</p>
              <p class="mt-1 truncate">{{ selected.product?.name || t('reviewModeration.productDeleted') }}</p>
              <p class="font-mono text-[14px] text-muted-foreground">{{ selected.product?.sku || '-' }}</p>
            </div>
            <div class="rounded-xl bg-muted/40 p-3">
              <p class="font-black uppercase text-muted-foreground">{{ t('reviewModeration.user') }}</p>
              <p class="mt-1 truncate">{{ selected.user?.display_name || t('reviewModeration.unknownUser') }}</p>
              <p class="truncate text-[14px] text-muted-foreground">{{ selected.user?.email || '-' }}</p>
            </div>
          </div>

          <div class="flex items-center gap-1 text-amber-500" role="img" :aria-label="t('reviewModeration.ratingOutOfFive', { rating: selected.rating })">
            <Star
              v-for="star in 5"
              :key="star"
              :class="['size-4', star <= selected.rating ? 'fill-current' : 'text-muted-foreground/30']"
              aria-hidden="true"
            />
            <span class="ml-1 text-[14px] font-semibold text-foreground">{{ selected.rating }}/5</span>
          </div>

          <div class="space-y-2 text-sm">
            <p class="whitespace-pre-wrap leading-6">{{ selected.content || t('reviewModeration.noContent') }}</p>
            <div v-if="selected.pros" class="border-l-2 border-emerald-500/50 pl-3 text-[14px] text-muted-foreground">
              {{ t('reviewModeration.details.pros', { text: selected.pros }) }}
            </div>
            <div v-if="selected.cons" class="border-l-2 border-rose-500/50 pl-3 text-[14px] text-muted-foreground">
              {{ t('reviewModeration.details.cons', { text: selected.cons }) }}
            </div>
          </div>

          <div v-if="selected.images.length" class="grid grid-cols-3 gap-2">
            <img
              v-for="(image, index) in selected.images"
              :key="`${selected.id}-${index}`"
              :src="image"
              :alt="t('reviewModeration.details.imageAlt', { id: selected.id, number: index + 1 })"
              class="aspect-square rounded-md border object-cover"
              loading="lazy"
            />
          </div>

          <div class="border-y border-dashed py-3 text-[14px] text-muted-foreground">
            <p>{{ t('reviewModeration.details.submittedAt', { date: formatDate(selected.created_at) }) }}</p>
            <p v-if="selected.moderated_at">{{ t('reviewModeration.details.moderatedAt', { date: formatDate(selected.moderated_at) }) }}</p>
            <p v-if="selected.moderation_reason" class="mt-1 text-rose-600">
              {{ t('reviewModeration.details.moderationNote', { note: selected.moderation_reason }) }}
            </p>
          </div>

          <div v-if="canModerate" class="space-y-2">
            <label for="review-moderation-reason" class="text-[14px] font-semibold">{{ t('reviewModeration.details.moderationNoteLabel') }}</label>
            <Textarea
              id="review-moderation-reason"
              v-model="moderationReason"
              class="min-h-24 resize-y"
              maxlength="1000"
              :placeholder="t('reviewModeration.details.moderationNotePlaceholder')"
            />
            <div class="flex flex-wrap gap-2">
              <Button
                v-if="selected.status === 'pending'"
                :disabled="submitting"
                @click="updateSelectedStatus('approved')"
              >
                <CircleCheck class="size-4" />
                {{ t('reviewModeration.actions.approve') }}
              </Button>
              <Button
                v-if="selected.status === 'pending'"
                variant="outline"
                :disabled="submitting"
                @click="updateSelectedStatus('rejected')"
              >
                <XCircle class="size-4" />
                {{ t('reviewModeration.actions.reject') }}
              </Button>
              <Button
                v-if="selected.status !== 'pending'"
                variant="outline"
                :disabled="submitting"
                @click="updateSelectedStatus('pending')"
              >
                <RotateCcw class="size-4" />
                {{ t('reviewModeration.actions.returnToPending') }}
              </Button>
            </div>
          </div>
        </div>
        <div v-else class="flex h-full min-h-64 items-center justify-center text-center text-sm text-muted-foreground">
          {{ t('reviewModeration.details.selectReview') }}
        </div>
      </aside>
    </section>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { CircleCheck, RefreshCw, RotateCcw, Search, Star, XCircle } from '@lucide/vue'
import { isAxiosError } from 'axios'
import { toast } from 'vue-sonner'
import reviewApi, { type AdminReview, type ReviewStatus, type ReviewStatusFilter } from '@/api/review'
import AdminFilterPanel from '@/components/admin/AdminFilterPanel.vue'
import AdminPageHeader from '@/components/admin/AdminPageHeader.vue'
import AdminPagination from '@/components/admin/AdminPagination.vue'
import AdminTablePanel from '@/components/admin/AdminTablePanel.vue'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { useAdminI18n } from '@/i18n'
import { useAuthStore } from '@/stores/auth'

const { locale, t } = useAdminI18n()
const authStore = useAuthStore()
const reviews = ref<AdminReview[]>([])
const selected = ref<AdminReview | null>(null)
const status = ref<ReviewStatusFilter>('pending')
const searchInput = ref('')
const search = ref('')
const loading = ref(false)
const submitting = ref(false)
const moderationReason = ref('')
const pagination = reactive({
  page: 1,
  page_size: 20,
  total: 0,
  total_pages: 0,
})

const statusOptions: readonly ReviewStatusFilter[] = ['pending', 'approved', 'rejected', 'all']
const canModerate = computed(() => authStore.hasPermission('review:moderate'))

const reviewRequestErrorMessage = (error: unknown, fallback: 'loadFailed' | 'updateFailed'): string => {
  const response = isAxiosError<{ error?: string }>(error) ? error.response : undefined
  if (response?.status === 403) return t('reviewModeration.errors.forbidden')
  if (fallback === 'updateFailed') {
    if (response?.status === 404) return t('reviewModeration.errors.notFound')
    if (response?.status === 409) return t('reviewModeration.errors.statusConflict')
    if (response?.data?.error === 'moderation reason is required when rejecting a review') {
      return t('reviewModeration.errors.rejectionNoteRequired')
    }
  }
  return t(`reviewModeration.errors.${fallback}`)
}

const fetchReviews = async (): Promise<void> => {
  loading.value = true
  try {
    const result = await reviewApi.list({
      status: status.value,
      search: search.value || undefined,
      page: pagination.page,
      page_size: pagination.page_size,
    })
    reviews.value = result.data
    Object.assign(pagination, result.pagination)
    if (selected.value) {
      selected.value = reviews.value.find((item) => item.id === selected.value?.id) || null
    }
  } catch (error) {
    console.error('Failed to load reviews:', error)
    reviews.value = []
    toast.error(reviewRequestErrorMessage(error, 'loadFailed'))
  } finally {
    loading.value = false
  }
}

const applyFilters = (): void => {
  search.value = searchInput.value.trim()
  pagination.page = 1
  void fetchReviews()
}

const resetFilters = (): void => {
  status.value = 'pending'
  searchInput.value = ''
  search.value = ''
  pagination.page = 1
  void fetchReviews()
}

const selectReview = (item: AdminReview): void => {
  selected.value = item
  moderationReason.value = item.moderation_reason || ''
}

const updateSelectedStatus = async (nextStatus: ReviewStatus): Promise<void> => {
  if (!selected.value || submitting.value) return
  if (nextStatus === 'rejected' && !moderationReason.value.trim()) {
    toast.error(t('reviewModeration.errors.rejectionNoteRequired'))
    return
  }
  submitting.value = true
  try {
    const updated = await reviewApi.updateStatus(
      selected.value.id,
      nextStatus,
      moderationReason.value.trim(),
    )
    selected.value = updated
    moderationReason.value = updated.moderation_reason || ''
    toast.success(t(`reviewModeration.messages.${nextStatus}`))
    await fetchReviews()
  } catch (error) {
    toast.error(reviewRequestErrorMessage(error, 'updateFailed'))
  } finally {
    submitting.value = false
  }
}

const updatePage = (page: number): void => {
  pagination.page = page
}

const updatePageSize = (pageSize: number): void => {
  pagination.page = 1
  pagination.page_size = pageSize
}

const formatDate = (value?: string | null): string => {
  if (!value) return '-'
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? '-' : date.toLocaleString(locale.value)
}

const statusLabel = (value: ReviewStatusFilter): string =>
  t(`reviewModeration.status.${value}`, {}, value)

const statusBadgeVariant = (value: ReviewStatus): 'default' | 'secondary' | 'destructive' =>
  value === 'approved' ? 'default' : value === 'rejected' ? 'destructive' : 'secondary'

watch([status, () => pagination.page, () => pagination.page_size], () => {
  void fetchReviews()
})

onMounted(() => {
  void fetchReviews()
})
</script>
