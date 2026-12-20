<template>
  <AdminTablePanel :loading="loading" :batch-visible="selectedOrders.length > 0">
    <template #batch>
      <div class="flex flex-wrap items-center justify-between gap-2">
        <span class="text-[14px] font-medium">{{ t('ordersPage.table.selectedCount', { count: selectedOrders.length }) }}</span>
        <div class="flex flex-wrap gap-2">
          <Button v-if="canEdit" size="sm" @click="emit('batch-status', 'completed')">
            <CircleCheck class="size-3.5" />
            {{ t('ordersPage.table.batchComplete') }}
          </Button>
          <Button v-if="canEdit" variant="outline" size="sm" @click="emit('batch-status', 'cancelled')">
            <CircleX class="size-3.5" />
            {{ t('ordersPage.table.batchCancel') }}
          </Button>
        </div>
      </div>
    </template>

    <Table class="min-w-[1180px]">
      <TableHeader>
        <TableRow>
          <TableHead class="w-11">
            <Checkbox
              :model-value="selectionState"
              :aria-label="t('ordersPage.table.selectCurrentPage')"
              @update:model-value="emit('toggle-all-orders', $event)"
            />
          </TableHead>
          <TableHead class="w-16">{{ t('ordersPage.table.id') }}</TableHead>
          <TableHead class="w-44">{{ t('ordersPage.table.orderNumber') }}</TableHead>
          <TableHead>{{ t('ordersPage.table.customer') }}</TableHead>
          <TableHead class="w-24">{{ t('ordersPage.table.orderStatus') }}</TableHead>
          <TableHead class="w-24">{{ t('ordersPage.table.paymentStatus') }}</TableHead>
          <TableHead class="w-24">{{ t('ordersPage.table.shippingStatus') }}</TableHead>
          <TableHead class="w-28 text-right">{{ t('ordersPage.table.total') }}</TableHead>
          <TableHead class="w-44">{{ t('ordersPage.table.createdAt') }}</TableHead>
          <TableHead class="w-16 text-right">{{ t('ordersPage.table.actions') }}</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        <TableEmpty v-if="orders.length === 0" :colspan="10">
          <div class="flex flex-col items-center text-muted-foreground">
            <ShoppingBag class="mb-2 size-7 opacity-55" />
            <span class="text-[14px]">{{ t('ordersPage.table.empty') }}</span>
          </div>
        </TableEmpty>

        <TableRow v-for="order in orders" :key="order.id">
          <TableCell>
            <Checkbox
              :model-value="isOrderSelected(order.id)"
              :aria-label="t('ordersPage.table.selectOrder', { orderNumber: order.order_number })"
              @update:model-value="emit('toggle-order', order, $event)"
            />
          </TableCell>
          <TableCell class="font-mono text-[14px] font-bold text-muted-foreground">{{ order.id }}</TableCell>
          <TableCell class="font-mono text-[14px] font-bold">{{ order.order_number }}</TableCell>
          <TableCell class="font-bold text-[14px]">{{ shippingName(order.shipping_address) }}</TableCell>
          <TableCell>
            <AdminStatusBadge :tone="orderStatusTone(order.status)">{{ orderStatusName(order.status) }}</AdminStatusBadge>
          </TableCell>
          <TableCell>
            <AdminStatusBadge :tone="paymentStatusTone(order.payment_status)">{{ paymentStatusName(order.payment_status) }}</AdminStatusBadge>
          </TableCell>
          <TableCell>
            <AdminStatusBadge :tone="shippingStatusTone(order.shipping_status)">{{ shippingStatusName(order.shipping_status) }}</AdminStatusBadge>
          </TableCell>
          <TableCell class="text-right font-mono text-[14px] font-bold tabular-nums">¥{{ formatMoney(order.total_amount) }}</TableCell>
          <TableCell class="font-mono text-[14px] text-muted-foreground/80">{{ formatDate(order.created_at) }}</TableCell>
          <TableCell class="text-right">
            <DropdownMenu>
              <DropdownMenuTrigger as-child>
                <Button variant="ghost" size="icon" :aria-label="t('ordersPage.table.manageOrder', { orderNumber: order.order_number })">
                  <MoreHorizontal class="size-4" />
                </Button>
              </DropdownMenuTrigger>
              <DropdownMenuContent align="end" class="w-40">
                <DropdownMenuItem @select="emit('view-detail', order)">
                  <Eye class="size-4" />
                  {{ t('ordersPage.table.viewDetails') }}
                </DropdownMenuItem>
                <DropdownMenuItem
                  v-if="canEdit && ['paid', 'processing'].includes(order.status || '') && order.payment_status === 'paid'"
                  @select="emit('fulfill', order)"
                >
                  <Truck class="size-4" />
                  {{ t('ordersPage.table.ship') }}
                </DropdownMenuItem>
                <DropdownMenuItem v-if="canEdit" @select="emit('show-status', order)">
                  <RefreshCw class="size-4" />
                  {{ order.status === 'shipped' || order.shipping_status === 'shipped' || order.shipping_status === 'delivered' ? t('ordersPage.table.correctTracking') : t('ordersPage.table.manageStatus') }}
                </DropdownMenuItem>
                <DropdownMenuSeparator v-if="canHideUnpaidTerminal && isEligibleForUnpaidTerminalOrderDefaultQueryHide(order)" />
                <DropdownMenuItem
                  v-if="canHideUnpaidTerminal && isEligibleForUnpaidTerminalOrderDefaultQueryHide(order)"
                  @select="emit('hide-unpaid-terminal', order)"
                >
                  <EyeOff class="size-4" />
                  {{ t('ordersPage.table.hideOrder') }}
                </DropdownMenuItem>
              </DropdownMenuContent>
            </DropdownMenu>
          </TableCell>
        </TableRow>
      </TableBody>
    </Table>

    <template #footer>
      <AdminPagination
        :page="pagination.page"
        :page-size="pagination.pageSize"
        :total="pagination.total"
        @update:page="emit('update-page', $event)"
        @update:page-size="emit('update-page-size', $event)"
      />
    </template>
  </AdminTablePanel>
