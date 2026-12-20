<template>
  <Dialog :open="open" @update:open="emit('update:open', $event)">
    <DialogContent size="lg" class="max-h-[90dvh] overflow-y-auto">
      <DialogHeader>
        <DialogTitle>{{ t('afterSales.detail.title') }}</DialogTitle>
        <DialogDescription>
          {{ t('afterSales.table.case') }} #{{ record?.id || '-' }} · {{ record?.order_number || `${t('afterSales.table.order')} #${record?.order_id || '-'}` }}
        </DialogDescription>
      </DialogHeader>

      <div v-if="record" class="space-y-5">
        <div class="flex flex-wrap items-center justify-between gap-3 rounded-lg border bg-muted/25 p-3">
          <div class="flex flex-wrap items-center gap-2">
            <span class="type-mark">{{ getTypeName(record.type) }}</span>
            <span class="status-mark" :class="statusClass(record.status)">
              {{ getStatusName(record.status) }}
            </span>
          </div>
          <RouterLink
            :to="{ name: 'OrdersList', query: record.order_number ? { search: record.order_number } : undefined }"
            class="font-mono text-[14px] font-bold text-primary hover:underline"
          >
            {{ t('afterSales.detail.viewOrder') }}
          </RouterLink>
        </div>

        <dl class="grid overflow-hidden rounded-lg border text-sm sm:grid-cols-2">
          <DetailItem :label="t('afterSales.detail.reason')">{{ record.reason || '-' }}</DetailItem>
          <DetailItem :label="t('afterSales.detail.createdAt')">{{ formatDate(record.created_at) }}</DetailItem>
          <DetailItem :label="t('afterSales.detail.additionalNotes')" class="sm:col-span-2">{{ record.description || '-' }}</DetailItem>
          <DetailItem :label="t('afterSales.detail.resolution')" class="sm:col-span-2">{{ record.resolution || t('afterSales.detail.resolutionNotEntered') }}</DetailItem>
        </dl>

        <AfterSalesCaseAttachmentsPanel
          :case-id="record.id"
          :attachments="record.attachments"
          :loading="loading"
        />

        <AfterSalesRefundReviewPanel
          :record="record"
          :refund-submitting="refundSubmitting"
          @save-refund-review="forwardRefundReviewSave"
          @decide-refund-review="forwardRefundReviewDecision"
          @create-pending-refund="emit('create-pending-refund')"
        />

        <section class="space-y-3 border-t border-dashed pt-5">
          <div class="flex items-center justify-between gap-3">
            <h3 class="text-sm font-black uppercase text-foreground">{{ t('afterSales.detail.statusHistory') }}</h3>
            <span class="text-[14px] text-muted-foreground">{{ t('afterSales.detail.eventCount', { count: record.events?.length || 0 }) }}</span>
          </div>
          <div v-if="loading" class="rounded-lg border border-dashed p-5 text-center text-sm text-muted-foreground">
            {{ t('afterSales.detail.statusHistoryLoading') }}
          </div>
          <div v-else-if="!record.events?.length" class="rounded-lg border border-dashed p-5 text-center text-sm text-muted-foreground">
            {{ t('afterSales.detail.noStatusHistory') }}
          </div>
          <ol v-else class="space-y-4 border-l border-dashed border-border pl-4">
            <li v-for="event in record.events" :key="String(event.id || `${event.created_at}-${event.to_status}`)" class="relative">
              <span class="absolute -left-[1.31rem] top-1 size-2 rounded-full border border-background bg-primary" />
              <div class="flex flex-wrap items-center justify-between gap-2">
                <span class="text-[14px] font-black text-foreground">{{ eventLabel(event) }}</span>
                <time class="font-mono text-[14px] text-muted-foreground">{{ formatDate(event.created_at) }}</time>
              </div>
              <p class="mt-1 whitespace-pre-wrap text-[14px] text-muted-foreground">{{ event.resolution || t('afterSales.detail.resolutionNotEnteredForEvent') }}</p>
              <p class="mt-1 text-[14px] text-muted-foreground">{{ t('afterSales.detail.operator') }} {{ eventOperatorLabel(event) }}</p>
            </li>
          </ol>
        </section>

        <section class="space-y-3">
          <h3 class="text-sm font-black uppercase text-foreground">{{ t('afterSales.detail.products') }}</h3>
          <div class="overflow-x-auto rounded-lg border">
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>{{ t('afterSales.detail.product') }}</TableHead>
                  <TableHead>{{ t('afterSales.detail.sku') }}</TableHead>
                  <TableHead class="text-right">{{ t('afterSales.detail.quantity') }}</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                <TableRow v-for="item in record.items || []" :key="String(item.id || item.order_item_id)">
                  <TableCell class="font-medium">{{ item.product_name || '-' }}</TableCell>
                  <TableCell class="font-mono text-[14px] text-muted-foreground">{{ item.sku || '-' }}</TableCell>
                  <TableCell class="text-right font-mono">{{ item.quantity || 0 }}</TableCell>
                </TableRow>
                <TableEmpty v-if="!record.items?.length" :colspan="3">{{ t('afterSales.detail.noProducts') }}</TableEmpty>
              </TableBody>
            </Table>
          </div>
        </section>

        <section v-if="record.return_shipments?.length" class="space-y-3">
          <h3 class="text-sm font-black uppercase text-foreground">{{ t('afterSales.detail.returnShipping') }}</h3>
          <div class="space-y-2 rounded-lg border bg-muted/20 p-3 text-[14px]">
            <div v-for="shipment in record.return_shipments" :key="String(shipment.id)" class="grid gap-2 sm:grid-cols-2">
              <div><span class="text-muted-foreground">{{ t('afterSales.detail.warehouse') }}:</span> {{ shipment.warehouse_name || '-' }}</div>
              <div><span class="text-muted-foreground">{{ t('afterSales.detail.carrier') }}:</span> {{ shipment.carrier || '-' }}</div>
              <div><span class="text-muted-foreground">{{ t('afterSales.detail.trackingNumber') }}:</span> <span class="font-mono">{{ shipment.tracking_number || '-' }}</span></div>
              <div><span class="text-muted-foreground">{{ t('afterSales.detail.shippedAt') }}:</span> {{ formatDate(shipment.shipped_at) }}</div>
              <div><span class="text-muted-foreground">{{ t('afterSales.detail.receivedAt') }}:</span> {{ formatDate(shipment.received_at) }}</div>
              <div class="sm:col-span-2"><span class="text-muted-foreground">{{ t('afterSales.detail.address') }}:</span> {{ shipment.warehouse_address || '-' }}</div>
              <div v-if="shipment.tracking_url || shipment.label_url" class="flex flex-wrap gap-3 sm:col-span-2">
                <a v-if="shipment.tracking_url" :href="shipment.tracking_url" target="_blank" rel="noreferrer" class="text-primary hover:underline">{{ t('afterSales.detail.openTracking') }}</a>
                <a v-if="shipment.label_url" :href="shipment.label_url" target="_blank" rel="noreferrer" class="text-primary hover:underline">{{ t('afterSales.detail.openReturnLabel') }}</a>
              </div>
            </div>
          </div>
        </section>

        <form v-if="availableStatuses.length" class="space-y-3 border-t border-dashed pt-5" @submit.prevent="submit">
          <h3 class="text-sm font-black uppercase text-foreground">{{ t('afterSales.detail.processCase') }}</h3>
          <div class="grid gap-4 sm:grid-cols-2">
            <label class="block space-y-1.5">
              <span class="field-label">{{ t('afterSales.detail.nextStatus') }}</span>
              <select v-model="form.status" class="field-select" :disabled="submitting">
                <option v-for="status in availableStatuses" :key="status" :value="status">
                  {{ getStatusName(status) }}
                </option>
              </select>
            </label>
            <div class="rounded-lg border border-dashed bg-muted/20 p-3 text-[14px] text-muted-foreground">
              {{ t('afterSales.detail.currentStatus') }}: <span class="font-bold text-foreground">{{ getStatusName(record.status) }}</span>
              <p class="mt-1">{{ t('afterSales.detail.resolutionRequired') }}</p>
            </div>
          </div>
          <label class="block space-y-1.5">
            <span class="field-label">{{ t('afterSales.detail.resolution') }}</span>
            <Textarea
              v-model="form.resolution"
              rows="4"
              maxlength="2000"
              :disabled="submitting"
              :placeholder="t('afterSales.detail.resolutionPlaceholder')"
            />
          </label>
          <div v-if="needsReturnDetails" class="grid gap-4 rounded-lg border border-dashed bg-muted/10 p-3 sm:grid-cols-2">
            <label class="block space-y-1.5">
              <span class="field-label">{{ t('afterSales.detail.warehouse') }}</span>
              <Input v-model="form.warehouseName" :disabled="submitting" :placeholder="t('afterSales.detail.warehousePlaceholder')" />
            </label>
            <label class="block space-y-1.5">
              <span class="field-label">{{ t('afterSales.detail.carrier') }}</span>
              <Input v-model="form.carrier" :disabled="submitting" :placeholder="t('afterSales.detail.carrierPlaceholder')" />
            </label>
            <label class="block space-y-1.5 sm:col-span-2">
              <span class="field-label">{{ t('afterSales.detail.warehouseAddress') }}</span>
              <Input v-model="form.warehouseAddress" :disabled="submitting" :placeholder="t('afterSales.detail.warehouseAddressPlaceholder')" />
            </label>
            <label class="block space-y-1.5">
              <span class="field-label">{{ t('afterSales.detail.trackingNumber') }}</span>
              <Input v-model="form.trackingNumber" :disabled="submitting" :placeholder="t('afterSales.detail.trackingNumberPlaceholder')" />
            </label>
            <label class="block space-y-1.5">
              <span class="field-label">{{ t('afterSales.detail.trackingUrl') }}</span>
              <Input v-model="form.trackingURL" :disabled="submitting" placeholder="https://..." />
            </label>
            <label class="block space-y-1.5 sm:col-span-2">
              <span class="field-label">{{ t('afterSales.detail.labelUrl') }}</span>
              <Input v-model="form.labelURL" :disabled="submitting" placeholder="https://..." />
            </label>
          </div>
          <DialogFooter>
            <Button type="button" variant="outline" :disabled="submitting" @click="emit('update:open', false)">
              {{ t('afterSales.detail.close') }}
            </Button>
            <Button type="submit" :disabled="submitting || !canSubmit">
              <Check :class="['size-4', submitting ? 'animate-pulse' : '']" />
              {{ submitting ? t('afterSales.detail.saving') : t('afterSales.detail.saveStatus') }}
            </Button>
          </DialogFooter>
        </form>

        <DialogFooter v-else>
          <Button type="button" variant="outline" @click="emit('update:open', false)">{{ t('afterSales.detail.close') }}</Button>
        </DialogFooter>
      </div>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { computed, defineComponent, h, reactive, watch } from 'vue'
