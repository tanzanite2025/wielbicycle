<template>
  <div class="space-y-3">
    <div class="grid gap-3 xl:grid-cols-[minmax(0,1fr)_360px]">
      <section class="space-y-3">
      <div class="flex flex-wrap items-end justify-between gap-3">
        <AdminFormField label="用户 ID" class="w-48">
          <Input v-model.number="loyaltyPanelProps.filters.user_id" type="number" min="1" step="1" placeholder="输入用户 ID 查询" @keyup.enter="emit('apply-filter')" />
        </AdminFormField>
        <Button size="sm" @click="emit('apply-filter')">
          <Search class="size-3.5" />
          查询流水
        </Button>
      </div>
      <AdminTablePanel :loading="loading">
        <Table class="min-w-[760px]">
          <TableHeader>
            <TableRow>
              <TableHead class="w-28">类型</TableHead>
              <TableHead class="w-28 text-right">积分</TableHead>
              <TableHead class="w-28 text-right">余额</TableHead>
              <TableHead class="w-32">来源</TableHead>
              <TableHead>说明</TableHead>
              <TableHead class="w-44">时间</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableEmpty v-if="transactions.length === 0" :colspan="6">
              <div class="flex flex-col items-center text-muted-foreground">
                <Coins class="mb-2 size-7 opacity-55" />
 <span class="text-[14px]">{{ loyaltyPanelProps.filters.user_id ? '暂无积分流水': '请输入用户 ID 查询积分流水'}}</span>
              </div>
            </TableEmpty>
            <TableRow v-for="transaction in transactions" :key="transaction.id">
              <TableCell>{{ loyaltyTypeName(transaction.type) }}</TableCell>
 <TableCell class="text-right font-bold tabular-nums" :class="Number(transaction.points) >= 0 ? 'text-emerald-600': 'text-destructive'">
                {{ Number(transaction.points) > 0 ? '+' : '' }}{{ transaction.points }}
              </TableCell>
              <TableCell class="text-right tabular-nums">{{ transaction.balance }}</TableCell>
 <TableCell class="font-mono text-[14px]">{{ transaction.source || '-'}} #{{ transaction.source_id || 0 }}</TableCell>
 <TableCell class="max-w-80 truncate text-muted-foreground">{{ transaction.description || '-'}}</TableCell>
              <TableCell class="text-[14px] text-muted-foreground">{{ formatDate(transaction.created_at) }}</TableCell>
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
      </section>

      <section v-if="canAdjust" class="rounded-xl border bg-card p-4 shadow-sm">
      <div class="mb-4 space-y-1">
        <h3 class="text-sm font-black tracking-tighter uppercase">手动调整积分</h3>
        <p class="text-[14px] text-muted-foreground">所有调整都会写入积分流水，负数表示扣减。</p>
      </div>
      <form class="space-y-4" @submit.prevent="emit('submit')">
        <AdminFormField label="用户 ID" required :error="errors.user_id">
          <Input v-model.number="form.user_id" type="number" min="1" step="1" @input="emit('clear-error', 'user_id')" />
        </AdminFormField>
        <AdminFormField label="调整积分" required :error="errors.points">
          <Input v-model.number="form.points" type="number" step="1" placeholder="例如 100 或 -50" @input="emit('clear-error', 'points')" />
        </AdminFormField>
        <AdminFormField label="调整原因" required :error="errors.description">
          <Textarea v-model="form.description" class="min-h-24" placeholder="必须写清楚原因，方便后续审计" @input="emit('clear-error', 'description')" />
        </AdminFormField>
        <Button class="w-full" type="submit" :disabled="submitting">
          <LoaderCircle v-if="submitting" class="size-4 animate-spin" />
          {{ submitting ? '提交中' : '提交调整' }}
        </Button>
      </form>
      </section>
    </div>

    <section class="space-y-3 rounded-xl border bg-card p-4 shadow-sm">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h3 class="text-sm font-semibold">前台注册用户</h3>
          <p class="text-xs text-muted-foreground">只加载网站客户账号，包含 Google 登录注册账号，不包含后台员工账号。</p>
        </div>
        <Button size="sm" variant="outline" :disabled="customerLoading" @click="loadStorefrontCustomers">
          <LoaderCircle v-if="customerLoading" class="size-3.5 animate-spin" />
          <UsersRound v-else class="size-3.5" />
          {{ customerLoading ? '加载中' : customerListLoaded ? '刷新前台用户' : '加载前台用户' }}
        </Button>
      </div>

      <AdminTablePanel v-if="customerListLoaded" :loading="customerLoading">
        <Table class="min-w-[640px]">
          <TableHeader>
            <TableRow>
              <TableHead class="w-24">用户 ID</TableHead>
              <TableHead>用户名</TableHead>
              <TableHead>邮箱</TableHead>
              <TableHead class="w-44">注册时间</TableHead>
              <TableHead class="w-32 text-right">操作</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableEmpty v-if="storefrontCustomers.length === 0" :colspan="5">
              <span class="text-sm text-muted-foreground">当前页没有前台用户</span>
            </TableEmpty>
            <TableRow v-for="customer in storefrontCustomers" :key="customer.id">
              <TableCell class="font-mono">{{ customer.id }}</TableCell>
              <TableCell>{{ customer.display_name || customer.username || '-' }}</TableCell>
              <TableCell>{{ customer.email || '-' }}</TableCell>
              <TableCell class="text-muted-foreground">{{ formatDate(customer.created_at) }}</TableCell>
              <TableCell class="text-right">
                <Button size="sm" variant="outline" @click="selectStorefrontCustomer(customer.id)">查看积分流水</Button>
              </TableCell>
            </TableRow>
          </TableBody>
        </Table>
        <template #footer>
          <AdminPagination
            :page="customerPagination.page"
            :page-size="customerPagination.pageSize"
            :total="customerPagination.total"
            @update:page="updateCustomerPage"
            @update:page-size="updateCustomerPageSize"
          />
        </template>
      </AdminTablePanel>
    </section>
  </div>
