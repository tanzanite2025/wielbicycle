<template>
  <div class="flex h-full min-h-0 flex-col gap-4 overflow-hidden">
    <AdminPageHeader
      class="shrink-0"
      :title="t('nav.image-display-buyer-showcase-moderation')"
      :description="t('showcaseModeration.description')"
    >
      <template #actions>
        <Button variant="outline" size="sm" :disabled="loading" @click="fetchItems">
          <RefreshCw :class="['size-3.5', loading && 'animate-spin']" />
          {{ t('common.refresh') }}
        </Button>
      </template>
    </AdminPageHeader>

    <div class="flex shrink-0 flex-wrap items-center justify-between gap-3 border-y py-3">
      <div class="flex flex-wrap items-center gap-2">
        <Button
          v-for="option in statusOptions"
          :key="option"
          size="sm"
          :variant="status === option ? 'default' : 'outline'"
          :aria-pressed="status === option"
          @click="setStatus(option)"
        >
          {{ statusLabel(option) }}
        </Button>
      </div>
      <span class="text-[14px] text-muted-foreground">
        {{ t('common.paginationTotal', { count: pagination.total }) }}
      </span>
    </div>

    <AdminTablePanel class="min-h-0 flex-1" :loading="loading" :batch-visible="false" scroll-body>
      <Table class="min-w-[1080px]">
        <TableHeader>
          <TableRow>
            <TableHead class="w-20">{{ t('showcaseModeration.table.id') }}</TableHead>
            <TableHead class="w-24">{{ t('showcaseModeration.table.images') }}</TableHead>
            <TableHead class="w-32">{{ t('showcaseModeration.table.submitter') }}</TableHead>
            <TableHead class="w-56">{{ t('showcaseModeration.table.location') }}</TableHead>
            <TableHead>{{ t('showcaseModeration.submissionNotes') }}</TableHead>
            <TableHead class="w-32">{{ t('showcaseModeration.table.status') }}</TableHead>
            <TableHead class="w-44">{{ t('showcaseModeration.table.submittedAt') }}</TableHead>
            <TableHead class="w-28 text-right">{{ t('showcaseModeration.table.actions') }}</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow v-if="!loading && items.length === 0">
            <TableCell colspan="8" class="h-40 text-center text-sm text-muted-foreground">
              {{ t('showcaseModeration.table.empty') }}
            </TableCell>
          </TableRow>
          <TableRow
            v-for="item in items"
            :key="item.id"
            class="cursor-pointer"
            :class="selected?.id === item.id ? 'bg-muted/50' : ''"
            @click="selectItem(item)"
          >
            <TableCell class="font-mono text-[14px]">#{{ item.id }}</TableCell>
            <TableCell>
              <div class="relative size-16 overflow-hidden rounded-md border bg-muted">
                <img
                  v-if="item.image_files?.[0]?.file_url"
                  :src="item.image_files[0].file_url"
                  :alt="item.title || t('showcaseModeration.submissionTitle', { id: item.id })"
                  class="size-full object-cover"
                />
                <div v-else class="flex size-full items-center justify-center text-muted-foreground">
                  <ImageOff class="size-4" />
                </div>
                <span class="absolute bottom-1 right-1 rounded bg-black/70 px-1 text-[14px] text-white">
                  {{ item.image_count }}
                </span>
              </div>
            </TableCell>
            <TableCell>
              <div class="space-y-1">
                <p class="text-[14px] font-semibold">{{ item.nickname || t('showcaseModeration.noNickname') }}</p>
                <p class="font-mono text-[14px] text-muted-foreground">{{ t('showcaseModeration.userReference', { id: item.user_id }) }}</p>
              </div>
            </TableCell>
            <TableCell>
              <div class="space-y-1 text-[14px]">
                <p>{{ locationLabel(item) }}</p>
                <p class="text-muted-foreground">
                  {{ showcaseOrderLabel(item.order_id) }}
                </p>
              </div>
            </TableCell>
            <TableCell>
              <p class="max-w-xl whitespace-pre-wrap text-[14px] leading-5 text-muted-foreground">
                {{ item.notes || t('showcaseModeration.noNotes') }}
              </p>
              <p v-if="item.rejected_reason" class="mt-1 text-[14px] text-rose-600">
                {{ t('showcaseModeration.rejectionSummary', { reason: item.rejected_reason }) }}
              </p>
            </TableCell>
            <TableCell>
              <Badge :variant="statusBadgeVariant(item.status)">
                {{ statusLabel(item.status) }}
              </Badge>
            </TableCell>
            <TableCell class="text-[14px] text-muted-foreground">
              {{ formatDate(item.created_at) }}
            </TableCell>
            <TableCell class="text-right">
              <Button variant="ghost" size="icon" :aria-label="t('showcaseModeration.table.viewSubmission', { id: item.id })" @click.stop="selectItem(item)">
                <Eye class="size-4" />
              </Button>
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
  </div>

  <Dialog :open="Boolean(selected)" @update:open="handleDialogOpen">
    <DialogScrollContent class="max-w-4xl">
      <DialogHeader>
        <DialogTitle>{{ selected ? t('showcaseModeration.submissionTitle', { id: selected.id }) : t('nav.image-display-buyer-showcase-moderation') }}</DialogTitle>
        <DialogDescription v-if="selected">
          {{ t('showcaseModeration.details.summary', {
            userId: selected.user_id,
            location: locationLabel(selected),
            date: formatDate(selected.created_at),
          }) }}
        </DialogDescription>
      </DialogHeader>

      <div v-if="selected" class="space-y-5">
        <div class="grid grid-cols-2 gap-3 sm:grid-cols-3">
          <div
            v-for="image in selected.image_files"
            :key="image.index"
            class="aspect-square overflow-hidden rounded-md border bg-muted"
          >
            <img
              :src="image.file_url"
              :alt="t('showcaseModeration.details.imageAlt', { id: selected.id, number: image.index + 1 })"
              class="size-full object-contain"
            />
          </div>
        </div>

        <div class="grid gap-4 border-y py-4 sm:grid-cols-2">
          <div>
            <p class="text-[14px] font-bold uppercase text-muted-foreground">{{ t('showcaseModeration.details.submissionInfo') }}</p>
            <p class="mt-1 text-sm">{{ selected.nickname || t('showcaseModeration.noNickname') }}</p>
            <p class="text-[14px] text-muted-foreground">{{ locationLabel(selected) }}</p>
            <p class="text-[14px] text-muted-foreground">
              {{ showcaseOrderLabel(selected.order_id) }}
            </p>
          </div>
          <div>
            <p class="text-[14px] font-bold uppercase text-muted-foreground">{{ t('showcaseModeration.details.currentStatus') }}</p>
            <Badge class="mt-1" :variant="statusBadgeVariant(selected.status)">
              {{ statusLabel(selected.status) }}
            </Badge>
          </div>
        </div>

        <div>
          <p class="text-[14px] font-bold uppercase text-muted-foreground">{{ t('showcaseModeration.submissionNotes') }}</p>
          <p class="mt-1 whitespace-pre-wrap text-sm leading-6">
            {{ selected.notes || t('showcaseModeration.noNotes') }}
          </p>
        </div>

        <div v-if="selected.status === 'pending' && canModerate" class="space-y-2">
          <label for="showcase-reject-reason" class="text-[14px] font-semibold">{{ t('showcaseModeration.details.rejectionReason') }}</label>
          <Textarea
            id="showcase-reject-reason"
            v-model="rejectReason"
            class="min-h-24 resize-y"
            maxlength="1000"
            :placeholder="t('showcaseModeration.details.rejectionReasonPlaceholder')"
          />
        </div>
      </div>

      <DialogFooter v-if="selected?.status === 'pending' && canModerate">
        <Button variant="outline" :disabled="submitting" @click="rejectSelected">
          <XCircle class="size-4" />
          {{ t('showcaseModeration.actions.reject') }}
        </Button>
        <Button :disabled="submitting" @click="approveSelected">
          <CircleCheck class="size-4" />
          {{ t('showcaseModeration.actions.approve') }}
        </Button>
      </DialogFooter>
    </DialogScrollContent>
  </Dialog>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { CircleCheck, Eye, ImageOff, RefreshCw, XCircle } from '@lucide/vue'