import { Check } from '@lucide/vue'
import AfterSalesCaseAttachmentsPanel from '@/components/admin/order/AfterSalesCaseAttachmentsPanel.vue'
import AfterSalesRefundReviewPanel from '@/components/admin/order/AfterSalesRefundReviewPanel.vue'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Table, TableBody, TableCell, TableEmpty, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { Textarea } from '@/components/ui/textarea'
import { Input } from '@/components/ui/input'
import type { AfterSalesCase } from '@/api/afterSales'
import { useAdminI18n } from '@/i18n'
import {
  afterSalesStatusClass as statusClass,
  getAfterSalesNextStatuses as nextStatuses,
  getAfterSalesStatusName as translateStatusName,
  getAfterSalesTypeName as translateTypeName,
} from '@/lib/afterSalesPresentation'

const DetailItem = defineComponent({
  props: { label: { type: String, required: true } },
  setup(props, { slots, attrs }) {
    return () => h('div', { ...attrs, class: ['border-b p-3 last:border-b-0 sm:border-r sm:last:border-r-0', attrs.class] }, [
      h('dt', { class: 'text-[14px] font-black uppercase tracking-widest text-muted-foreground/70' }, props.label),
      h('dd', { class: 'mt-1 whitespace-pre-wrap text-[14px] font-bold' }, slots.default?.()),
    ])
  },
})