</template>

<script setup lang="ts">
import { CircleCheck, CircleX, Eye, EyeOff, MoreHorizontal, RefreshCw, ShoppingBag, Truck } from '@lucide/vue'
import AdminPagination from '@/components/admin/AdminPagination.vue'
import AdminStatusBadge from '@/components/admin/AdminStatusBadge.vue'
import AdminTablePanel from '@/components/admin/AdminTablePanel.vue'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { Table, TableBody, TableCell, TableEmpty, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import type {
  OrderDateFormatter,
  OrderID,
  OrderMoneyFormatter,
  OrderPagination,
  OrderRecord,
  OrderSelectionState,
  OrderShippingNameResolver,
  OrderStatusNameResolver,
  OrderStatusToneResolver
} from '@/modules/order/orderTypes'
import { useAdminI18n } from '@/i18n'

const { t } = useAdminI18n()

const props = withDefaults(defineProps<{
  loading?: boolean
  orders?: OrderRecord[]
  selectedOrders?: OrderRecord[]
  pagination: OrderPagination
  selectionState?: OrderSelectionState
  canEdit?: boolean
  canHideUnpaidTerminal?: boolean
  orderStatusName: OrderStatusNameResolver
  orderStatusTone: OrderStatusToneResolver
  paymentStatusName: OrderStatusNameResolver
  paymentStatusTone: OrderStatusToneResolver
  shippingStatusName: OrderStatusNameResolver
  shippingStatusTone: OrderStatusToneResolver
  shippingName: OrderShippingNameResolver
  formatMoney: OrderMoneyFormatter
  formatDate: OrderDateFormatter
}>(), {
  loading: false,
  orders: () => [],
  selectedOrders: () => [],
  selectionState: false,
  canEdit: false,
  canHideUnpaidTerminal: false
})

const emit = defineEmits<{
  (event: 'batch-status', status: string): void
  (event: 'toggle-all-orders', checked: OrderSelectionState): void
  (event: 'toggle-order', order: OrderRecord, checked: OrderSelectionState): void
  (event: 'view-detail', order: OrderRecord): void
  (event: 'fulfill', order: OrderRecord): void
  (event: 'show-status', order: OrderRecord): void
  (event: 'hide-unpaid-terminal', order: OrderRecord): void
  (event: 'update-page', page: number): void
  (event: 'update-page-size', pageSize: number): void
}>()

const isOrderSelected = (orderId: OrderID): boolean => props.selectedOrders.some((order) => order.id === orderId)

const isEligibleForUnpaidTerminalOrderDefaultQueryHide = (order: OrderRecord): boolean => {
  const status = order.status || ''
  const paymentStatus = order.payment_status || ''
  return (status === 'cancelled' && paymentStatus === 'unpaid') ||
    (status === 'payment_expired' && paymentStatus === 'expired')
}
</script>

