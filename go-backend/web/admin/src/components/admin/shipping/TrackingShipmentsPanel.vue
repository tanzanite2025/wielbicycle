<template>
  <div class="space-y-3">
    <div class="flex flex-wrap items-end justify-between gap-3">
      <div>
        <h2 class="text-sm font-black tracking-tighter uppercase">{{ t('shippingTracking.title') }}</h2>
        <p class="mt-1 text-[14px] text-muted-foreground">{{ t('shippingTracking.description') }}</p>
      </div>
      <div class="flex flex-wrap gap-2">
        <Button variant="outline" size="sm" :disabled="loading.trackingShipments" @click="fetchTrackingShipments">
          <RefreshCw :class="['size-3.5', { 'animate-spin': loading.trackingShipments }]" />
          {{ t('shippingTracking.refreshTasks') }}
        </Button>
        <Button v-if="canEdit" size="sm" :disabled="syncingDueTrackingShipments" @click="syncDueTrackingShipments">
          <RefreshCw :class="['size-3.5', { 'animate-spin': syncingDueTrackingShipments }]" />
          {{ t('shippingTracking.syncDueTasks') }}
        </Button>
      </div>
    </div>

    <section class="grid gap-3 md:grid-cols-3 xl:grid-cols-6">
      <div v-for="item in trackingShipmentStatusCards" :key="item.key" class="rounded-lg border bg-card p-3">
        <p class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">{{ item.label }}</p>
        <p class="mt-1 text-2xl font-black tabular-nums">{{ item.value }}</p>
      </div>
    </section>

    <section class="rounded-lg border bg-card p-3 shadow-xs">
      <div class="flex flex-wrap items-start justify-between gap-3">
        <div>
          <div class="flex flex-wrap items-center gap-2">
            <h3 class="text-sm font-black tracking-tighter uppercase">{{ t('shippingTracking.automaticPoller') }}</h3>
            <AdminStatusBadge :tone="trackingPollingState.enabled ? (trackingPollingState.running ? 'blue' : 'green') : 'gray'">
              {{ trackingPollingState.enabled ? (trackingPollingState.running ? t('shippingTracking.running') : t('shippingTracking.enabled')) : t('shippingTracking.disabled') }}
            </AdminStatusBadge>
          </div>
          <p class="mt-1 text-[14px] text-muted-foreground">
            {{ t('shippingTracking.schedulerDescription') }}
          </p>
        </div>
        <Button variant="outline" size="sm" :disabled="loading.trackingPolling" @click="fetchTrackingPollingState">
          <RefreshCw :class="['size-3.5', { 'animate-spin': loading.trackingPolling }]" />
          {{ t('shippingTracking.refreshPollingStatus') }}
        </Button>
      </div>

      <div class="mt-3 grid gap-3 md:grid-cols-2 xl:grid-cols-4">
        <div class="rounded-md border bg-muted/25 p-3">
          <p class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">{{ t('shippingTracking.policy') }}</p>
          <p class="mt-1 text-[14px] font-bold">{{ t('shippingTracking.interval', { value: trackingPollingIntervalLabel }) }}</p>
          <p class="mt-0.5 text-[14px] text-muted-foreground">{{ t('shippingTracking.perBatch', { count: trackingPollingState.batch_limit || 0 }) }}</p>
        </div>
        <div class="rounded-md border bg-muted/25 p-3">
          <p class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">{{ t('shippingTracking.lastRun') }}</p>
          <p class="mt-1 font-mono text-[14px]">{{ formatDate(trackingPollingState.last_started_at) }}</p>
          <p class="mt-0.5 text-[14px] text-muted-foreground">{{ t('shippingTracking.endedAt', { date: formatDate(trackingPollingState.last_finished_at) }) }}</p>
        </div>
        <div class="rounded-md border bg-muted/25 p-3">
          <p class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">{{ t('shippingTracking.result') }}</p>
          <p class="mt-1 text-[14px] font-bold">
            {{ t('shippingTracking.matched', { count: trackingPollingState.last_matched || 0 }) }} / {{ t('shippingTracking.succeeded', { count: trackingPollingState.last_synced || 0 }) }} / {{ t('shippingTracking.failed', { count: trackingPollingState.last_failed || 0 }) }}
          </p>
          <p class="mt-0.5 text-[14px] text-muted-foreground">{{ t('shippingTracking.duration', { value: trackingPollingDurationLabel }) }}</p>
        </div>
        <div class="rounded-md border bg-muted/25 p-3">
          <p class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">{{ t('shippingTracking.error') }}</p>
 <p class="mt-1 line-clamp-2 text-[14px]" :class="trackingPollingState.last_error ? 'text-destructive': 'text-muted-foreground'">
            {{ trackingPollingState.last_error || trackingPollingLastItemError || t('shippingTracking.noError') }}
          </p>
        </div>
      </div>
    </section>

    <section class="rounded-lg border bg-card p-3 shadow-xs">
      <div class="flex flex-wrap items-start justify-between gap-3">
        <div>
          <div class="flex flex-wrap items-center gap-2">
            <h3 class="text-sm font-black tracking-tighter uppercase">{{ t('shippingTracking.webhookPush') }}</h3>
            <AdminStatusBadge :tone="trackingWebhookState.last_accepted ? 'green' : (trackingWebhookState.last_error ? 'coral' : 'gray')">
              {{ trackingWebhookState.last_accepted ? t('shippingTracking.lastSucceeded') : (trackingWebhookState.last_error ? t('shippingTracking.lastFailed') : t('shippingTracking.noCallback')) }}
            </AdminStatusBadge>
          </div>
          <p class="mt-1 text-[14px] text-muted-foreground">
            {{ t('shippingTracking.webhookDescription') }}
          </p>
        </div>
        <Button variant="outline" size="sm" :disabled="loading.trackingWebhook" @click="fetchTrackingWebhookState">
          <RefreshCw :class="['size-3.5', { 'animate-spin': loading.trackingWebhook }]" />
          {{ t('shippingTracking.refreshWebhookStatus') }}
        </Button>
      </div>

      <div class="mt-3 grid gap-3 md:grid-cols-2 xl:grid-cols-4">
        <div class="rounded-md border bg-muted/25 p-3">
          <p class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">{{ t('shippingTracking.lastReceived') }}</p>
          <p class="mt-1 font-mono text-[14px]">{{ formatDate(trackingWebhookState.last_received_at) }}</p>
 <p class="mt-0.5 text-[14px] text-muted-foreground">HTTP {{ trackingWebhookState.last_http_status || '-'}} / {{ trackingWebhookDurationLabel }}</p>
        </div>
        <div class="rounded-md border bg-muted/25 p-3">
          <p class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">{{ t('shippingTracking.signature') }}</p>
          <p class="mt-1 text-[14px] font-bold">{{ trackingWebhookSignatureLabel }}</p>
 <p class="mt-0.5 text-[14px] text-muted-foreground">Provider {{ trackingWebhookState.last_provider_code || '-'}}</p>
        </div>
        <div class="rounded-md border bg-muted/25 p-3">
          <p class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">{{ t('shippingTracking.shipmentMatched') }}</p>
 <p class="mt-1 font-mono text-[14px]">{{ trackingWebhookState.last_tracking_number || '-'}}</p>
          <p class="mt-0.5 text-[14px] text-muted-foreground">
            {{ t('shippingTracking.orderId', { orderId: trackingWebhookState.last_order_id || '-' }) }} / {{ trackingWebhookState.last_carrier_code || '-' }} / {{ t('shippingTracking.eventCount', { count: trackingWebhookState.last_event_count || 0 }) }}
          </p>
        </div>
        <div class="rounded-md border bg-muted/25 p-3">
          <p class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">{{ t('shippingTracking.error') }}</p>
 <p class="mt-1 line-clamp-2 text-[14px]" :class="trackingWebhookState.last_error ? 'text-destructive': 'text-muted-foreground'">
            {{ trackingWebhookState.last_error || t('shippingTracking.noError') }}
          </p>
        </div>
      </div>
    </section>

    <section class="rounded-lg border bg-card p-3 shadow-xs">
      <div class="grid gap-3 lg:grid-cols-6">
        <label class="block space-y-1">
          <span class="block text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">{{ t('shippingTracking.syncStatus') }}</span>
          <Select v-model="filters.sync_status">
            <SelectTrigger class="h-9 w-full"><SelectValue /></SelectTrigger>
            <SelectContent>
              <SelectItem value="all">{{ t('shippingTracking.allSyncStatuses') }}</SelectItem>
              <SelectItem value="pending">{{ t('shippingTracking.pendingSync') }}</SelectItem>
              <SelectItem value="syncing">{{ t('shippingTracking.syncing') }}</SelectItem>
              <SelectItem value="synced">{{ t('shippingTracking.synced') }}</SelectItem>
              <SelectItem value="failed">{{ t('shippingTracking.syncFailed') }}</SelectItem>
            </SelectContent>
          </Select>
        </label>

        <label class="block space-y-1">
          <span class="block text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">{{ t('shippingTracking.registrationStatus') }}</span>
          <Select v-model="filters.registration_status">
            <SelectTrigger class="h-9 w-full"><SelectValue /></SelectTrigger>
            <SelectContent>
              <SelectItem value="all">{{ t('shippingTracking.allRegistrationStatuses') }}</SelectItem>
              <SelectItem value="pending">{{ t('shippingTracking.pendingRegistration') }}</SelectItem>
              <SelectItem value="registered">{{ t('shippingTracking.registered') }}</SelectItem>
              <SelectItem value="failed">{{ t('shippingTracking.registrationFailed') }}</SelectItem>
            </SelectContent>
          </Select>
        </label>

        <label class="block space-y-1">
          <span class="block text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">{{ t('shippingTracking.provider') }}</span>
          <Select v-model="filters.provider_id">
            <SelectTrigger class="h-9 w-full"><SelectValue /></SelectTrigger>
            <SelectContent>
              <SelectItem value="all">{{ t('shippingTracking.allProviders') }}</SelectItem>
              <SelectItem v-for="provider in trackingProvidersList" :key="provider.id" :value="String(provider.id)">
                {{ provider.provider_name }} / {{ provider.provider_code }}
              </SelectItem>
            </SelectContent>
          </Select>
        </label>

        <label class="block space-y-1">
          <span class="block text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">{{ t('shippingTracking.carrier') }}</span>
          <Select v-model="filters.carrier_id" @update:model-value="handleCarrierFilterChange">
            <SelectTrigger class="h-9 w-full"><SelectValue /></SelectTrigger>
            <SelectContent>
              <SelectItem value="all">{{ t('shippingTracking.allCarriers') }}</SelectItem>
              <SelectItem v-for="carrier in carriersList" :key="carrier.id" :value="String(carrier.id)">
                {{ carrier.name }} / {{ carrier.code }}
              </SelectItem>
            </SelectContent>
          </Select>
        </label>

        <label class="block space-y-1">
          <span class="block text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">{{ t('shippingTracking.service') }}</span>
          <Select v-model="filters.carrier_service_id">
            <SelectTrigger class="h-9 w-full"><SelectValue /></SelectTrigger>
            <SelectContent>
              <SelectItem value="all">{{ t('shippingTracking.allServices') }}</SelectItem>
              <SelectItem v-for="service in filteredCarrierServices" :key="service.id" :value="String(service.id)">
                {{ service.service_name }} / {{ service.service_code }}
              </SelectItem>
            </SelectContent>
          </Select>
        </label>

        <label class="block space-y-1">
          <span class="block text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">{{ t('shippingTracking.scope') }}</span>
          <Select v-model="filters.due_only">
            <SelectTrigger class="h-9 w-full"><SelectValue /></SelectTrigger>
            <SelectContent>
              <SelectItem value="all">{{ t('shippingTracking.allTasks') }}</SelectItem>
              <SelectItem value="true">{{ t('shippingTracking.dueTasksOnly') }}</SelectItem>
            </SelectContent>
          </Select>
        </label>
      </div>

      <div class="mt-3 grid gap-3 lg:grid-cols-[1fr_12rem_12rem_auto]">
        <label class="block space-y-1">
          <span class="block text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">{{ t('shippingTracking.keyword') }}</span>
          <Input
            v-model="filters.keyword"
            class="h-9"
            :placeholder="t('shippingTracking.keywordPlaceholder')"
            @keyup.enter="fetchTrackingShipments"
          />
        </label>

        <label class="block space-y-1">
          <span class="block text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">{{ t('shippingTracking.enabledFilter') }}</span>
          <Select v-model="filters.enabled">
            <SelectTrigger class="h-9 w-full"><SelectValue /></SelectTrigger>
            <SelectContent>
              <SelectItem value="all">{{ t('shippingTracking.all') }}</SelectItem>
              <SelectItem value="true">{{ t('shippingTracking.enabledOnly') }}</SelectItem>
              <SelectItem value="false">{{ t('shippingTracking.disabledOnly') }}</SelectItem>
            </SelectContent>
          </Select>
        </label>

        <label class="block space-y-1">
          <span class="block text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">{{ t('shippingTracking.limit') }}</span>
          <Select v-model="filters.limit">
            <SelectTrigger class="h-9 w-full"><SelectValue /></SelectTrigger>
            <SelectContent>
              <SelectItem value="50">{{ t('shippingTracking.latestCount', { count: 50 }) }}</SelectItem>
              <SelectItem value="100">{{ t('shippingTracking.latestCount', { count: 100 }) }}</SelectItem>
              <SelectItem value="200">{{ t('shippingTracking.latestCount', { count: 200 }) }}</SelectItem>
              <SelectItem value="500">{{ t('shippingTracking.latestCount', { count: 500 }) }}</SelectItem>
            </SelectContent>
          </Select>
        </label>

        <div class="flex items-end gap-2">
          <Button variant="outline" size="sm" class="h-9" @click="resetFilters">
            {{ t('shippingTracking.reset') }}
          </Button>
          <Button size="sm" class="h-9" :disabled="loading.trackingShipments" @click="fetchTrackingShipments">
            {{ t('shippingTracking.applyFilters') }}
          </Button>
        </div>
      </div>
    </section>

    <AdminTablePanel :loading="loading.trackingShipments">
      <Table class="min-w-[1360px]">
        <TableHeader>
          <TableRow>
            <TableHead class="w-24">{{ t('shippingTracking.order') }}</TableHead>
            <TableHead>{{ t('shippingTracking.trackingNumber') }}</TableHead>
            <TableHead>{{ t('shippingTracking.providerColumn') }}</TableHead>
            <TableHead>{{ t('shippingTracking.carrierAndService') }}</TableHead>
            <TableHead class="w-28">{{ t('shippingTracking.syncStatus') }}</TableHead>
            <TableHead class="w-24 text-right">{{ t('shippingTracking.events') }}</TableHead>
            <TableHead class="w-40">{{ t('shippingTracking.lastSyncColumn') }}</TableHead>
            <TableHead class="w-40">{{ t('shippingTracking.nextSync') }}</TableHead>
            <TableHead>{{ t('shippingTracking.error') }}</TableHead>
            <TableHead class="w-52 text-right">{{ t('shippingTracking.actions') }}</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableEmpty v-if="trackingShipments.length === 0" :colspan="10">
            <div class="flex flex-col items-center text-muted-foreground">
              <Radar class="mb-2 size-7 opacity-55" />
              <span class="text-[14px]">{{ t('shippingTracking.noTasks') }}</span>
            </div>
          </TableEmpty>
          <TableRow v-for="shipment in trackingShipments" :key="shipment.id">
            <TableCell class="font-mono text-[14px] font-bold">#{{ shipment.order_id }}</TableCell>
            <TableCell>
 <span class="block font-mono text-[14px] font-bold">{{ shipment.tracking_number || '-'}}</span>
 <span class="block font-mono text-[14px] text-muted-foreground/70">{{ shipment.provider_carrier_code || '-'}}</span>
            </TableCell>
            <TableCell>
              <span class="block font-bold text-[14px]">{{ trackingShipmentProviderName(shipment) }}</span>
              <AdminStatusBadge :tone="trackingShipmentRegistrationTone(shipment.registration_status)" class="mt-1">
                {{ trackingShipmentRegistrationLabel(shipment.registration_status) }}
              </AdminStatusBadge>
            </TableCell>
            <TableCell>
              <span class="block text-[14px] font-bold">{{ trackingShipmentCarrierLabel(shipment) }}</span>
              <span class="block text-[14px] text-muted-foreground/70">{{ trackingShipmentServiceLabel(shipment) }}</span>
            </TableCell>
            <TableCell>
              <AdminStatusBadge :tone="trackingShipmentStatusTone(shipment.sync_status)">
                {{ trackingShipmentStatusLabel(shipment.sync_status) }}
              </AdminStatusBadge>
            </TableCell>
            <TableCell class="text-right font-mono text-[14px] tabular-nums">{{ shipment.event_count || 0 }}</TableCell>
            <TableCell class="font-mono text-[14px] text-muted-foreground">{{ formatDate(shipment.last_synced_at) }}</TableCell>
            <TableCell class="font-mono text-[14px] text-muted-foreground">{{ formatDate(shipment.next_sync_at) }}</TableCell>
 <TableCell class="max-w-80 truncate text-[14px] text-destructive">{{ shipment.last_error || '-'}}</TableCell>
            <TableCell class="text-right">
              <div class="inline-flex items-center gap-1">
                <Button variant="outline" size="sm" :disabled="loading.trackingEvents" @click="openTrackingEvents(shipment)">
                  {{ t('shippingTracking.viewEvents') }}
                </Button>
                <Button
                  v-if="canEdit"
                  variant="outline"
                  size="sm"
                    :disabled="isRegisteringTrackingShipment(shipment) || shipment.registration_status === 'unknown'"
                  @click="registerTrackingShipment(shipment)"
                >
                  <RefreshCw :class="['size-3.5', { 'animate-spin': isRegisteringTrackingShipment(shipment) }]" />
                  {{ t('shippingTracking.register') }}
                </Button>
                <Button
                  v-if="canEdit"
                  variant="outline"
                  size="sm"
                  :disabled="isSyncingTrackingShipment(shipment)"
                  @click="syncTrackingShipment(shipment)"
                >
                  <RefreshCw :class="['size-3.5', { 'animate-spin': isSyncingTrackingShipment(shipment) }]" />
                  {{ t('shippingTracking.sync') }}
                </Button>
              </div>
            </TableCell>
          </TableRow>
        </TableBody>
      </Table>
    </AdminTablePanel>

    <Dialog v-model:open="eventDialogOpen">
      <DialogContent size="xl" class="max-h-[90dvh] overflow-y-auto" @open-auto-focus.prevent>
        <DialogHeader>
          <DialogTitle>{{ t('shippingTracking.eventTimeline') }}</DialogTitle>
          <DialogDescription>
            {{ t('shippingTracking.timelineDescription', { orderId: selectedTrackingShipment?.order_id || '-', trackingNumber: selectedTrackingShipment?.tracking_number || '-' }) }}
          </DialogDescription>
        </DialogHeader>

        <section v-if="selectedTrackingShipment" class="grid gap-3 md:grid-cols-4">
          <div class="rounded-lg border bg-muted/25 p-3">
            <p class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">{{ t('shippingTracking.providerColumn') }}</p>
            <p class="mt-1 text-[14px] font-bold">{{ trackingShipmentProviderName(selectedTrackingShipment) }}</p>
 <p class="mt-0.5 font-mono text-[14px] text-muted-foreground">{{ selectedTrackingShipment.provider_carrier_code || '-'}}</p>
          </div>
          <div class="rounded-lg border bg-muted/25 p-3">
            <p class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">{{ t('shippingTracking.carrier') }}</p>
            <p class="mt-1 text-[14px] font-bold">{{ trackingShipmentCarrierLabel(selectedTrackingShipment) }}</p>
            <p class="mt-0.5 text-[14px] text-muted-foreground">{{ trackingShipmentServiceLabel(selectedTrackingShipment) }}</p>
          </div>
          <div class="rounded-lg border bg-muted/25 p-3">
            <p class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">{{ t('shippingTracking.syncStatus') }}</p>
            <AdminStatusBadge :tone="trackingShipmentStatusTone(selectedTrackingShipment.sync_status)" class="mt-1">
              {{ trackingShipmentStatusLabel(selectedTrackingShipment.sync_status) }}
            </AdminStatusBadge>
            <p class="mt-2 font-mono text-[14px] text-muted-foreground">{{ formatDate(selectedTrackingShipment.last_synced_at) }}</p>
          </div>
          <div class="rounded-lg border bg-muted/25 p-3">
            <p class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">{{ t('shippingTracking.events') }}</p>
            <p class="mt-1 text-2xl font-black tabular-nums">{{ trackingEvents.length }}</p>
          <p class="mt-0.5 text-[14px] text-muted-foreground">{{ t('shippingTracking.taskEvents', { count: selectedTrackingShipment.event_count || 0 }) }}</p>
          </div>
        </section>

        <div v-if="loading.trackingEvents" class="flex items-center justify-center gap-2 rounded-lg border border-dashed p-8 text-sm text-muted-foreground">
          <RefreshCw class="size-4 animate-spin" />
          {{ t('shippingTracking.readingEvents') }}
        </div>

        <div v-else-if="trackingEvents.length === 0" class="flex flex-col items-center rounded-lg border border-dashed p-8 text-muted-foreground">
          <Radar class="mb-2 size-8 opacity-55" />
          <p class="text-sm font-bold">{{ t('shippingTracking.noEvents') }}</p>
          <p class="mt-1 text-[14px]">{{ t('shippingTracking.eventsWrittenAfterSuccess') }}</p>
        </div>

        <ol v-else class="relative ml-2 space-y-4 border-l pl-5">
          <li v-for="event in trackingEvents" :key="event.id || `${event.tracking_number}-${event.event_time}-${event.description}`" class="relative">
            <span class="absolute -left-[1.75rem] top-1 flex size-3 rounded-full border-2 border-background bg-primary shadow" />
            <div class="rounded-lg border bg-card p-4 shadow-xs">
              <div class="flex flex-wrap items-start justify-between gap-3">
                <div>
                  <div class="flex flex-wrap items-center gap-2">
                    <AdminStatusBadge :tone="trackingEventStatusTone(event.status)">
                      {{ event.status || t('common.unknown') }}
                    </AdminStatusBadge>
 <span class="font-mono text-[14px] text-muted-foreground">{{ event.provider_carrier_code || selectedTrackingShipment?.provider_carrier_code || '-'}}</span>
                  </div>
 <p class="mt-2 text-sm font-bold">{{ event.description || t('shippingTracking.noEventDescription') }}</p>
 <p class="mt-1 text-[14px] text-muted-foreground">{{ event.location || t('shippingTracking.noLocation') }}</p>
                </div>
                <div class="text-right">
                  <p class="font-mono text-[14px] font-bold">{{ formatDate(event.event_time) }}</p>
                  <p class="mt-1 font-mono text-[14px] text-muted-foreground">{{ t('shippingTracking.createdAt') }} {{ formatDate(event.created_at) }}</p>
                </div>
              </div>
            </div>
          </li>
        </ol>
      </DialogContent>
    </Dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { toast } from 'vue-sonner'
