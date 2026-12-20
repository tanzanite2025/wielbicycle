<template>
  <AdminTablePanel :loading="loading">
    <Table class="min-w-[820px]">
      <TableHeader>
        <TableRow>
          <TableHead class="w-20">ID</TableHead>
          <TableHead>{{ t('customers.table.username') }}</TableHead>
          <TableHead>{{ t('customers.table.email') }}</TableHead>
          <TableHead>{{ t('customers.table.name') }}</TableHead>
          <TableHead class="w-24">{{ t('customers.table.status') }}</TableHead>
          <TableHead class="w-44">{{ t('customers.table.createdAt') }}</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        <TableEmpty v-if="customers.length === 0" :colspan="6">
          <div class="flex flex-col items-center text-muted-foreground">
            <UsersRound class="mb-2 size-7 opacity-55" />
            <span class="text-[14px]">{{ t('customers.table.empty') }}</span>
          </div>
        </TableEmpty>

        <TableRow v-for="customer in customers" :key="customer.id">
          <TableCell class="font-mono text-[14px] text-muted-foreground">{{ customer.id }}</TableCell>
          <TableCell class="font-bold text-[14px]">{{ customer.username }}</TableCell>
          <TableCell class="max-w-64 truncate text-muted-foreground">{{ customer.email }}</TableCell>
          <TableCell>{{ formatFullName(customer) }}</TableCell>
          <TableCell>
            <AdminStatusBadge :tone="statusTone(customer.status)">{{ getStatusName(customer.status) }}</AdminStatusBadge>
          </TableCell>
          <TableCell class="text-[14px] text-muted-foreground">{{ formatDate(customer.created_at) }}</TableCell>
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
import { UsersRound } from '@lucide/vue'
import AdminPagination from '@/components/admin/AdminPagination.vue'
import AdminStatusBadge from '@/components/admin/AdminStatusBadge.vue'
import AdminTablePanel from '@/components/admin/AdminTablePanel.vue'
import { Table, TableBody, TableCell, TableEmpty, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { useAdminI18n } from '@/i18n'
import type {
  CustomerAccount,
  CustomerDateFormatter,
  CustomerNameFormatter,
  CustomerPagination,
  CustomerStatusNameResolver,
  CustomerStatusToneResolver
} from '@/modules/customer/customerTypes'

withDefaults(defineProps<{
  loading?: boolean
  customers?: CustomerAccount[]
  pagination: CustomerPagination
  getStatusName: CustomerStatusNameResolver
  statusTone: CustomerStatusToneResolver
  formatDate: CustomerDateFormatter
  formatFullName: CustomerNameFormatter
}>(), {
  loading: false,
  customers: () => []
})

const emit = defineEmits<{
  (event: 'update-page', page: number): void
  (event: 'update-page-size', pageSize: number): void
}>()

const { t } = useAdminI18n()
</script>

