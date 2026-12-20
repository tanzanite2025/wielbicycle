<template>
  <Dialog :open="open" @update:open="emit('update:open', $event)">
    <DialogContent size="lg">
      <form @submit.prevent="emit('submit')">
        <DialogHeader>
          <DialogTitle>{{ trackingCorrection ? t('orderStatusDialog.correctTracking') : fulfillmentMode ? t('orderStatusDialog.confirmShipping') : t('orderStatusDialog.manageStatus') }}</DialogTitle>
          <DialogDescription>
            {{
              trackingCorrection
                ? t('orderStatusDialog.correctTrackingDescription', { orderNumber: statusForm.order_number })
                : fulfillmentMode
                  ? t('orderStatusDialog.shippingDescription', { orderNumber: statusForm.order_number })
                  : t('orderStatusDialog.updateStatusDescription', { orderNumber: statusForm.order_number })
            }}
          </DialogDescription>
        </DialogHeader>

        <div class="space-y-4 py-5">
          <label v-if="!fulfillmentMode && !trackingCorrection" class="block space-y-1">
            <span class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/70 block">{{ t('orderStatusDialog.orderStatus') }}</span>
            <Select v-model="statusForm.status">
              <SelectTrigger class="w-full"><SelectValue /></SelectTrigger>
              <SelectContent>
                <SelectItem
                  v-for="option in editableOrderStatusOptions"
                  :key="option.value"
                  :value="option.value"
                  :disabled="option.value === 'shipped'"
                >
                  {{ option.label }}
                </SelectItem>
              </SelectContent>
            </Select>
          </label>

          <label v-if="!fulfillmentMode && !trackingCorrection" class="block space-y-1">
            <span class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/70 block">{{ t('orderStatusDialog.shippingStatus') }}</span>
            <Select v-model="statusForm.shipping_status">
              <SelectTrigger class="w-full"><SelectValue /></SelectTrigger>
              <SelectContent>
                <SelectItem
                  v-for="option in editableShippingStatusOptions"
                  :key="option.value"
                  :value="option.value"
                  :disabled="option.value === 'shipped'"
                >
                  {{ option.label }}
                </SelectItem>
              </SelectContent>
            </Select>
          </label>

          <label class="block space-y-1">
            <span class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/70 block">{{ t('orderStatusDialog.trackingNumber') }}</span>
            <Input v-model="statusForm.tracking_number" />
          </label>

          <label class="block space-y-1">
            <span class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/70 block">{{ t('orderStatusDialog.trackingProvider') }}</span>
            <Select v-model="statusForm.tracking_provider_id">
              <SelectTrigger class="w-full"><SelectValue :placeholder="t('orderStatusDialog.chooseProvider')" /></SelectTrigger>
              <SelectContent>
                <SelectItem value="none">{{ t('orderStatusDialog.chooseProvider') }}</SelectItem>
                <SelectItem v-for="provider in trackingProviders" :key="provider.id" :value="String(provider.id)">
                  {{ provider.provider_name }} / {{ provider.provider_code }}
                </SelectItem>
              </SelectContent>
            </Select>
          </label>

          <div class="grid gap-3 sm:grid-cols-2">
            <label class="block space-y-1">
              <span class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/70 block">{{ t('orderStatusDialog.carrier') }}</span>
              <Select v-model="statusForm.carrier_id" @update:model-value="(value) => emit('carrier-change', String(value))">
              <SelectTrigger class="w-full"><SelectValue :placeholder="t('orderStatusDialog.carrierOptional')" /></SelectTrigger>
                <SelectContent>
                <SelectItem value="none">{{ t('orderStatusDialog.noCarrier') }}</SelectItem>
                  <SelectItem v-for="carrier in carriers" :key="carrier.id" :value="String(carrier.id)">
                    {{ carrier.name }} / {{ carrier.code }}
                  </SelectItem>
                </SelectContent>
              </Select>
            </label>

            <label class="block space-y-1">
              <span class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/70 block">{{ t('orderStatusDialog.carrierService') }}</span>
              <Select v-model="statusForm.carrier_service_id" @update:model-value="(value) => emit('carrier-service-change', String(value))">
              <SelectTrigger class="w-full"><SelectValue :placeholder="t('orderStatusDialog.carrierServiceOptional')" /></SelectTrigger>
                <SelectContent>
                <SelectItem value="none">{{ t('orderStatusDialog.noCarrierService') }}</SelectItem>
                  <SelectItem v-for="service in filteredStatusCarrierServices" :key="service.id" :value="String(service.id)">
                    {{ service.service_name }} / {{ service.service_code }}
                  </SelectItem>
                </SelectContent>
              </Select>
            </label>
          </div>

          <div v-if="!trackingCorrection" class="rounded-lg border bg-muted/35 p-3 text-[14px] text-muted-foreground">
            {{ t('orderStatusDialog.providerCarrierMappingNote') }}
            {{ t('orderStatusDialog.currentPreview') }}: <span class="font-mono font-bold text-foreground">{{ resolvedProviderCarrierCodeLabel || t('orderFulfillment.unmapped') }}</span>
          </div>
          <div v-else class="rounded-lg border border-amber-500/25 bg-amber-500/10 p-3 text-[14px] leading-5 text-amber-900">
            {{ t('orderStatusDialog.correctionNotice') }}
          </div>
        </div>

        <DialogFooter>
          <Button type="button" variant="outline" @click="emit('update:open', false)">{{ t('orderStatusDialog.cancel') }}</Button>
          <Button type="submit" :disabled="submitting">
            <LoaderCircle v-if="submitting" class="size-4 animate-spin" />
            {{
              submitting
                ? (trackingCorrection ? t('orderStatusDialog.correctingTracking') : fulfillmentMode ? t('orderStatusDialog.shipping') : t('orderStatusDialog.saving'))
                : (trackingCorrection ? t('orderStatusDialog.saveTrackingCorrection') : fulfillmentMode ? t('orderStatusDialog.confirmShipping') : t('orderStatusDialog.save'))
            }}
          </Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { LoaderCircle } from '@lucide/vue'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import type {
  OrderStatusForm,
  OrderStatusOption,
  ShippingCarrier,
  ShippingCarrierService,
  TrackingProvider
} from '@/modules/order/orderTypes'
import { useAdminI18n } from '@/i18n'

const { t } = useAdminI18n()

withDefaults(defineProps<{
  open?: boolean
  statusForm: OrderStatusForm
  editableOrderStatusOptions?: OrderStatusOption[]
  editableShippingStatusOptions?: OrderStatusOption[]
  trackingProviders?: TrackingProvider[]
  carriers?: ShippingCarrier[]
  filteredStatusCarrierServices?: ShippingCarrierService[]
  resolvedProviderCarrierCodeLabel?: string
  fulfillmentMode?: boolean
  trackingCorrection?: boolean
  submitting?: boolean
}>(), {
  open: false,
  editableOrderStatusOptions: () => [],
  editableShippingStatusOptions: () => [],
  trackingProviders: () => [],
  carriers: () => [],
  filteredStatusCarrierServices: () => [],
  resolvedProviderCarrierCodeLabel: '',
  fulfillmentMode: false,
  trackingCorrection: false,
  submitting: false
})

const emit = defineEmits<{
  (event: 'update:open', value: boolean): void
  (event: 'submit'): void
  (event: 'carrier-change', value: string): void
  (event: 'carrier-service-change', value: string): void
}>()
</script>