import { Radar, RefreshCw } from '@lucide/vue'
import shippingApi from '@/api/shipping'
import AdminStatusBadge from '@/components/admin/AdminStatusBadge.vue'
import AdminTablePanel from '@/components/admin/AdminTablePanel.vue'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Table, TableBody, TableCell, TableEmpty, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { useAdminI18n } from '@/i18n'
import type {
  ShippingCarrier,
  ShippingCarrierService,
  TrackingEvent,
  TrackingPollingState,
  TrackingProvider,
  TrackingShipment,
  TrackingShipmentFilters,
  TrackingWebhookState
} from '@/modules/shipping/shippingTypes'

const { locale, t } = useAdminI18n()

interface TrackingShipmentLoadingState {
  trackingShipments: boolean
  trackingPolling: boolean
  trackingWebhook: boolean
  trackingEvents: boolean
}

const props = withDefaults(defineProps<{
  trackingProviders?: TrackingProvider[]
  carriers?: ShippingCarrier[]
  carrierServices?: ShippingCarrierService[]
  canEdit?: boolean
}>(), {
  trackingProviders: () => [],
  carriers: () => [],
  carrierServices: () => [],
  canEdit: false
})

const emit = defineEmits<{
  (event: 'count-change', count: number): void
}>()

const trackingShipments = ref<TrackingShipment[]>([])
const trackingPollingState = ref<TrackingPollingState>({})
const trackingWebhookState = ref<TrackingWebhookState>({})
const trackingEvents = ref<TrackingEvent[]>([])
const selectedTrackingShipment = ref<TrackingShipment | null>(null)
const eventDialogOpen = ref(false)
const syncingDueTrackingShipments = ref(false)
const registeringTrackingShipmentIds = ref<Set<string>>(new Set())
const syncingTrackingShipmentIds = ref<Set<string>>(new Set())
const filters = reactive<TrackingShipmentFilters>(defaultFilters())
const loading = reactive<TrackingShipmentLoadingState>({
  trackingShipments: false,
  trackingPolling: false,
  trackingWebhook: false,
  trackingEvents: false,
})