const props = withDefaults(defineProps<{
  open?: boolean
  record?: AfterSalesCase | null
  loading?: boolean
  submitting?: boolean
  refundSubmitting?: boolean
}>(), {
  open: false,
  record: null,
  loading: false,
  submitting: false,
  refundSubmitting: false,
})

const { locale, t } = useAdminI18n()
const getStatusName = (status?: string | null): string => translateStatusName(status, t)
const getTypeName = (type?: string | null): string => translateTypeName(type, t)

const emit = defineEmits<{
  (event: 'update:open', value: boolean): void
  (event: 'submit', status: string, resolution: string, shipment: {
    return_shipment_id?: number | string
    warehouse_name?: string
    warehouse_address?: string
    carrier?: string
    tracking_number?: string
    tracking_url?: string
    label_url?: string
  }): void
  (event: 'save-refund-review', proposedAmount: number, currency: string, requestNotes: string): void
  (event: 'decide-refund-review', status: 'approved' | 'rejected' | 'cancelled', decisionNotes: string): void
  (event: 'create-pending-refund'): void
}>()

const form = reactive({
  status: '', resolution: '', returnShipmentID: '', warehouseName: '', warehouseAddress: '',
  carrier: '', trackingNumber: '', trackingURL: '', labelURL: '',
})
const availableStatuses = computed(() => nextStatuses(props.record?.status))
const needsReturnDetails = computed(() => ['awaiting_return', 'return_in_transit', 'received'].includes(form.status))
const canSubmit = computed(() => Boolean(form.status && form.resolution.trim()))