import { isAxiosError } from 'axios'
import { toast } from 'vue-sonner'
import showcaseApi, {
  type ShowcaseRecord,
  type ShowcaseStatus,
  type ShowcaseStatusFilter,
} from '@/api/showcase'
import AdminPageHeader from '@/components/admin/AdminPageHeader.vue'
import AdminPagination from '@/components/admin/AdminPagination.vue'
import AdminTablePanel from '@/components/admin/AdminTablePanel.vue'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogScrollContent,
  DialogTitle,
} from '@/components/ui/dialog'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { Textarea } from '@/components/ui/textarea'
import { useAdminI18n } from '@/i18n'
import { useAuthStore } from '@/stores/auth'

const { locale, t } = useAdminI18n()
const authStore = useAuthStore()
const items = ref<ShowcaseRecord[]>([])
const selected = ref<ShowcaseRecord | null>(null)
const status = ref<ShowcaseStatusFilter>('pending')
const loading = ref(false)
const submitting = ref(false)
const rejectReason = ref('')
const pagination = reactive({
  page: 1,
  page_size: 20,
  total: 0,
  total_pages: 0,
})

const statusOptions: readonly ShowcaseStatusFilter[] = ['pending', 'approved', 'rejected', 'all']

const canModerate = computed(() => authStore.hasPermission('gallery:edit'))