const trackingProvidersList = computed<TrackingProvider[]>(() => Array.isArray(props.trackingProviders) ? props.trackingProviders : [])
const carriersList = computed<ShippingCarrier[]>(() => Array.isArray(props.carriers) ? props.carriers : [])
const carrierServicesList = computed<ShippingCarrierService[]>(() => Array.isArray(props.carrierServices) ? props.carrierServices : [])

function defaultFilters(): TrackingShipmentFilters {
  return {
    sync_status: 'all',
    registration_status: 'all',
    provider_id: 'all',
    carrier_id: 'all',
    carrier_service_id: 'all',
    enabled: 'all',
    due_only: 'all',
    keyword: '',
    limit: '200',
  }
}

function resetReactive(target: Record<string, string>, defaults: TrackingShipmentFilters) {
  Object.keys(target).forEach((key) => delete target[key])
  Object.assign(target, defaults)
}

function isTrackingShipmentDue(shipment: TrackingShipment) {
  const status = shipment?.sync_status || 'pending'
  if (status === 'pending') return true

  const nextSyncAt = shipment?.next_sync_at ? new Date(shipment.next_sync_at).getTime() : Number.NaN
  if (!Number.isFinite(nextSyncAt)) {
    return status === 'failed'
  }

  return nextSyncAt <= Date.now()
}

