<template>
  <div class="space-y-4 animate-in fade-in duration-500">
    <DashboardHeader :current-date="currentDate" />

    <DashboardMetricGrid
      :metric-cards="metricCards"
      :metric-tone-class="metricToneClass"
      @navigate="navigateTo"
    />

    <section class="grid grid-cols-1 gap-4 xl:grid-cols-[minmax(0,2fr)_minmax(280px,0.8fr)]">
      <DashboardSalesChartPanel
        :chart-loading="chartLoading"
        :chart-option="chartOption"
        @refresh="fetchSalesChart"
      />

      <DashboardQuickActionsPanel
        :actions="visibleQuickActions"
        :metric-tone-class="metricToneClass"
        @navigate="navigateTo"
      />
    </section>

    <DashboardActivityPanel
      v-model:active-activity="activeActivity"
      :recent-orders="recentOrders"
      :recent-users="recentUsers"
      :format-money="formatMoney"
      :get-order-status-name="getOrderStatusName"
      :order-status-tone="orderStatusTone"
      :get-role-name="getRoleName"
      :role-tone="roleTone"
      @navigate="navigateTo"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { toast } from 'vue-sonner'
import {
  FileText,
  Headset,
  PackagePlus,
  Settings,
  ShoppingCart,
  Users,
  WalletCards
} from '@lucide/vue'
import DashboardActivityPanel from '@/components/admin/dashboard/DashboardActivityPanel.vue'
import DashboardHeader from '@/components/admin/dashboard/DashboardHeader.vue'
import DashboardMetricGrid from '@/components/admin/dashboard/DashboardMetricGrid.vue'
import DashboardQuickActionsPanel from '@/components/admin/dashboard/DashboardQuickActionsPanel.vue'
import DashboardSalesChartPanel from '@/components/admin/dashboard/DashboardSalesChartPanel.vue'
import type {
  DashboardActivity,
  DashboardMetricCard,
  DashboardQuickAction,
  DashboardRecentOrder,
  DashboardRecentUser,
  DashboardSalesChartResponse,
  DashboardStats
} from '@/modules/dashboard/dashboardTypes'
import {
  buildSalesChartOption,
  currentDashboardDate,
  formatRevenueByCurrency,
  formatMinorMoney,
  metricToneClass,
  orderStatusTone,
  roleTone
} from '@/lib/dashboardPresentation'
import { useAuthStore } from '@/stores/auth'
import axios from '@/utils/axios'
import { useAdminI18n } from '@/i18n'

const router = useRouter()
const authStore = useAuthStore()
const { locale, t } = useAdminI18n()

const stats = ref<DashboardStats>({})
const chartLoading = ref(false)
const chartOption = ref<any>(null)
const recentOrders = ref<DashboardRecentOrder[]>([])
const recentUsers = ref<DashboardRecentUser[]>([])
const activeActivity = ref<DashboardActivity>('orders')

const currentDate = computed(() => currentDashboardDate(locale.value))
const formatMoney = (amountMinor?: number | string | bigint | null, currency?: string | null): string =>
  formatMinorMoney(amountMinor, currency, locale.value)
const getOrderStatusName = (status?: string | null): string => status
  ? t(`dashboard.orderStatus.${status}`, {}, status)
  : '-'
const getRoleName = (role?: string | null): string => role
  ? t(`roles.${role}`, {}, role)
  : '-'
const chartLabels = computed(() => ({
  orderCount: t('dashboard.chart.orderCount'),
  salesRevenue: t('dashboard.chart.salesRevenue'),
  revenueSeries: t('dashboard.chart.revenueSeries', { currency: '{currency}' }),
}))