const showcaseRequestErrorMessage = (error: unknown, fallback: 'loadFailed' | 'approveFailed' | 'rejectFailed'): string => {
  const response = isAxiosError<{ error?: string }>(error) ? error.response : undefined
  const apiMessage = response?.data?.error
  switch (response?.status) {
    case 403:
      return t('showcaseModeration.errors.forbidden')
    case 404:
      if (fallback !== 'loadFailed') return t('showcaseModeration.errors.submissionUnavailable')
      break
    case 409:
      if (apiMessage === 'showcase status transition is invalid') return t('showcaseModeration.errors.statusChanged')
      if (typeof apiMessage === 'string' && apiMessage.startsWith('showcase images are invalid')) {
        return t('showcaseModeration.errors.invalidImages')
      }
      break
    case 502:
      return t('showcaseModeration.errors.storageUnavailable')
  }
  return t(`showcaseModeration.errors.${fallback}`)
}

const fetchItems = async (): Promise<void> => {
  loading.value = true
  try {
    const result = await showcaseApi.list({
      status: status.value,
      page: pagination.page,
      page_size: pagination.page_size,
    })
    items.value = result.items
    Object.assign(pagination, result.pagination)
  } catch (error) {
    console.error('Failed to load showcase submissions:', error)
    items.value = []
    toast.error(showcaseRequestErrorMessage(error, 'loadFailed'))
  } finally {
    loading.value = false
  }
}

const selectItem = (item: ShowcaseRecord): void => {
  selected.value = item
  rejectReason.value = item.rejected_reason || ''
}

const handleDialogOpen = (open: boolean): void => {
  if (open) return
  selected.value = null
  rejectReason.value = ''
}

const approveSelected = async (): Promise<void> => {
  if (!selected.value || submitting.value) return
  submitting.value = true
  try {
    await showcaseApi.approve(selected.value.id)
    toast.success(t('showcaseModeration.messages.approved'))
    handleDialogOpen(false)
    await fetchItems()
  } catch (error) {
    toast.error(showcaseRequestErrorMessage(error, 'approveFailed'))
  } finally {
    submitting.value = false
  }
}

const rejectSelected = async (): Promise<void> => {
  if (!selected.value || submitting.value) return
  const reason = rejectReason.value.trim()
  if (!reason) {
    toast.error(t('showcaseModeration.errors.rejectionReasonRequired'))
    return
  }
  submitting.value = true
  try {
    await showcaseApi.reject(selected.value.id, reason)
    toast.success(t('showcaseModeration.messages.rejected'))
    handleDialogOpen(false)
    await fetchItems()
  } catch (error) {
    toast.error(showcaseRequestErrorMessage(error, 'rejectFailed'))
  } finally {
    submitting.value = false
  }
}

const setStatus = (nextStatus: ShowcaseStatusFilter): void => {
  if (status.value === nextStatus) return
  status.value = nextStatus
  pagination.page = 1
}

const updatePage = (page: number): void => {
  pagination.page = page
}

const updatePageSize = (pageSize: number): void => {
  pagination.page = 1
  pagination.page_size = pageSize
}

const locationLabel = (item: ShowcaseRecord): string =>
  [item.region, item.location].filter(Boolean).join(' / ') || t('showcaseModeration.noLocation')

const showcaseOrderLabel = (orderId: ShowcaseRecord['order_id']): string =>
  orderId ? t('showcaseModeration.orderReference', { id: orderId }) : t('showcaseModeration.noOrder')

const formatDate = (value?: string | null): string =>
  value ? new Date(value).toLocaleString(locale.value) : '-'

const statusLabel = (value: ShowcaseStatusFilter): string =>
  t(`showcaseModeration.status.${value}`, {}, value)

const statusBadgeVariant = (value: ShowcaseStatus): 'default' | 'secondary' | 'destructive' =>
  value === 'approved' ? 'default' : value === 'rejected' ? 'destructive' : 'secondary'

watch([status, () => pagination.page, () => pagination.page_size], () => {
  void fetchItems()
})

onMounted(() => {
  void fetchItems()
})

</script>