const trackingShipmentStatusCards = computed(() => {
  const counts = trackingShipments.value.reduce<Record<string, number>>((acc, shipment) => {
    const status = shipment.sync_status || 'missing'
    acc[status] = (acc[status] || 0) + 1
    if (shipment.registration_status === 'failed') {
      acc.registrationFailed = (acc.registrationFailed || 0) + 1
    }
    if (shipment.registration_status === 'unknown') {
      acc.registrationUnknown = (acc.registrationUnknown || 0) + 1
    }
    if (isTrackingShipmentDue(shipment)) {
      acc.due = (acc.due || 0) + 1
    }
    return acc
  }, {})

  return [
    { key: 'total', label: t('shippingTracking.currentResults'), value: trackingShipments.value.length },
    { key: 'pending', label: t('shippingTracking.pendingSync'), value: counts.pending || 0 },
    { key: 'synced', label: t('shippingTracking.synced'), value: counts.synced || 0 },
    { key: 'failed', label: t('shippingTracking.syncFailed'), value: counts.failed || 0 },
    { key: 'registrationFailed', label: t('shippingTracking.registrationFailed'), value: counts.registrationFailed || 0 },
    { key: 'registrationUnknown', label: t('shippingTracking.registrationAwaitingReconciliation'), value: counts.registrationUnknown || 0 },
    { key: 'due', label: t('shippingTracking.duePolling'), value: counts.due || 0 },
  ]
})