const metricCards = computed<DashboardMetricCard[]>(() => [
  {
    key: 'orders',
    label: t('dashboard.totalOrders'),
    value: stats.value.orders?.total || 0,
    detailLabel: t('dashboard.addedToday'),
    detailValue: stats.value.orders?.today || 0,
    icon: ShoppingCart,
    tone: 'blue',
    path: '/orders'
  },
  {
    key: 'users',
    label: t('dashboard.totalUsers'),
    value: stats.value.users?.total || 0,
    detailLabel: t('dashboard.addedToday'),
    detailValue: stats.value.users?.today || 0,
    icon: Users,
    tone: 'green',
    path: '/access/admin-users'
  },
  {
    key: 'revenue',
    label: t('dashboard.totalSales'),
    value: formatRevenueByCurrency(stats.value.orders?.revenue_by_currency, locale.value),
    detailLabel: t('dashboard.salesToday'),
    detailValue: formatRevenueByCurrency(stats.value.orders?.today_revenue_by_currency, locale.value),
    icon: WalletCards,
    tone: 'amber',
    path: '/orders'
  },
])

const quickActions = computed<DashboardQuickAction[]>(() => [
  { label: t('dashboard.addProduct'), path: '/catalog/products', permission: 'product:create', icon: PackagePlus, tone: 'blue' },
  { label: t('dashboard.viewOrders'), path: '/orders', permission: 'order:view', icon: ShoppingCart, tone: 'green' },
  { label: t('dashboard.adminAccounts'), path: '/access/admin-users', permission: 'user:view', icon: Users, tone: 'amber' },
  { label: t('dashboard.customerConversations'), path: '/support/conversations', permission: 'ticket:view', icon: Headset, tone: 'blue' },
  { label: t('dashboard.blogContent'), path: '/content/blog', permission: 'content:view', icon: FileText, tone: 'gray' },
  { label: t('dashboard.systemSettings'), path: '/settings', permission: 'settings:view', icon: Settings, tone: 'gray' }
])

const visibleQuickActions = computed(() =>
  quickActions.value.filter((action) => authStore.hasPermission(action.permission))
)

const navigateTo = (path: string): void => {
  void router.push(path)
}

const notifyLoadFailure = (): void => {
  toast.error(t('dashboard.partialLoadFailed'), { id: 'dashboard-load-error' })
}

const fetchStats = async (): Promise<void> => {
  try {
    const response = await axios.get<DashboardStats>('/api/admin/dashboard/stats')
    stats.value = response.data
  } catch (error) {
    console.error('Failed to fetch stats:', error)
    notifyLoadFailure()
  }
}

const fetchSalesChart = async (): Promise<void> => {
  chartLoading.value = true
  try {
    const response = await axios.get<DashboardSalesChartResponse>('/api/admin/dashboard/sales-chart')
    const data = response.data.data || []
    chartOption.value = buildSalesChartOption(data, chartLabels.value, locale.value)
  } catch (error) {
    console.error('Failed to fetch sales chart:', error)
    notifyLoadFailure()
  } finally {
    chartLoading.value = false
  }
}

watch(locale, () => {
  if (chartOption.value) void fetchSalesChart()
})

const fetchRecentOrders = async (): Promise<void> => {
  try {
    const response = await axios.get<{ orders?: DashboardRecentOrder[] }>('/api/admin/dashboard/recent-orders')
    if (!response.data || !Array.isArray(response.data.orders)) {
      throw new Error('[CRITICAL] Missing orders array in response')
    }
    recentOrders.value = response.data.orders
  } catch (error) {
    console.error('Failed to fetch recent orders:', error)
    notifyLoadFailure()
  }
}

const fetchRecentUsers = async (): Promise<void> => {
  try {
    const response = await axios.get<{ users?: DashboardRecentUser[] }>('/api/admin/dashboard/recent-users')
    if (!response.data || !Array.isArray(response.data.users)) {
      throw new Error('[CRITICAL] Missing users array in response')
    }
    recentUsers.value = response.data.users
  } catch (error) {
    console.error('Failed to fetch recent users:', error)
    notifyLoadFailure()
  }
}

onMounted(() => {
  void fetchStats()
  void fetchSalesChart()
  void fetchRecentOrders()
  void fetchRecentUsers()
})
</script>

