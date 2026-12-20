<template>
  <DialogContent size="xl" mobile-height="available" class="max-h-[90dvh] overflow-y-auto">
    <DialogHeader>
      <DialogTitle>{{ t('ordersPage.detail.title') }}</DialogTitle>
      <DialogDescription>{{ currentOrder?.order_number || t('ordersPage.detail.orderInformation') }}</DialogDescription>
    </DialogHeader>

    <Tabs v-if="currentOrder" default-value="overview" class="space-y-4">
      <TabsList class="h-auto flex-wrap justify-start rounded-xl">
        <TabsTrigger value="overview">{{ t('dashboard.overview') }}</TabsTrigger>
        <TabsTrigger value="items">{{ t('ordersPage.detail.products') }}</TabsTrigger>
        <TabsTrigger value="tracking">{{ t('ordersPage.detail.trackingTimeline') }}</TabsTrigger>
        <TabsTrigger value="disputes">
          {{ t('ordersPage.stats.disputes') }}
          <span v-if="disputeAnalysis?.summary?.total" class="ml-1 rounded-full bg-rose-500/10 px-1.5 py-0.5 text-[14px] text-rose-600">
            {{ disputeAnalysis.summary.total }}
          </span>
        </TabsTrigger>
        <TabsTrigger value="notes">{{ t('ordersPage.detail.notes') }}</TabsTrigger>
      </TabsList>

      <TabsContent value="overview" class="space-y-6">
      <OrderDetailSection :title="t('ordersPage.detail.orderInformation')">
        <dl class="grid overflow-hidden rounded-lg border sm:grid-cols-2">
          <DetailItem :label="t('ordersPage.detail.orderNumber')">{{ currentOrder.order_number }}</DetailItem>
          <DetailItem :label="t('ordersPage.detail.orderStatus')"><AdminStatusBadge :tone="orderStatusTone(currentOrder.status)">{{ orderStatusName(currentOrder.status) }}</AdminStatusBadge></DetailItem>
          <DetailItem :label="t('ordersPage.detail.paymentStatus')"><AdminStatusBadge :tone="paymentStatusTone(currentOrder.payment_status)">{{ paymentStatusName(currentOrder.payment_status) }}</AdminStatusBadge></DetailItem>
          <DetailItem :label="t('ordersPage.detail.shippingStatus')"><AdminStatusBadge :tone="shippingStatusTone(currentOrder.shipping_status)">{{ shippingStatusName(currentOrder.shipping_status) }}</AdminStatusBadge></DetailItem>
          <DetailItem :label="t('ordersPage.detail.paymentMethod')">{{ currentOrder.payment_method || '-' }}</DetailItem>
          <DetailItem :label="t('ordersPage.detail.shippingMethod')">{{ currentOrder.shipping_method || '-' }}</DetailItem>
          <DetailItem :label="t('ordersPage.detail.packageCount')">{{ currentTrackingShipments.length }}</DetailItem>
          <DetailItem :label="t('ordersPage.detail.createdAt')">{{ formatDate(currentOrder.created_at) }}</DetailItem>
          <DetailItem :label="t('ordersPage.detail.paidAt')">{{ currentOrder.paid_at ? formatDate(currentOrder.paid_at) : '-' }}</DetailItem>
        </dl>
        <div v-if="currentTrackingShipments.length" class="space-y-3 rounded-xl border bg-muted/30 p-3">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div>
              <p class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">{{ t('ordersPage.detail.packageShipments') }}</p>
              <p class="mt-1 text-[14px] text-muted-foreground">{{ t('ordersPage.detail.packageShipmentsDescription') }}</p>
            </div>
          </div>
          <div class="grid gap-2">
            <button
              v-for="shipment in currentTrackingShipments"
              :key="shipment.id || shipment.tracking_number"
              type="button"
              class="rounded-lg border bg-background/80 p-3 text-left transition hover:border-primary/50"
              :class="selectedTrackingNumber === shipment.tracking_number ? 'border-primary ring-1 ring-primary/30' : 'border-border'"
              @click="emit('select-tracking', shipment.tracking_number || '')"
            >
              <div class="flex flex-wrap items-center justify-between gap-2">
                <span class="font-mono text-[14px] font-bold">{{ shipment.tracking_number || '-' }}</span>
                <AdminStatusBadge :tone="trackingSyncStatusTone(shipment.sync_status)">
                  {{ trackingSyncStatusName(shipment.sync_status) }}
                </AdminStatusBadge>
              </div>
              <div class="mt-2 grid gap-2 text-[14px] text-muted-foreground sm:grid-cols-4">
                <span>{{ t('ordersPage.detail.registration') }}: {{ trackingRegistrationStatusName(shipment.registration_status) }}</span>
                <span>{{ t('ordersPage.detail.events', { count: shipment.event_count ?? 0 }) }}</span>
                <span>{{ t('ordersPage.detail.lastSync') }}: {{ formatDate(shipment.last_synced_at) }}</span>
                <span>{{ t('ordersPage.detail.provider') }}: {{ shipment.provider?.provider_name || shipment.provider?.provider_code || shipment.tracking_provider_id || '-' }}</span>
                <span>{{ t('ordersPage.detail.carrier') }}: {{ shipment.carrier?.name || shipment.carrier?.code || shipment.carrier_id || '-' }}</span>
                <span>{{ t('ordersPage.detail.service') }}: {{ shipment.carrier_service?.service_name || shipment.carrier_service?.service_code || shipment.carrier_service_id || '-' }}</span>
              </div>
              <p v-if="shipment.last_error" class="mt-2 rounded-lg border border-destructive/20 bg-destructive/10 px-3 py-2 text-[14px] font-medium text-destructive">
                {{ shipment.last_error }}
              </p>
            </button>
          </div>
        </div>
        <div v-if="selectedTrackingNumber && canEdit" class="flex justify-end">
          <Button variant="outline" size="sm" class="rounded-full" :disabled="syncingTracking" @click="emit('sync-tracking')">
 <RefreshCw :class="['size-3.5', syncingTracking ? 'animate-spin': '']" />
            {{ syncingTracking ? t('ordersPage.detail.syncing') : t('ordersPage.detail.syncTracking') }}
          </Button>
        </div>
      </OrderDetailSection>

      <OrderDetailSection :title="t('ordersPage.detail.shippingAddress')">
        <dl class="grid overflow-hidden rounded-lg border sm:grid-cols-2">
          <DetailItem :label="t('ordersPage.detail.name')">{{ shippingName(currentOrder.shipping_address) }}</DetailItem>
          <DetailItem :label="t('ordersPage.detail.phone')">{{ currentOrder.shipping_address?.phone || '-' }}</DetailItem>
          <DetailItem :label="t('ordersPage.detail.email')" class="sm:col-span-2">{{ currentOrder.shipping_address?.email || '-' }}</DetailItem>
          <DetailItem :label="t('ordersPage.detail.address')" class="sm:col-span-2">{{ shippingAddressLine(currentOrder.shipping_address) }}</DetailItem>
          <DetailItem :label="t('ordersPage.detail.city')">{{ currentOrder.shipping_address?.city || '-' }}</DetailItem>
          <DetailItem :label="t('ordersPage.detail.state')">{{ currentOrder.shipping_address?.state || '-' }}</DetailItem>
          <DetailItem :label="t('ordersPage.detail.postalCode')">{{ currentOrder.shipping_address?.postal_code || '-' }}</DetailItem>
          <DetailItem :label="t('ordersPage.detail.country')">{{ currentOrder.shipping_address?.country || '-' }}</DetailItem>
        </dl>
      </OrderDetailSection>

      <OrderDetailSection v-if="historicalFXBackfillVisible" :title="t('ordersPage.detail.historicalFxBackfill')">
        <div class="space-y-3 rounded-xl border border-amber-500/30 bg-amber-500/5 p-3">
          <p class="text-[14px] leading-relaxed text-muted-foreground">
            {{ t('ordersPage.detail.historicalFxDescription') }}
          </p>
          <div class="grid gap-3 sm:grid-cols-2 lg:grid-cols-5">
            <label class="space-y-1"><span class="field-label">{{ t('ordersPage.detail.baseCurrency') }}</span><Input v-model="fxBackfill.base_currency" class="h-9 font-mono" /></label>
            <label class="space-y-1"><span class="field-label">{{ t('ordersPage.detail.orderCurrency') }}</span><Input v-model="fxBackfill.order_currency" class="h-9 font-mono" /></label>
            <label class="space-y-1"><span class="field-label">{{ t('ordersPage.detail.historicalRate') }}</span><Input v-model="fxBackfill.rate_decimal" class="h-9 font-mono" :placeholder="t('ordersPage.detail.ratePlaceholder')" /></label>
            <label class="space-y-1"><span class="field-label">{{ t('ordersPage.detail.source') }}</span><Input v-model="fxBackfill.source" class="h-9" :placeholder="t('ordersPage.detail.sourcePlaceholder')" /></label>
            <label class="space-y-1"><span class="field-label">{{ t('ordersPage.detail.capturedAt') }}</span><Input v-model="fxBackfill.captured_at" type="datetime-local" class="h-9" /></label>
          </div>
          <div class="flex flex-wrap items-center justify-between gap-2">
            <span v-if="fxBackfillResult" class="text-[14px] text-emerald-700">{{ t('ordersPage.detail.snapshotWritten', { value: fxBackfillResult }) }}</span>
            <span v-else class="text-[14px] text-muted-foreground">{{ t('ordersPage.detail.historicalFxInputRule') }}</span>
            <Button v-if="canEdit" type="button" size="sm" variant="outline" :disabled="fxBackfillSaving" @click="backfillHistoricalFXSnapshot">
              <Save :class="['size-3.5', fxBackfillSaving ? 'animate-pulse' : '']" />
              {{ fxBackfillSaving ? t('ordersPage.detail.saving') : t('ordersPage.detail.saveHistoricalSnapshot') }}
            </Button>
          </div>
        </div>
      </OrderDetailSection>
      </TabsContent>

      <TabsContent value="items" class="space-y-6">
      <div v-if="canCreateAfterSales" class="flex justify-end">
        <Button size="sm" @click="emit('create-after-sales')">
          <RotateCcw class="size-3.5" />
          {{ t('ordersPage.detail.createAfterSales') }}
        </Button>
      </div>

      <OrderDetailSection :title="t('ordersPage.detail.products')">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>{{ t('ordersPage.detail.productName') }}</TableHead>
              <TableHead>{{ t('ordersPage.detail.sku') }}</TableHead>
              <TableHead>{{ t('ordersPage.detail.configurationSnapshot') }}</TableHead>
              <TableHead class="text-right">{{ t('ordersPage.detail.unitPrice') }}</TableHead>
              <TableHead class="text-right">{{ t('ordersPage.detail.quantity') }}</TableHead>
              <TableHead class="text-right">{{ t('ordersPage.detail.subtotal') }}</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableEmpty v-if="!currentOrder.items?.length" :colspan="6">{{ t('ordersPage.detail.noProductDetails') }}</TableEmpty>
            <TableRow v-for="item in currentOrder.items || []" :key="item.id || item.sku">
              <TableCell class="font-medium">{{ item.product_name }}</TableCell>
              <TableCell class="font-mono text-[14px]">{{ item.sku }}</TableCell>
              <TableCell class="max-w-80 align-top">
                <details v-if="hasConfigurationSnapshot(item)" class="text-[14px]">
                  <summary class="cursor-pointer font-medium text-primary">{{ t('ordersPage.detail.viewOrderConfiguration') }}</summary>
                  <pre class="mt-2 max-h-48 overflow-auto whitespace-pre-wrap break-words rounded-lg bg-muted/50 p-2 font-mono text-[14px] leading-relaxed">{{ formatConfigurationSnapshot(item.configuration_snapshot) }}</pre>
                </details>
                <span v-else class="text-muted-foreground">-</span>
              </TableCell>
              <TableCell class="text-right tabular-nums">¥{{ formatMoney(item.price) }}</TableCell>
              <TableCell class="text-right tabular-nums">{{ item.quantity }}</TableCell>
              <TableCell class="text-right font-medium tabular-nums">¥{{ formatMoney(item.total) }}</TableCell>
            </TableRow>
          </TableBody>
        </Table>
      </OrderDetailSection>

      <OrderDetailSection :title="t('ordersPage.detail.customsDocuments')">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <p class="text-[14px] text-muted-foreground">{{ t('ordersPage.detail.customsDescription') }}</p>
          <Button
            variant="outline"
            size="sm"
            :disabled="exportingCustoms || !currentOrder.items?.length"
            @click="emit('export-customs')"
          >
 <Download :class="['size-3.5', exportingCustoms ? 'animate-pulse': '']" />
            {{ exportingCustoms ? t('ordersPage.detail.generating') : t('ordersPage.detail.downloadCustomsDocuments') }}
          </Button>
        </div>
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>{{ t('ordersPage.detail.productName') }}</TableHead>
              <TableHead>{{ t('ordersPage.detail.hsCode') }}</TableHead>
              <TableHead>{{ t('ordersPage.detail.cnCode') }}</TableHead>
              <TableHead>{{ t('ordersPage.detail.countryOfOrigin') }}</TableHead>
              <TableHead>{{ t('ordersPage.detail.customsDescriptionColumn') }}</TableHead>
              <TableHead class="text-right">{{ t('ordersPage.detail.declaredValue') }}</TableHead>
              <TableHead>{{ t('ordersPage.detail.status') }}</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableEmpty v-if="!currentOrder.items?.length" :colspan="7">{{ t('ordersPage.detail.noCustomsDocuments') }}</TableEmpty>
            <TableRow v-for="item in currentOrder.items || []" :key="`customs-${item.id || item.sku}`">
 <TableCell class="max-w-40 truncate font-medium" :title="item.product_name || undefined">{{ item.product_name || '-'}}</TableCell>
 <TableCell class="font-mono text-[14px]">{{ item.hs_code || '-'}}</TableCell>
 <TableCell class="font-mono text-[14px]">{{ item.cn_code || '-'}}</TableCell>
 <TableCell class="font-mono text-[14px]">{{ item.country_of_origin || '-'}}</TableCell>
 <TableCell class="max-w-52 truncate text-[14px]" :title="item.customs_description || undefined">{{ item.customs_description || '-'}}</TableCell>
              <TableCell class="min-w-52">
                <div v-if="canEdit" class="flex items-center gap-2">
                  <Input
                    v-model="declaredValueDrafts[customsKey(item)]"
                    type="number"
                    min="0"
                    step="0.01"
                    class="w-32"
                    :placeholder="t('ordersPage.detail.notEntered')"
                    :disabled="isSavingCustomsItem(item)"
                  />
                  <Button
                    variant="outline"
                    size="icon"
                    class="size-8 shrink-0"
                    :disabled="!canSaveCustomsItem(item)"
                    :title="t('ordersPage.detail.saveDeclaredValue')"
                    :aria-label="t('ordersPage.detail.saveDeclaredValueForProduct', { product: item.product_name || t('ordersPage.detail.productName') })"
                    @click="saveCustomsItem(item)"
                  >
 <Save :class="['size-3.5', isSavingCustomsItem(item) ? 'animate-pulse': '']" />
                  </Button>
                </div>
                <span v-else class="font-mono text-[14px]">{{ formatDeclaredValue(item.declared_value) }}</span>
              </TableCell>
              <TableCell>
                <div class="flex items-center gap-2">
                  <Checkbox
                    :model-value="declaredValueConfirmed(item)"
                    :disabled="!canEdit || isSavingCustomsItem(item)"
                    :aria-label="t('ordersPage.detail.confirmDeclaredValue', { product: item.product_name || t('ordersPage.detail.productName') })"
                    @update:model-value="setDeclaredValueConfirmed(item, $event)"
                  />
                  <AdminStatusBadge :tone="declaredValueConfirmed(item) ? 'green' : 'amber'">
                    {{ declaredValueConfirmed(item) ? t('ordersPage.detail.declaredValueSaved') : t('ordersPage.detail.declaredValuePending') }}
                  </AdminStatusBadge>
                </div>
              </TableCell>
            </TableRow>
          </TableBody>
        </Table>
      </OrderDetailSection>

      <OrderDetailSection :title="t('ordersPage.detail.amountBreakdown')">
        <dl class="ml-auto max-w-md space-y-2 text-sm">
          <AmountRow :label="t('ordersPage.detail.goodsSubtotal')" :value="currentOrder.subtotal_amount" />
          <AmountRow :label="t('ordersPage.detail.shippingFee')" :value="currentOrder.shipping_fee" />
          <AmountRow :label="t('ordersPage.detail.tax')" :value="currentOrder.tax_amount" />
          <AmountRow :label="t('ordersPage.detail.discount')" :value="-Number(currentOrder.discount_amount || 0)" />
          <div class="flex items-center justify-between border-t border-dashed pt-3 text-base font-black uppercase">
            <dt>{{ t('ordersPage.detail.orderTotal') }}</dt>
            <dd class="tabular-nums text-primary">¥{{ formatMoney(currentOrder.total_amount) }}</dd>
          </div>
        </dl>
      </OrderDetailSection>
      </TabsContent>

      <TabsContent value="tracking" class="space-y-6">
      <OrderDetailSection :title="t('ordersPage.detail.trackingTimeline')">
        <div class="flex flex-wrap items-center justify-between gap-2 rounded-lg border border-dashed p-3 text-[14px]">
          <span class="text-muted-foreground">{{ t('ordersPage.detail.currentPackage') }}</span>
          <span class="font-mono font-bold">{{ selectedTrackingNumber || t('ordersPage.detail.selectPackageAbove') }}</span>
        </div>
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead class="w-44">{{ t('ordersPage.detail.time') }}</TableHead>
              <TableHead class="w-32">{{ t('ordersPage.detail.status') }}</TableHead>
              <TableHead class="w-40">{{ t('ordersPage.detail.location') }}</TableHead>
              <TableHead>{{ t('ordersPage.detail.eventDescription') }}</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableEmpty v-if="currentTrackingEvents.length === 0" :colspan="4">{{ t('ordersPage.detail.noTrackingEvents') }}</TableEmpty>
            <TableRow v-for="event in currentTrackingEvents" :key="event.id || `${event.tracking_number}-${event.event_time}-${event.status}`">
              <TableCell class="font-mono text-[14px] text-muted-foreground">{{ formatDate(event.event_time) }}</TableCell>
              <TableCell><AdminStatusBadge tone="blue">{{ event.status || '-' }}</AdminStatusBadge></TableCell>
 <TableCell class="text-[14px]">{{ event.location || '-'}}</TableCell>
 <TableCell class="text-[14px]">{{ event.description || '-'}}</TableCell>
            </TableRow>
          </TableBody>
        </Table>
      </OrderDetailSection>
      </TabsContent>

      <TabsContent value="disputes" class="space-y-4">
        <div v-if="disputeAnalysisLoading" class="rounded-lg border border-dashed p-6 text-center text-sm text-muted-foreground">
          {{ t('ordersPage.detail.disputeAnalysisLoading') }}
        </div>
        <div v-else-if="!disputeAnalysis?.disputes?.length" class="rounded-lg border border-dashed p-6 text-center text-sm text-muted-foreground">
          {{ t('ordersPage.detail.noDisputes') }}
        </div>
        <div v-else class="space-y-4">
          <div class="grid gap-2 sm:grid-cols-4">
            <div class="rounded-lg border bg-muted/30 p-3">
              <div class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">{{ t('ordersPage.detail.totalDisputes') }}</div>
              <div class="mt-1 font-mono text-lg font-black">{{ disputeAnalysis.summary?.total || 0 }}</div>
            </div>
            <div class="rounded-lg border bg-muted/30 p-3">
              <div class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">{{ t('ordersPage.detail.needsResponse') }}</div>
              <div class="mt-1 font-mono text-lg font-black text-rose-600">{{ disputeAnalysis.summary?.needs_response || 0 }}</div>
            </div>
            <div class="rounded-lg border bg-muted/30 p-3">
              <div class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">{{ t('ordersPage.detail.likelyMistake') }}</div>
              <div class="mt-1 font-mono text-lg font-black text-amber-600">{{ disputeAnalysis.summary?.likely_mistake || 0 }}</div>
            </div>
            <div class="rounded-lg border bg-muted/30 p-3">
              <div class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">{{ t('ordersPage.detail.evidenceBlocker') }}</div>
              <div class="mt-1 font-mono text-lg font-black">{{ disputeAnalysis.summary?.evidence_blocked || 0 }}</div>
            </div>
          </div>

          <div
            v-for="dispute in disputeAnalysis.disputes"
            :key="`${dispute.provider}-${dispute.dispute_id}`"
            class="rounded-lg border border-dashed p-4"
          >
            <div class="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
              <div class="min-w-0">
                <div class="flex flex-wrap items-center gap-2">
                  <AdminStatusBadge :tone="dispute.provider === 'paypal' ? 'blue' : 'gray'">{{ providerLabel(dispute.provider) }}</AdminStatusBadge>
                  <AdminStatusBadge :tone="disputeStatusTone(dispute)">{{ dispute.status || '-' }}</AdminStatusBadge>
                  <AdminStatusBadge :tone="assessmentTone(dispute.mistake_assessment?.level)">
                    {{ dispute.mistake_assessment?.label || t('ordersPage.detail.assessmentPending') }}
                  </AdminStatusBadge>
                </div>
 <div class="mt-2 break-all font-mono text-[14px] font-bold">{{ dispute.provider_dispute_id || '-'}}</div>
 <p class="mt-1 text-[14px] text-muted-foreground">{{ dispute.suggested_action || dispute.mistake_assessment?.reason || '-'}}</p>
              </div>
              <div class="flex shrink-0 gap-2">
                <Button
                  variant="outline"
                  size="sm"
                  class="rounded-full"
                  @click="emit('open-payment-workbench', dispute)"
                >
                  <CreditCard class="size-3.5" />
                  {{ t('ordersPage.detail.evidenceWorkbench') }}
                </Button>
                <Button
                  size="sm"
                  class="rounded-full"
                  :disabled="!dispute.contact_draft?.can_send"
                  @click="emit('contact-dispute', dispute)"
                >
                  <Mail class="size-3.5" />
                  {{ t('ordersPage.detail.writeEmail') }}
                </Button>
              </div>
            </div>

            <dl class="mt-4 grid overflow-hidden rounded-lg border text-[14px] sm:grid-cols-3">
              <DetailItem :label="t('ordersPage.detail.amount')">{{ disputeMoney(dispute.amount_minor, dispute.currency) }}</DetailItem>
              <DetailItem :label="t('ordersPage.detail.reason')">{{ dispute.reason || '-' }}</DetailItem>
              <DetailItem :label="t('ordersPage.detail.deadlineOrSubmitted')">{{ disputeDeadline(dispute) }}</DetailItem>
              <DetailItem :label="t('ordersPage.detail.customerEmail')">{{ dispute.customer_email || '-' }}</DetailItem>
              <DetailItem :label="t('ordersPage.detail.trackingNumber')">{{ dispute.tracking_number || '-' }}</DetailItem>
              <DetailItem :label="t('ordersPage.detail.evidenceCompleteness')">
                {{ dispute.evidence_summary?.ready_count || 0 }}/{{ dispute.evidence_summary?.total_count || 0 }}
                <span v-if="dispute.evidence_summary?.blocker_count" class="text-rose-600">，{{ t('ordersPage.detail.blockersCount', { count: dispute.evidence_summary.blocker_count }) }}</span>
              </DetailItem>
            </dl>

            <div v-if="dispute.submission_blockers?.length" class="mt-3 rounded-lg border border-rose-500/20 bg-rose-500/5 p-3">
              <div class="text-[14px] font-black uppercase tracking-widest text-rose-700">{{ t('ordersPage.detail.submissionBlockers') }}</div>
              <ul class="mt-2 space-y-1 text-[14px] text-rose-700">
                <li v-for="blocker in dispute.submission_blockers" :key="blocker">{{ blocker }}</li>
              </ul>
            </div>
          </div>
        </div>
      </TabsContent>

      <TabsContent value="notes" class="space-y-6">
      <OrderDetailSection :title="t('ordersPage.detail.notes')">
        <div class="space-y-4">
          <div>
            <span class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/70 block">{{ t('ordersPage.detail.customerNote') }}</span>
 <p class="mt-1 text-sm">{{ currentOrder.customer_note || '-'}}</p>
          </div>
          <div>
            <Label for="admin-note">{{ t('ordersPage.detail.adminNote') }}</Label>
            <Textarea id="admin-note" v-model="adminNoteModel" class="mt-2 min-h-24" :placeholder="t('ordersPage.detail.adminNotePlaceholder')" />
            <Button
              v-if="canEdit"
              size="sm"
              class="mt-2 rounded-full"
              @click="emit('update-note')"
            >
              {{ t('ordersPage.detail.saveNote') }}
            </Button>
          </div>
        </div>
      </OrderDetailSection>
      </TabsContent>
    </Tabs>
  </DialogContent>