const filteredCarrierServices = computed(() => {
  const carrierID = Number(filters.carrier_id || 0)
  if (!carrierID) return carrierServicesList.value
  return carrierServicesList.value.filter((service) => Number(service.carrier_id || 0) === carrierID)
})

const trackingPollingIntervalLabel = computed(() => {
  const seconds = Number(trackingPollingState.value.interval_seconds || 0)
  if (seconds <= 0) return trackingPollingState.value.interval || t('shippingTracking.unconfigured')
  if (seconds % 3600 === 0) return t('shippingTracking.hours', { count: seconds / 3600 })
  if (seconds % 60 === 0) return t('shippingTracking.minutes', { count: seconds / 60 })
  return t('shippingTracking.seconds', { count: seconds })
})

const trackingPollingDurationLabel = computed(() => {
  const ms = Number(trackingPollingState.value.last_duration_ms || 0)
  if (ms <= 0) return '-'
  if (ms >= 1000) return t('shippingTracking.seconds', { count: (ms / 1000).toFixed(2) })
  return `${ms} ms`
})

const trackingPollingLastItemError = computed(() => {
  const errors = Array.isArray(trackingPollingState.value.last_errors) ? trackingPollingState.value.last_errors : []
  const first = errors.find((item) => item?.error)
  if (!first) return ''
  const order = first.order_id ? t('shippingTracking.orderId', { orderId: first.order_id }) : first.tracking_number || t('shippingTracking.task')
  return `${order}: ${first.error}`
})

