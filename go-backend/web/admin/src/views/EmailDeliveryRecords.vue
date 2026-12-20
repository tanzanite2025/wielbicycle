<template>
  <div class="flex h-full min-h-0 flex-col gap-4 overflow-y-auto">
    <AdminPageHeader :title="t('emailDeliveryRecords.title')" :description="t('emailDeliveryRecords.description')">
      <template #actions>
        <Button
          variant="outline"
          size="icon"
          :aria-label="t('emailDeliveryRecords.refresh')"
          :title="t('emailDeliveryRecords.refresh')"
          :disabled="loading"
          @click="loadEmailDeliveryRecords"
        >
          <RefreshCw class="size-4" :class="loading ? 'animate-spin' : ''" />
        </Button>
      </template>
    </AdminPageHeader>

    <AdminFilterPanel>
      <form class="grid grid-cols-1 gap-3 md:grid-cols-[minmax(240px,1fr)_180px_auto]" @submit.prevent="applyEmailDeliveryRecordFilters">
        <label class="block space-y-1">
          <span class="filter-label">{{ t('emailDeliveryRecords.searchLabel') }}</span>
          <Input v-model="filters.search" :placeholder="t('emailDeliveryRecords.searchPlaceholder')" />
        </label>
        <label class="block space-y-1">
          <span class="filter-label">{{ t('emailDeliveryRecords.statusLabel') }}</span>
          <select v-model="filters.status" class="filter-select">
            <option value="">{{ t('emailDeliveryRecords.status.all') }}</option>
            <option value="sending">{{ t('emailDeliveryRecords.status.sending') }}</option>
            <option value="sent">{{ t('emailDeliveryRecords.status.sent') }}</option>
            <option value="failed">{{ t('emailDeliveryRecords.status.failed') }}</option>
            <option value="unknown">{{ t('emailDeliveryRecords.status.unknown') }}</option>
          </select>
        </label>
        <div class="flex items-end gap-2">
          <Button type="submit" class="h-9 px-4 text-[14px] font-black uppercase tracking-wider">{{ t('emailDeliveryRecords.search') }}</Button>
          <Button type="button" variant="outline" class="h-9 px-4 text-[14px] font-black uppercase tracking-wider" @click="resetEmailDeliveryRecordFilters">{{ t('emailDeliveryRecords.reset') }}</Button>
        </div>
      </form>
    </AdminFilterPanel>

    <AdminTablePanel :loading="loading" class="min-h-0 flex-1">
      <table class="w-full min-w-[1080px] border-collapse text-left">
        <thead class="border-b border-dashed border-border/70 bg-muted/20">
          <tr>
            <th class="table-heading">{{ t('emailDeliveryRecords.columns.status') }}</th>
            <th class="table-heading">{{ t('emailDeliveryRecords.columns.template') }}</th>
            <th class="table-heading">{{ t('emailDeliveryRecords.columns.recipient') }}</th>
            <th class="table-heading">{{ t('emailDeliveryRecords.columns.subject') }}</th>
            <th class="table-heading">{{ t('emailDeliveryRecords.columns.reference') }}</th>
            <th class="table-heading">{{ t('emailDeliveryRecords.columns.provider') }}</th>
            <th class="table-heading">{{ t('emailDeliveryRecords.columns.attempts') }}</th>
            <th class="table-heading">{{ t('emailDeliveryRecords.columns.lastAttempt') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr
            v-for="record in records"
            :key="record.id"
            class="border-b border-dashed border-border/60 last:border-0 hover:bg-muted/20"
          >
            <td class="table-cell">
              <span class="status-mark" :class="getEmailDeliveryRecordStatusClass(record.status)">{{ getEmailDeliveryRecordStatusName(record.status) }}</span>
              <p v-if="record.last_error" class="mt-1 max-w-44 truncate text-[14px] text-rose-600" :title="record.last_error">
                {{ record.last_error }}
              </p>
            </td>
            <td class="table-cell">
              <p class="font-semibold text-foreground">{{ getEmailDeliveryRecordTemplateName(record.template_code) }}</p>
              <p class="mt-0.5 text-[14px] text-muted-foreground">v{{ record.template_version }} · {{ getEmailDeliveryRecordLocaleName(record.locale) }}</p>
            </td>
            <td class="table-cell whitespace-nowrap text-[14px] text-muted-foreground">{{ record.recipient_email }}</td>
            <td class="table-cell max-w-[300px]">
              <p class="truncate font-semibold text-foreground" :title="record.subject || ''">{{ record.subject || '-' }}</p>
            </td>
            <td class="table-cell">
              <span v-if="record.reference_number" class="text-[14px] font-bold">{{ record.reference_number }}</span>
              <span v-else class="text-muted-foreground">-</span>
            </td>
            <td class="table-cell text-[14px] text-muted-foreground">{{ record.provider_code || '-' }}</td>
            <td class="table-cell text-[14px] text-muted-foreground">{{ record.attempt_count || 0 }}</td>
            <td class="table-cell whitespace-nowrap text-[14px] text-muted-foreground">{{ formatEmailDeliveryRecordDate(record.last_attempt_at) }}</td>
          </tr>
          <tr v-if="!loading && records.length === 0">
            <td colspan="8" class="px-4 py-14 text-center text-sm text-muted-foreground">{{ t('emailDeliveryRecords.empty') }}</td>
          </tr>
        </tbody>
      </table>

      <template #footer>
        <AdminPagination
          :page="pagination.page"
          :page-size="pagination.page_size"
          :total="pagination.total"
          @update:page="updateEmailDeliveryRecordPage"
          @update:page-size="updateEmailDeliveryRecordPageSize"
        />
      </template>
    </AdminTablePanel>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { toast } from 'vue-sonner'
import { RefreshCw } from '@lucide/vue'
import AdminFilterPanel from '@/components/admin/AdminFilterPanel.vue'
import AdminPageHeader from '@/components/admin/AdminPageHeader.vue'
import AdminPagination from '@/components/admin/AdminPagination.vue'
import AdminTablePanel from '@/components/admin/AdminTablePanel.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import emailDeliveryRecordsApi, {
  type EmailDeliveryRecord,
  type EmailDeliveryRecordStatus,
} from '@/api/emailDeliveryRecordsApi'
import { useAdminI18n } from '@/i18n'

const { locale, t } = useAdminI18n()

const records = ref<EmailDeliveryRecord[]>([])
const loading = ref(false)
const filters = reactive({ search: '', status: '' })
const pagination = reactive({ page: 1, page_size: 20, total: 0, total_pages: 0 })

const getEmailDeliveryRecordTemplateName = (code: string): string => code
  ? t(`emailDeliveryRecords.templates.${code}`, {}, code)
  : '-'
const getEmailDeliveryRecordLocaleName = (localeCode: string): string => localeCode
  ? t(`emailDeliveryRecords.locales.${localeCode}`, {}, localeCode)
  : '-'
const getEmailDeliveryRecordStatusName = (status: EmailDeliveryRecordStatus): string =>
  t(`emailDeliveryRecords.status.${status}`, {}, status)
const getEmailDeliveryRecordStatusClass = (status: EmailDeliveryRecordStatus): string => ({
  sending: 'status-pending',
  sent: 'status-success',
  failed: 'status-error',
  unknown: 'status-warning',
}[status] || 'status-pending')
const formatEmailDeliveryRecordDate = (value?: string): string => value ? new Date(value).toLocaleString(locale.value) : '-'

const loadEmailDeliveryRecords = async (): Promise<void> => {
  loading.value = true
  try {
    const result = await emailDeliveryRecordsApi.listEmailDeliveryRecords({
      page: pagination.page,
      page_size: pagination.page_size,
      ...(filters.status ? { status: filters.status } : {}),
      ...(filters.search.trim() ? { search: filters.search.trim() } : {}),
    })
    records.value = result.records
    Object.assign(pagination, result.pagination)
  } catch (error) {
    console.error('Failed to load email delivery records:', error)
    toast.error(t('emailDeliveryRecords.loadFailed'))
  } finally {
    loading.value = false
  }
}

const applyEmailDeliveryRecordFilters = (): void => {
  pagination.page = 1
  void loadEmailDeliveryRecords()
}

const resetEmailDeliveryRecordFilters = (): void => {
  filters.search = ''
  filters.status = ''
  pagination.page = 1
  void loadEmailDeliveryRecords()
}

const updateEmailDeliveryRecordPage = (page: number): void => {
  pagination.page = page
  void loadEmailDeliveryRecords()
}

const updateEmailDeliveryRecordPageSize = (pageSize: number): void => {
  pagination.page_size = pageSize
  pagination.page = 1
  void loadEmailDeliveryRecords()
}

onMounted(() => {
  void loadEmailDeliveryRecords()
})
</script>

<style scoped>
.filter-label {
  display: block;
  color: hsl(var(--muted-foreground) / 0.7);
  font-size: 14px;
  font-weight: 800;
  letter-spacing: 0.08em;
  text-transform: uppercase;
}

.filter-select {
  height: 2.25rem;
  width: 100%;
  border: 0;
  border-radius: 0.75rem;
  background: hsl(var(--muted) / 0.5);
  padding: 0 0.75rem;
  color: hsl(var(--foreground));
  font-size: 14px;
  font-weight: 700;
  outline: none;
}

.table-heading {
  padding: 0.75rem 1rem;
  color: hsl(var(--muted-foreground) / 0.7);
  font-size: 14px;
  font-weight: 800;
  letter-spacing: 0.08em;
  text-transform: uppercase;
  white-space: nowrap;
}

.table-cell {
  padding: 0.8rem 1rem;
  vertical-align: top;
  font-size: 0.875rem;
}

.status-mark {
  display: inline-flex;
  border-radius: 999px;
  border: 1px solid transparent;
  padding: 0.125rem 0.5rem;
  font-size: 14px;
  font-weight: 800;
  white-space: nowrap;
}

.status-pending {
  border-color: rgb(245 158 11 / 0.3);
  background: rgb(245 158 11 / 0.1);
  color: rgb(180 83 9);
}

.status-success {
  border-color: rgb(16 185 129 / 0.3);
  background: rgb(16 185 129 / 0.1);
  color: rgb(4 120 87);
}

.status-error {
  border-color: rgb(244 63 94 / 0.3);
  background: rgb(244 63 94 / 0.1);
  color: rgb(190 24 93);
}

.status-warning {
  border-color: rgb(249 115 22 / 0.3);
  background: rgb(249 115 22 / 0.1);
  color: rgb(194 65 12);
}
</style>