</template>

<script setup lang="ts">
import { computed, defineComponent, h, reactive, ref, watch } from 'vue'
import { CreditCard, Download, Mail, RefreshCw, RotateCcw, Save } from '@lucide/vue'
import { toast } from 'vue-sonner'
import AdminStatusBadge from '@/components/admin/AdminStatusBadge.vue'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import {
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Label } from '@/components/ui/label'
import { Input } from '@/components/ui/input'
import { Table, TableBody, TableCell, TableEmpty, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { Textarea } from '@/components/ui/textarea'
import { formatMinorMoney } from '@/lib/dashboardPresentation'
import { paymentRiskApi } from '@/api/paymentRisk'
import { useAdminI18n } from '@/i18n'
import type {
  OrderDateFormatter,
  OrderDisputeAnalysis,
  OrderDisputeCase,
  OrderID,
  OrderItem,
  OrderMoneyFormatter,
  OrderRecord,
  OrderShippingAddressLineResolver,
  OrderShippingNameResolver,
  OrderStatusNameResolver,
  OrderStatusTone,
  OrderStatusToneResolver,
  TrackingEvent,
  TrackingShipment
} from '@/modules/order/orderTypes'

const { t, locale } = useAdminI18n()

const OrderDetailSection = defineComponent({
  props: { title: { type: String, required: true } },
  setup(props, { slots }) {
 return () => h('section', { class: 'space-y-3 border-t border-dashed pt-5 first:border-t-0 first:pt-0'}, [
 h('h3', { class: 'text-sm font-black tracking-tighter uppercase text-foreground'}, props.title),
      slots.default?.(),
    ])
  },
})

const DetailItem = defineComponent({
  props: { label: { type: String, required: true } },
  setup(props, { slots, attrs }) {
    return () => h('div', { ...attrs, class: ['border-b p-3 last:border-b-0 sm:border-r sm:last:border-r-0', attrs.class] }, [
 h('dt', { class: 'text-[14px] font-black uppercase tracking-widest text-muted-foreground/70 block'}, props.label),
 h('dd', { class: 'mt-1 text-[14px] font-bold'}, slots.default?.()),
    ])
  },
})

const AmountRow = defineComponent({
  props: {
    label: { type: String, required: true },
    value: { type: [String, Number], default: 0 },
  },
  setup(props) {
 return () => h('div', { class: 'flex items-center justify-between'}, [
 h('dt', { class: 'text-muted-foreground'}, props.label),
 h('dd', { class: 'tabular-nums'}, `¥${Number(props.value || 0).toFixed(2)}`),
    ])
  },
})

const props = withDefaults(defineProps<{
  currentOrder?: OrderRecord | null
  currentTrackingEvents?: TrackingEvent[]
  currentTrackingShipments?: TrackingShipment[]
  selectedTrackingNumber?: string
  disputeAnalysis?: OrderDisputeAnalysis | null
  disputeAnalysisLoading?: boolean
  adminNote?: string
  syncingTracking?: boolean
  savingCustomsItemId?: OrderID | null
  exportingCustoms?: boolean
  canEdit?: boolean
  orderStatusName: OrderStatusNameResolver
  orderStatusTone: OrderStatusToneResolver
  paymentStatusName: OrderStatusNameResolver
  paymentStatusTone: OrderStatusToneResolver
  shippingStatusName: OrderStatusNameResolver
  shippingStatusTone: OrderStatusToneResolver
  trackingSyncStatusName: OrderStatusNameResolver
  trackingSyncStatusTone: OrderStatusToneResolver
  trackingRegistrationStatusName: OrderStatusNameResolver
  formatDate: OrderDateFormatter
  formatMoney: OrderMoneyFormatter
  shippingName: OrderShippingNameResolver
  shippingAddressLine: OrderShippingAddressLineResolver
}>(), {
  currentOrder: null,
  currentTrackingEvents: () => [],
  currentTrackingShipments: () => [],
  selectedTrackingNumber: '',
  disputeAnalysis: null,
  disputeAnalysisLoading: false,
  adminNote: '',
  syncingTracking: false,
  savingCustomsItemId: null,
  exportingCustoms: false,
  canEdit: false
})

const emit = defineEmits<{
  (event: 'update:adminNote', value: string): void
  (event: 'sync-tracking'): void
  (event: 'select-tracking', trackingNumber: string): void
  (event: 'update-note'): void
  (event: 'update-customs', orderItemId: OrderID, declaredValue: number | null, declaredValueConfirmed: boolean): void
  (event: 'export-customs'): void
  (event: 'create-after-sales'): void
  (event: 'contact-dispute', dispute: OrderDisputeCase): void
  (event: 'open-payment-workbench', dispute: OrderDisputeCase): void
}>()

const adminNoteModel = computed<string>({
  get: () => props.adminNote,
  set: (value: string) => emit('update:adminNote', value),
})

const fxBackfill = reactive({
  base_currency: 'USD',
  order_currency: '',
  rate_decimal: '',
  source: 'admin_backfill',
  captured_at: '',
})
const fxBackfillSaving = ref(false)
const fxBackfillResult = ref('')

const historicalFXBackfillVisible = computed(() => {
  const currency = String(props.currentOrder?.currency || '').trim().toUpperCase()
  return Boolean(currency && currency !== 'USD')
})

const localDateTimeValue = (value?: string | null): string => {
  if (!value) return ''
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return ''
  const pad = (number: number): string => String(number).padStart(2, '0')
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}T${pad(date.getHours())}:${pad(date.getMinutes())}`
}

const initializeFXBackfill = (order?: OrderRecord | null): void => {
  const currency = String(order?.currency || '').trim().toUpperCase()
  fxBackfill.order_currency = currency
  fxBackfill.captured_at = localDateTimeValue(order?.created_at)
  fxBackfill.rate_decimal = ''
  fxBackfillResult.value = ''
}

watch(() => props.currentOrder, initializeFXBackfill, { immediate: true })

const backfillHistoricalFXSnapshot = async (): Promise<void> => {
  if (!props.currentOrder?.id || !historicalFXBackfillVisible.value || fxBackfillSaving.value) return
  if (!fxBackfill.rate_decimal.trim() || !fxBackfill.source.trim() || !fxBackfill.captured_at) {
    toast.error(t('ordersPage.detail.fxRateRequired'))
    return
  }
  fxBackfillSaving.value = true
  try {
    const result = await paymentRiskApi.backfillHistoricalFXSnapshot(props.currentOrder.id, {
      base_currency: fxBackfill.base_currency.trim().toUpperCase(),
      order_currency: fxBackfill.order_currency.trim().toUpperCase(),
      rate_decimal: fxBackfill.rate_decimal.trim(),
      source: fxBackfill.source.trim(),
      captured_at: new Date(fxBackfill.captured_at).toISOString(),
    })
    fxBackfillResult.value = result?.snapshot?.captured_at
      ? props.formatDate(result.snapshot.captured_at)
      : t('ordersPage.detail.saved')
    toast.success(t('ordersPage.detail.snapshotSaved'))
  } catch (error) {
    toast.error(error instanceof Error ? error.message : t('ordersPage.detail.snapshotSaveFailed'))
  } finally {
    fxBackfillSaving.value = false
  }
}

const canCreateAfterSales = computed(() => {
  const order = props.currentOrder
  const status = String(order?.status || '').trim().toLowerCase()
  const paymentStatus = String(order?.payment_status || '').trim().toLowerCase()
  return Boolean(
    props.canEdit &&
    paymentStatus === 'paid' &&
    ['paid', 'processing', 'shipped', 'completed'].includes(status) &&
    order?.items?.some((item) => item.id != null && Number(item.quantity || 0) > 0),
  )
})

const declaredValueDrafts = reactive<Record<string, string>>({})
const declaredValueConfirmedDrafts = reactive<Record<string, boolean>>({})

const customsKey = (item: OrderItem): string => String(item.id ?? item.sku ?? item.product_name ?? '')

const hasConfigurationSnapshot = (item: OrderItem): boolean => {
  const snapshot = item.configuration_snapshot
  if (snapshot == null) return false
  if (typeof snapshot === 'string') return snapshot.trim() !== '' && snapshot.trim() !== '{}'
  return typeof snapshot === 'object' ? Object.keys(snapshot as Record<string, unknown>).length > 0 : true
}

const formatConfigurationSnapshot = (snapshot: unknown): string => {
  if (snapshot == null) return ''
  if (typeof snapshot === 'string') {
    try {
      return JSON.stringify(JSON.parse(snapshot), null, 2)
    } catch {
      return snapshot
    }
  }
  try {
    return JSON.stringify(snapshot, null, 2)
  } catch {
    return String(snapshot)
  }
}

const initializeCustomsDrafts = (order?: OrderRecord | null): void => {
  Object.keys(declaredValueDrafts).forEach((key) => delete declaredValueDrafts[key])
  Object.keys(declaredValueConfirmedDrafts).forEach((key) => delete declaredValueConfirmedDrafts[key])
  for (const item of order?.items || []) {
    const key = customsKey(item)
    declaredValueDrafts[key] = item.declared_value == null ? '' : String(item.declared_value)
    declaredValueConfirmedDrafts[key] = Boolean(item.declared_value_confirmed)
  }
}

watch(() => props.currentOrder, initializeCustomsDrafts, { immediate: true })

const isSavingCustomsItem = (item: OrderItem): boolean => (
  props.savingCustomsItemId != null && String(props.savingCustomsItemId) === String(item.id)
)

const declaredValueConfirmed = (item: OrderItem): boolean => (
  declaredValueConfirmedDrafts[customsKey(item)] ?? Boolean(item.declared_value_confirmed)
)

const setDeclaredValueConfirmed = (item: OrderItem, value: boolean | 'indeterminate'): void => {
  declaredValueConfirmedDrafts[customsKey(item)] = value === true
}

const canSaveCustomsItem = (item: OrderItem): boolean => {
  if (!item.id || isSavingCustomsItem(item)) return false
  const raw = (declaredValueDrafts[customsKey(item)] || '').trim()
  if (raw === '') return !declaredValueConfirmed(item)
  const value = Number(raw)
  return Number.isFinite(value) && value >= 0
}

const saveCustomsItem = (item: OrderItem): void => {
  if (!canSaveCustomsItem(item)) return
  const raw = (declaredValueDrafts[customsKey(item)] || '').trim()
  const declaredValue = raw === '' ? null : Number(raw)
  emit('update-customs', item.id as OrderID, declaredValue, declaredValueConfirmed(item))
}

const providerLabel = (provider?: string | null): string => provider === 'paypal' ? 'PayPal' : 'Stripe'

const disputeStatusTone = (dispute: OrderDisputeCase): OrderStatusTone => {
  const status = String(dispute.status || '').toLowerCase()
  if (dispute.needs_response) return 'coral'
  if (['won', 'resolved', 'closed'].includes(status)) return 'green'
  if (status.includes('review')) return 'blue'
  if (status === 'lost') return 'amber'
  return 'gray'
}

const assessmentTone = (level?: string | null): OrderStatusTone => {
  if (level === 'likely_mistake') return 'amber'
  if (level === 'resolved') return 'green'
  if (level === 'evidence_gap' || level === 'no_email' || level === 'unlinked_order') return 'coral'
  return 'gray'
}

const disputeMoney = (amount?: number | string | null, currency?: string | null): string => formatMinorMoney(amount, currency, locale.value)

const formatDeclaredValue = (value?: number | string | null): string => {
  if (value == null || value === '') return t('ordersPage.detail.notEntered')
  const amount = Number(value)
  return Number.isFinite(amount) ? amount.toFixed(2) : t('ordersPage.detail.notEntered')
}

const disputeDeadline = (dispute: OrderDisputeCase): string => {
  if (dispute.evidence_submitted_at) return t('ordersPage.detail.submittedAt', { date: props.formatDate(dispute.evidence_submitted_at) })
  if (dispute.evidence_due_at) return props.formatDate(dispute.evidence_due_at)
  return '-'
}
</script>