const trackingWebhookDurationLabel = computed(() => {
  const ms = Number(trackingWebhookState.value.last_duration_ms || 0)
  if (ms <= 0) return '-'
  if (ms >= 1000) return t('shippingTracking.seconds', { count: (ms / 1000).toFixed(2) })
  return `${ms} ms`
})

const trackingWebhookSignatureLabel = computed(() => {
  if (!trackingWebhookState.value.last_signature_checked) return t('shippingTracking.signatureNotChecked')
  return trackingWebhookState.value.last_signature_valid ? t('shippingTracking.signatureValid') : t('shippingTracking.signatureInvalid')
})

const trackingShipmentFilterParam = (value: unknown) => {
  const normalized = String(value ?? '').trim()
  return normalized && normalized !== 'all' ? normalized : undefined
}

const buildTrackingShipmentQuery = () => {
  const params = {
    sync_status: trackingShipmentFilterParam(filters.sync_status),
    registration_status: trackingShipmentFilterParam(filters.registration_status),
    provider_id: trackingShipmentFilterParam(filters.provider_id),
    carrier_id: trackingShipmentFilterParam(filters.carrier_id),
    carrier_service_id: trackingShipmentFilterParam(filters.carrier_service_id),
    enabled: trackingShipmentFilterParam(filters.enabled),
    due_only: filters.due_only === 'true' ? 'true' : undefined,
    keyword: filters.keyword?.trim() || undefined,
    limit: Number(filters.limit || 200),
  }

  return Object.fromEntries(Object.entries(params).filter(([, value]) => value !== undefined && value !== ''))
}

