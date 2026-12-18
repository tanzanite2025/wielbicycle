<template>
  <AdminTablePanel :loading="loading" scroll-body>
    <Table class="min-w-[1020px]">
      <TableHeader>
        <TableRow>
          <TableHead class="w-20">{{ t('pageFeedback.table.id') }}</TableHead>
          <TableHead class="w-64">{{ t('pageFeedback.table.page') }}</TableHead>
          <TableHead class="w-40">{{ t('pageFeedback.table.author') }}</TableHead>
          <TableHead>{{ t('pageFeedback.table.message') }}</TableHead>
          <TableHead class="w-24">{{ t('pageFeedback.table.reply') }}</TableHead>
          <TableHead class="w-28">{{ t('pageFeedback.statusLabel') }}</TableHead>
          <TableHead class="w-40">{{ t('pageFeedback.table.submittedAt') }}</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        <TableRow v-if="!loading && items.length === 0">
          <TableCell colspan="7" class="h-40 text-center text-sm text-muted-foreground">
            {{ t('pageFeedback.table.empty') }}
          </TableCell>
        </TableRow>

        <TableRow
          v-for="item in items"
          :key="item.id"
          class="cursor-pointer"
          :class="selectedId === item.id ? 'bg-primary/5' : ''"
          @click="emit('select', item)"
        >
          <TableCell class="font-mono text-[14px]">#{{ item.id }}</TableCell>
          <TableCell>
            <p class="truncate text-[14px] font-semibold">{{ displayPageFeedbackTitle(item) }}</p>
            <p class="truncate font-mono text-[14px] text-muted-foreground">{{ displayPageFeedbackPath(item) }}</p>
            <p class="truncate font-mono text-[14px] text-muted-foreground/80">{{ item.thread_key }}</p>
          </TableCell>
          <TableCell>
            <p class="truncate text-[14px] font-semibold">{{ item.name || t('pageFeedback.noName') }}</p>
            <p class="truncate text-[14px] text-muted-foreground">{{ item.email || t('pageFeedback.userReference', { id: item.user_id }) }}</p>
            <p class="truncate font-mono text-[14px] text-muted-foreground/80">
              {{ t('pageFeedback.sourceReference', { source: displaySourceHashPreview(item.source_hash_preview) }) }}
            </p>
          </TableCell>
          <TableCell>
            <p class="max-w-[360px] truncate text-[14px] text-muted-foreground">{{ item.content }}</p>
          </TableCell>
          <TableCell>
            <Badge :variant="item.reply_content ? 'default' : 'outline'">
              {{ item.reply_content ? t('pageFeedback.table.replied') : t('pageFeedback.table.noReply') }}
            </Badge>
          </TableCell>
          <TableCell>
            <Badge :variant="pageFeedbackStatusBadgeVariant(item.status)">
              {{ pageFeedbackStatusLabel(item.status) }}
            </Badge>
          </TableCell>
          <TableCell class="text-[14px] text-muted-foreground">
            {{ formatPageFeedbackDate(item.created_at, locale) }}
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
        @update:page="emit('update:page', $event)"
        @update:page-size="emit('update:page-size', $event)"
      />
    </template>
  </AdminTablePanel>
</template>

<script setup lang="ts">
import AdminPagination from '@/components/admin/AdminPagination.vue'
import AdminTablePanel from '@/components/admin/AdminTablePanel.vue'
import { Badge } from '@/components/ui/badge'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { useAdminI18n } from '@/i18n'
import {
  displayPageFeedbackPath,
  displayPageFeedbackTitle,
  displaySourceHashPreview,
  formatPageFeedbackDate,
  pageFeedbackStatusBadgeVariant,
  pageFeedbackStatusLabel,
  type PageFeedbackItem,
  type PageFeedbackPagination,
} from '@/modules/content-feedback/pageFeedbackTypes'

const { locale, t } = useAdminI18n()

defineProps<{
  items: PageFeedbackItem[]
  selectedId: number | null
  loading: boolean
  pagination: PageFeedbackPagination
}>()

const emit = defineEmits<{
  select: [item: PageFeedbackItem]
  'update:page': [page: number]
  'update:page-size': [pageSize: number]
}>()
</script>

