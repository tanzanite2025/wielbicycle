<template>
  <Dialog :open="open" @update:open="$emit('update:open', $event)">
    <DialogContent size="xl">
      <DialogHeader>
        <div class="flex flex-wrap items-start justify-between gap-3 pr-8">
          <div>
            <DialogTitle>{{ t('orderEvidencePage.detail.title') }}</DialogTitle>
            <DialogDescription>
              {{ t('orderEvidencePage.detail.orderDescription', { orderNumber: order?.order_number || t('orderEvidencePage.table.orderId', { orderId: order?.order_id || '-' }) }) }}
            </DialogDescription>
          </div>
          <div v-if="result?.package" class="flex flex-wrap gap-2">
            <Button
              v-if="result.package.status === 'locked'"
              variant="outline"
              size="sm"
              :disabled="exporting"
              @click="$emit('export')"
            >
              <LoaderCircle v-if="exporting" class="size-3.5 animate-spin" />
              <Download v-else class="size-3.5" />
              {{ t('orderEvidencePage.detail.exportLockedList') }}
            </Button>
            <Button
              v-if="canEdit && result.package.status === 'ready'"
              size="sm"
              :disabled="locking"
              @click="$emit('lock')"
            >
              <LockKeyhole class="size-3.5" />
              {{ t('orderEvidencePage.detail.lockPackage') }}
            </Button>
            <Button
              v-if="canEdit && result.package.status === 'locked'"
              variant="outline"
              size="sm"
              :disabled="revising"
              @click="$emit('revision')"
            >
              <GitBranch class="size-3.5" />
              {{ t('orderEvidencePage.detail.createRevision') }}
            </Button>
          </div>
        </div>
      </DialogHeader>

      <div v-if="loading" class="flex min-h-56 items-center justify-center text-muted-foreground">
        <LoaderCircle class="size-5 animate-spin text-primary" />
      </div>

      <div v-else-if="!result?.package" class="flex min-h-56 flex-col items-center justify-center text-center">
        <FileWarning class="mb-2 size-8 text-amber-500" />
        <p class="text-sm font-black">{{ t('orderEvidencePage.detail.packageMissing') }}</p>
        <p class="mt-1 max-w-md text-[14px] leading-5 text-muted-foreground">
          {{ t('orderEvidencePage.detail.packageMissingDescription') }}
        </p>
      </div>

      <div v-else class="space-y-4">
        <section class="grid grid-cols-2 gap-2 sm:grid-cols-4">
          <DetailItem :label="t('orderEvidencePage.detail.packageStatus')">
            <AdminStatusBadge :tone="orderEvidencePackageStatusTone(result.package.status)">
              {{ orderEvidencePackageStatusName(result.package.status, t) }}
            </AdminStatusBadge>
          </DetailItem>
          <DetailItem :label="t('orderEvidencePage.detail.version')">v{{ result.package.package_version }}</DetailItem>
          <DetailItem :label="t('orderEvidencePage.detail.orderUsdSnapshot')">
            {{ formatMoney(result.package.order_total_usd_snapshot, 'USD', locale) }}
          </DetailItem>
          <DetailItem :label="t('orderEvidencePage.detail.completeness')">
            {{ result.completeness.percent }}% · {{ result.completeness.satisfied }}/{{ result.completeness.total }}
          </DetailItem>
        </section>

        <section class="rounded-2xl border border-dashed border-border/80 p-3">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div>
              <h3 class="text-[14px] font-black uppercase tracking-wider">{{ t('orderEvidencePage.detail.evidenceItems') }}</h3>
              <p class="mt-1 text-[14px] text-muted-foreground">
                {{ t('orderEvidencePage.detail.evidenceItemsDescription') }}
              </p>
            </div>
            <span class="text-[14px] font-mono text-muted-foreground/70">
              {{ t('orderEvidencePage.detail.completeWaivedPending', { complete: result.completeness.complete, waived: result.completeness.waived, pending: result.completeness.pending }) }}
            </span>
          </div>

          <div class="mt-3 overflow-x-auto">
            <Table class="min-w-[800px]">
              <TableHeader>
                <TableRow>
                  <TableHead>{{ t('orderEvidencePage.detail.evidenceItems') }}</TableHead>
                  <TableHead>{{ t('orderEvidencePage.detail.scope') }}</TableHead>
                  <TableHead>{{ t('orderEvidencePage.detail.requirementSource') }}</TableHead>
                  <TableHead>{{ t('orderEvidencePage.detail.status') }}</TableHead>
                  <TableHead>{{ t('orderEvidencePage.detail.attachments') }}</TableHead>
                  <TableHead class="text-right">{{ t('orderEvidencePage.detail.actions') }}</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                <TableRow v-for="item in result.package.items || []" :key="String(item.id)">
                  <TableCell>
                    <span class="block text-[14px] font-black">{{ orderEvidenceItemTypeName(item.item_type, t) }}</span>
                    <span class="block text-[14px] text-muted-foreground/70">#{{ item.id }}</span>
                  </TableCell>
                  <TableCell class="text-[14px]">{{ orderEvidenceItemScopeLabel(item, t) }}</TableCell>
                  <TableCell class="text-[14px]">{{ orderEvidenceRequiredReasonName(item.required_reason, t) }}</TableCell>
                  <TableCell>
                    <AdminStatusBadge :tone="orderEvidenceItemStatusTone(item.status)">
                      {{ orderEvidenceItemStatusName(item.status, t) }}
                    </AdminStatusBadge>
                  </TableCell>
                  <TableCell class="text-[14px] text-muted-foreground">
                    {{ t('orderEvidencePage.detail.attachmentCount', { count: item.attachments?.length || 0 }) }}
                  </TableCell>
                  <TableCell class="text-right">
                    <Button
                      v-if="!orderEvidenceItemIsReadOnly(item)"
                      variant="outline"
                      size="sm"
                      class="rounded-full"
                      :disabled="!canEdit || result.package.status === 'locked' || result.package.status === 'superseded' || savingItemId === item.id"
                      @click="$emit('edit-item', item)"
                    >
                      <LoaderCircle v-if="savingItemId === item.id" class="size-3.5 animate-spin" />
                      <Pencil v-else class="size-3.5" />
                      {{ t('orderEvidencePage.detail.enterEvidence') }}
                    </Button>
                    <span v-else class="text-[14px] text-muted-foreground/70">{{ t('orderEvidencePage.detail.orderSnapshot') }}</span>
                  </TableCell>
                </TableRow>
              </TableBody>
            </Table>
          </div>
        </section>

        <section class="grid gap-3 sm:grid-cols-2">
          <div class="rounded-2xl border border-dashed border-border/80 p-3">
            <span class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">{{ t('orderEvidencePage.detail.deliveryContext') }}</span>
            <div v-if="result.tracking_context?.shipments?.length" class="mt-2 space-y-2 text-[14px]">
              <div v-for="shipment in result.tracking_context.shipments" :key="String(shipment.id)" class="rounded-lg border border-dashed p-2">
                <p class="font-bold">
                  {{ shipment.tracking_number || '-' }}
                  <span v-if="shipment.provider_name" class="font-normal text-muted-foreground">
                    · {{ shipment.provider_name }}
                  </span>
                </p>
                <p class="text-muted-foreground">
                  {{ t('orderEvidencePage.detail.sync') }} {{ syncStatusName(shipment.sync_status) }} · {{ t('orderEvidencePage.detail.events') }} {{ shipment.event_count }}
                </p>
                <p v-for="event in (result.tracking_context.latest_delivery_events || []).filter((candidate) => candidate.tracking_number === shipment.tracking_number)" :key="String(event.id)" class="text-muted-foreground">
                  {{ t('orderEvidencePage.detail.latestDelivery') }}: {{ event.status || '-' }} · {{ formatDate(event.event_time, locale) }}
                  <span v-if="event.location"> · {{ event.location }}</span>
                </p>
              </div>
              <a
                v-for="url in result.tracking_context.provider_pod_urls || []"
                :key="url"
                :href="url"
                target="_blank"
                rel="noreferrer"
                class="inline-flex text-primary underline underline-offset-2"
              >
                {{ t('orderEvidencePage.detail.viewProviderPod') }}
              </a>
            </div>
            <p v-else class="mt-2 text-[14px] text-muted-foreground">{{ t('orderEvidencePage.detail.noTracking') }}</p>
          </div>
          <div class="rounded-2xl border border-dashed border-border/80 p-3">
            <span class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">{{ t('orderEvidencePage.detail.manualPod') }}</span>
            <div v-if="result.tracking_context?.manual_pod" class="mt-2 space-y-1 text-[14px]">
              <p class="flex items-center gap-1.5">
                <span>{{ t('orderEvidencePage.detail.deliveryStatus') }}:</span>
                <AdminStatusBadge :tone="orderEvidenceItemStatusTone(result.tracking_context.manual_pod.status)">
                  {{ orderEvidenceItemStatusName(result.tracking_context.manual_pod.status, t) }}
                </AdminStatusBadge>
              </p>
              <p class="text-muted-foreground">
                {{ t('orderEvidencePage.detail.attachmentCountLabel', { count: result.tracking_context.manual_pod.attachment_count }) }}
                <span v-if="result.tracking_context.manual_pod.captured_at">
                  · {{ formatDate(result.tracking_context.manual_pod.captured_at, locale) }}
                </span>
              </p>
              <p class="flex flex-wrap items-center gap-1.5 text-muted-foreground">
                <span>{{ t('orderEvidencePage.detail.trackingAssociation') }}:</span>
                <AdminStatusBadge :tone="orderEvidenceTrackingAssociationTone(result.tracking_context.manual_pod.tracking_association_status)">
                  {{ orderEvidenceTrackingAssociationName(result.tracking_context.manual_pod.tracking_association_status, t) }}
                </AdminStatusBadge>
                <span v-if="result.tracking_context.manual_pod.tracking_number">
                  · {{ result.tracking_context.manual_pod.tracking_number }}
                </span>
              </p>
            </div>
            <p v-else class="mt-2 text-[14px] text-muted-foreground">{{ t('orderEvidencePage.detail.noManualPod') }}</p>
          </div>
          <div class="rounded-2xl border border-dashed border-border/80 p-3">
            <span class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">{{ t('orderEvidencePage.detail.triggers') }}</span>
            <div class="mt-2 flex flex-wrap gap-2">
              <AdminStatusBadge v-if="result.package.is_high_value" tone="amber">{{ t('orderEvidencePage.detail.highValueThreshold') }}</AdminStatusBadge>
              <AdminStatusBadge v-if="result.package.has_spoke_tension_qc" tone="blue">{{ t('orderEvidencePage.detail.tensionRule') }}</AdminStatusBadge>
              <span v-if="!result.package.is_high_value && !result.package.has_spoke_tension_qc" class="text-[14px] text-muted-foreground">
                {{ t('orderEvidencePage.detail.basicEvidenceOnly') }}
              </span>
            </div>
          </div>
          <div class="rounded-2xl border border-dashed border-border/80 p-3">
            <span class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">{{ t('orderEvidencePage.detail.versionAndLock') }}</span>
            <p class="mt-2 text-[14px] leading-5 text-muted-foreground">
              {{ result.package.status === 'locked' ? t('orderEvidencePage.detail.lockedAt', { date: formatDate(result.package.locked_at, locale) }) : t('orderEvidencePage.detail.unlocked') }}
            </p>
          </div>
        </section>
      </div>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { defineComponent, h } from 'vue'