const fetchTrackingShipments = async () => {
  loading.trackingShipments = true
  try {
    trackingShipments.value = await shippingApi.listTrackingShipments(buildTrackingShipmentQuery())
    emit('count-change', trackingShipments.value.length)
  } catch (error) {
    console.error('Failed to fetch tracking shipments:', error)
  } finally {
    loading.trackingShipments = false
  }
}

const fetchTrackingPollingState = async () => {
  loading.trackingPolling = true
  try {
    trackingPollingState.value = await shippingApi.getTrackingPollingState()
  } catch (error) {
    console.error('Failed to fetch tracking polling state:', error)
  } finally {
    loading.trackingPolling = false
  }
}

const fetchTrackingWebhookState = async () => {
  loading.trackingWebhook = true
  try {
    trackingWebhookState.value = await shippingApi.getTrackingWebhookState()
  } catch (error) {
    console.error('Failed to fetch tracking webhook state:', error)
  } finally {
    loading.trackingWebhook = false
  }
}

const fetchTrackingEvents = async (shipment?: TrackingShipment | null) => {
  const orderId = Number(shipment?.order_id || 0)
  const trackingNumber = String(shipment?.tracking_number || '').trim()
  if (!orderId || !trackingNumber) {
    trackingEvents.value = []
    return
  }

  loading.trackingEvents = true
  try {
    trackingEvents.value = await shippingApi.listTrackingEvents(orderId, trackingNumber)
  } catch (error) {
    console.error('Failed to fetch tracking events:', error)
    trackingEvents.value = []
    toast.error(error.response?.data?.error || t('shippingTracking.messages.readEventsFailed'))
  } finally {
    loading.trackingEvents = false
  }
}

const openTrackingEvents = async (shipment: TrackingShipment) => {
  selectedTrackingShipment.value = shipment
  trackingEvents.value = []
  eventDialogOpen.value = true
  await fetchTrackingEvents(shipment)
}

const refresh = async () => {
  await Promise.all([fetchTrackingShipments(), fetchTrackingPollingState(), fetchTrackingWebhookState()])
}

const resetFilters = async () => {
  resetReactive(filters, defaultFilters())
  await fetchTrackingShipments()
}

const handleCarrierFilterChange = () => {
  if (filters.carrier_service_id === 'all') return

  const selectedService = carrierServicesList.value.find((service) => String(service.id) === String(filters.carrier_service_id))
  if (!selectedService) {
    filters.carrier_service_id = 'all'
    return
  }

  const carrierID = Number(filters.carrier_id || 0)
  if (carrierID > 0 && Number(selectedService.carrier_id || 0) !== carrierID) {
    filters.carrier_service_id = 'all'
  }
}

const syncDueTrackingShipments = async () => {
  syncingDueTrackingShipments.value = true
  try {
    const result = await shippingApi.syncDueTrackingShipments({ limit: 20 })
    toast.success(t('shippingTracking.messages.dueSyncCompleted', { synced: result.synced || 0, failed: result.failed || 0 }))
    await Promise.all([fetchTrackingShipments(), fetchTrackingPollingState()])
  } catch (error) {
    console.error('Failed to sync due tracking shipments:', error)
    toast.error(error.response?.data?.error || t('shippingTracking.messages.dueSyncFailed'))
  } finally {
    syncingDueTrackingShipments.value = false
  }
}

const trackingShipmentKey = (shipment: TrackingShipment): string => (
  `${String(shipment.order_id || '')}:${String(shipment.tracking_number || '').trim()}`
)
const isRegisteringTrackingShipment = (shipment: TrackingShipment) => registeringTrackingShipmentIds.value.has(trackingShipmentKey(shipment))
const isSyncingTrackingShipment = (shipment: TrackingShipment) => syncingTrackingShipmentIds.value.has(trackingShipmentKey(shipment))