const formatDate = (value?: string | null): string => value ? new Date(value).toLocaleString(locale.value) : '-'
const eventLabel = (event: { from_status?: string | null; to_status?: string | null }): string => (
  event.from_status
    ? `${getStatusName(event.from_status)} → ${getStatusName(event.to_status)}`
    : `${t('afterSales.detail.createEvent')} · ${getStatusName(event.to_status)}`
)
const eventOperatorLabel = (event: { operator_name?: string | null; updated_by?: string | number | null }): string => {
  if (event.operator_name) return event.operator_name
  const userID = Number(event.updated_by || 0)
  return userID > 0 ? t('afterSales.detail.account', { userId: userID }) : t('afterSales.detail.system')
}
const resetForm = (): void => {
  form.status = availableStatuses.value[0] || ''
  form.resolution = ''
  const shipment = props.record?.return_shipments?.[props.record.return_shipments.length - 1]
  // Entering awaiting_return starts a new package; later transitions edit the
  // latest package unless an operator explicitly selects another one.
  form.returnShipmentID = form.status === 'awaiting_return' ? '' : (shipment?.id ? String(shipment.id) : '')
  form.warehouseName = shipment?.warehouse_name || ''
  form.warehouseAddress = shipment?.warehouse_address || ''
  form.carrier = shipment?.carrier || ''
  form.trackingNumber = shipment?.tracking_number || ''
  form.trackingURL = shipment?.tracking_url || ''
  form.labelURL = shipment?.label_url || ''
}

const submit = (): void => {
  if (!canSubmit.value) return
  emit('submit', form.status, form.resolution.trim(), {
    return_shipment_id: form.returnShipmentID ? Number(form.returnShipmentID) : undefined,
    warehouse_name: form.warehouseName.trim() || undefined,
    warehouse_address: form.warehouseAddress.trim() || undefined,
    carrier: form.carrier.trim() || undefined,
    tracking_number: form.trackingNumber.trim() || undefined,
    tracking_url: form.trackingURL.trim() || undefined,
    label_url: form.labelURL.trim() || undefined,
  })
}

const forwardRefundReviewSave = (
  proposedAmount: number,
  currency: string,
  requestNotes: string,
): void => emit('save-refund-review', proposedAmount, currency, requestNotes)

const forwardRefundReviewDecision = (
  status: 'approved' | 'rejected' | 'cancelled',
  decisionNotes: string,
): void => emit('decide-refund-review', status, decisionNotes)

watch(
  () => [props.open, props.record?.id, props.record?.status, props.record?.resolution],
  () => {
    if (props.open) resetForm()
  },
  { immediate: true },
)
</script>

<style scoped>
.field-label {
  display: block;
  color: hsl(var(--muted-foreground) / 0.7);
  font-size: 14px;
  font-weight: 900;
  letter-spacing: 0.12em;
  text-transform: uppercase;
}

.field-select {
  height: 2.5rem;
  width: 100%;
  border: 1px dashed hsl(var(--border) / 0.8);
  border-radius: 0.375rem;
  background: hsl(var(--background));
  padding: 0 0.75rem;
  color: hsl(var(--foreground));
  font-size: 0.875rem;
}

.type-mark,
.status-mark {
  display: inline-flex;
  align-items: center;
  border-radius: 999px;
  padding: 0.25rem 0.55rem;
  font-size: 14px;
  font-weight: 800;
  white-space: nowrap;
}

.type-mark {
  border: 1px dashed hsl(var(--border));
  color: hsl(var(--muted-foreground));
}

.status-gray { background: rgb(148 163 184 / 0.12); color: rgb(71 85 105); }
.status-green { background: rgb(16 185 129 / 0.12); color: rgb(4 120 87); }
.status-amber { background: rgb(245 158 11 / 0.14); color: rgb(180 83 9); }
.status-blue { background: rgb(59 130 246 / 0.12); color: rgb(29 78 216); }
.status-coral { background: rgb(244 63 94 / 0.12); color: rgb(190 24 93); }
</style>