</template>

<script setup lang="ts">
import { Coins, LoaderCircle, Search, UsersRound } from '@lucide/vue'
import { reactive, ref } from 'vue'
import { toast } from 'vue-sonner'
import AdminFormField from '@/components/admin/AdminFormField.vue'
import AdminPagination from '@/components/admin/AdminPagination.vue'
import AdminTablePanel from '@/components/admin/AdminTablePanel.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Table, TableBody, TableCell, TableEmpty, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { Textarea } from '@/components/ui/textarea'
import type {
  LoyaltyAdjustmentForm,
  LoyaltyErrors,
  LoyaltyFilters,
  LoyaltyTransaction,
  MarketingPagination,
} from '@/modules/marketing/marketingTypes'
import type { CustomerAccount } from '@/modules/customer/customerTypes'
import axios from '@/utils/axios'

const loyaltyPanelProps = withDefaults(defineProps<{
  loading?: boolean
  transactions: LoyaltyTransaction[]
  filters: LoyaltyFilters
  pagination: MarketingPagination
  form: LoyaltyAdjustmentForm
  errors: LoyaltyErrors
  submitting?: boolean
  canAdjust?: boolean
  loyaltyTypeName: (type?: string | null) => string
  formatDate: (value: unknown) => string
}>(), {
  loading: false,
  transactions: () => [],
  submitting: false,
  canAdjust: false,
})

const emit = defineEmits<{
  (event: 'apply-filter'): void
  (event: 'update-page', page: number): void
  (event: 'update-page-size', pageSize: number): void
  (event: 'submit'): void
  (event: 'clear-error', field: keyof LoyaltyAdjustmentForm): void
}>()

const customerListLoaded = ref(false)
const customerLoading = ref(false)
const storefrontCustomers = ref<CustomerAccount[]>([])
const customerPagination = reactive({ page: 1, pageSize: 10, total: 0 })

const loadStorefrontCustomers = async (): Promise<void> => {
  customerListLoaded.value = true
  customerLoading.value = true
  try {
    const response = await axios.get<{
      customers?: CustomerAccount[]
      pagination?: { total?: number }
    }>('/api/admin/customers', {
      params: {
        page: customerPagination.page,
        page_size: customerPagination.pageSize,
      },
    })
    storefrontCustomers.value = response.data.customers || []
    customerPagination.total = response.data.pagination?.total || 0
  } catch (error) {
    console.error('Failed to load storefront customers for loyalty transactions:', error)
    toast.error('前台用户加载失败')
  } finally {
    customerLoading.value = false
  }
}

const updateCustomerPage = (page: number): void => {
  customerPagination.page = page
  void loadStorefrontCustomers()
}

const updateCustomerPageSize = (pageSize: number): void => {
  customerPagination.page = 1
  customerPagination.pageSize = pageSize
  void loadStorefrontCustomers()
}

const selectStorefrontCustomer = (userID: number | string): void => {
  loyaltyPanelProps.filters.user_id = String(userID)
  emit('apply-filter')
}
</script>