const registerTrackingShipment = async (shipment: TrackingShipment) => {
  const orderId = Number(shipment?.order_id || 0)
  const trackingNumber = String(shipment?.tracking_number || '').trim()
  const key = trackingShipmentKey(shipment)
  if (!orderId || !trackingNumber || isRegisteringTrackingShipment(shipment)) return

  registeringTrackingShipmentIds.value = new Set(registeringTrackingShipmentIds.value).add(key)
  try {
    await shippingApi.registerTrackingShipment(orderId, trackingNumber)
    toast.success(t('shippingTracking.messages.registrationQueued', { orderId }))
    await fetchTrackingShipments()
  } catch (error) {
    console.error('Failed to register tracking shipment:', error)
    toast.error(error.response?.data?.error || t('shippingTracking.messages.registrationFailed'))
    await fetchTrackingShipments()
  } finally {
    const next = new Set(registeringTrackingShipmentIds.value)
    next.delete(key)
    registeringTrackingShipmentIds.value = next
  }
}

const syncTrackingShipment = async (shipment: TrackingShipment) => {
  const orderId = Number(shipment?.order_id || 0)
  const trackingNumber = String(shipment?.tracking_number || '').trim()
  const key = trackingShipmentKey(shipment)
  if (!orderId || !trackingNumber || isSyncingTrackingShipment(shipment)) return

  syncingTrackingShipmentIds.value = new Set(syncingTrackingShipmentIds.value).add(key)
  try {
    const result = await shippingApi.syncTrackingShipment(orderId, trackingNumber)
    const eventCount = result.tracking?.events?.length ?? result.tracking?.shipment?.event_count ?? 0
    toast.success(t('shippingTracking.messages.shipmentSynced', { orderId, count: eventCount }))
    await fetchTrackingShipments()
  } catch (error) {
    console.error('Failed to sync tracking shipment:', error)
    toast.error(error.response?.data?.error || t('shippingTracking.messages.shipmentSyncFailed'))
    await fetchTrackingShipments()
  } finally {
    const next = new Set(syncingTrackingShipmentIds.value)
    next.delete(key)
    syncingTrackingShipmentIds.value = next
  }
}

const trackingShipmentStatusLabel = (status?: string | null) => {
  return status
    ? t(`shippingTracking.status.${status}`, {}, status)
    : t('shippingTracking.status.missing')
}

const trackingShipmentStatusTone = (status?: string | null) => {
  const tones = {
    pending: 'gray',
    syncing: 'blue',
    synced: 'green',
    failed: 'coral',
  }
  return tones[status] || 'gray'
}

const trackingShipmentRegistrationLabel = (status?: string | null) => {
  return status
    ? t(`shippingTracking.registration.${status}`, {}, status)
    : t('shippingTracking.registration.missing')
}

const trackingShipmentRegistrationTone = (status?: string | null) => {
  const tones = {
    pending: 'gray',
    registered: 'green',
    failed: 'coral',
    unknown: 'amber',
  }
  return tones[status] || 'gray'
}

const trackingEventStatusTone = (status?: string | null) => {
  const normalized = String(status || '').toLowerCase()
  if (normalized.includes('delivered') || normalized.includes('签收') || normalized.includes('妥投')) return 'green'
  if (normalized.includes('exception') || normalized.includes('fail') || normalized.includes('returned') || normalized.includes('异常') || normalized.includes('退回')) return 'coral'
  if (normalized.includes('transit') || normalized.includes('pickup') || normalized.includes('arriv') || normalized.includes('运输') || normalized.includes('揽收')) return 'blue'
  return 'gray'
}

const trackingShipmentProviderName = (shipment: TrackingShipment) => {
  if (shipment.provider?.provider_name) return shipment.provider.provider_name
  const provider = trackingProvidersList.value.find((item) => Number(item.id) === Number(shipment.tracking_provider_id))
  return provider?.provider_name || t('shippingTracking.providerNumber', { providerId: shipment.tracking_provider_id || '-' })
}

const trackingShipmentCarrierLabel = (shipment: TrackingShipment) => {
  if (shipment.carrier?.name) return shipment.carrier.name
  const carrier = carriersList.value.find((item) => Number(item.id) === Number(shipment.carrier_id))
  return carrier?.name || t('shippingTracking.noCarrierBound')
}

const trackingShipmentServiceLabel = (shipment: TrackingShipment) => {
  if (shipment.carrier_service?.service_name) return shipment.carrier_service.service_name
  const service = carrierServicesList.value.find((item) => Number(item.id) === Number(shipment.carrier_service_id))
  return service?.service_name || t('shippingTracking.noServiceBound')
}

const formatDate = (value?: string | number | Date | null) => value ? new Date(value).toLocaleString(locale.value) : '-'

defineExpose({ refresh, refreshShipments: fetchTrackingShipments })

onMounted(() => refresh())
</script>