import { Download, FileWarning, GitBranch, LoaderCircle, LockKeyhole, Pencil } from '@lucide/vue'
import AdminStatusBadge from '@/components/admin/AdminStatusBadge.vue'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { formatDate, formatMoney } from '@/lib/orderPresentation'
import { useAdminI18n } from '@/i18n'
import {
  orderEvidenceItemIsReadOnly,
  orderEvidenceItemScopeLabel,
  orderEvidenceItemStatusName,
  orderEvidenceItemStatusTone,
  orderEvidenceItemTypeName,
  orderEvidencePackageStatusName,
  orderEvidencePackageStatusTone,
  orderEvidenceRequiredReasonName,
  orderEvidenceTrackingAssociationName,
  orderEvidenceTrackingAssociationTone,
} from '@/lib/orderEvidencePresentation'
import type { OrderEvidenceItem, OrderEvidenceOrderSummary, OrderEvidencePackageResult } from '@/modules/order/orderEvidenceTypes'

const { locale, t } = useAdminI18n()

const DetailItem = defineComponent({
  inheritAttrs: false,
  props: { label: { type: String, required: true } },
  setup(props, { slots, attrs }) {
    return () => h('div', { class: ['space-y-1 rounded-xl border p-2', attrs.class] }, [
      h('dt', { class: 'text-[14px] font-black uppercase tracking-widest text-muted-foreground/70' }, props.label),
      h('dd', { class: 'break-words text-[14px] font-bold text-foreground' }, slots.default ? slots.default() : '-'),
    ])
  },
})

withDefaults(defineProps<{
  open?: boolean
  loading?: boolean
  result?: OrderEvidencePackageResult | null
  order?: OrderEvidenceOrderSummary | null
  canEdit?: boolean
  savingItemId?: number | string | null
  locking?: boolean
  revising?: boolean
  exporting?: boolean
}>(), {
  open: false,
  loading: false,
  result: null,
  order: null,
  canEdit: false,
  savingItemId: null,
  locking: false,
  revising: false,
  exporting: false,
})

defineEmits<{
  (event: 'update:open', value: boolean): void
  (event: 'edit-item', item: OrderEvidenceItem): void
  (event: 'lock'): void
  (event: 'revision'): void
  (event: 'export'): void
}>()

const syncStatusName = (status?: string | null): string => {
  const normalizedStatus = String(status || '').toLowerCase()
  return t(`shippingTracking.status.${normalizedStatus}`, {}, status || '-')
}
</script>
