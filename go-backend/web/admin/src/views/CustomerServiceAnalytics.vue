<template>
  <div class="flex min-h-0 flex-col gap-4 overflow-auto pb-2">
    <AdminPageHeader
      class="shrink-0"
      :title="t('customerService.analytics.title')"
      :description="t('customerService.analytics.description')"
    >
      <template #actions>
        <div class="flex flex-wrap items-end gap-2">
          <label class="space-y-1">
            <span class="block text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">{{ t('customerService.analytics.date') }}</span>
            <Input
              v-model="selectedDate"
              type="date"
              class="h-9 w-40"
              :disabled="loading"
              @change="loadAnalytics"
            />
          </label>
          <Button variant="outline" size="sm" class="h-9 rounded-full" :disabled="loading" @click="loadAnalytics">
            <RefreshCw :class="['size-3.5', { 'animate-spin': loading }]" />
            {{ t('customerService.analytics.refresh') }}
          </Button>
        </div>
      </template>
    </AdminPageHeader>

    <AdminStatsGrid class="shrink-0" :items="statItems" />

    <div class="grid gap-4 xl:grid-cols-[minmax(0,1.35fr)_minmax(340px,0.85fr)]">
      <CustomerServiceRegionAnalytics
        :analytics="analytics"
        :loading="loading"
      />

      <section class="rounded-3xl border bg-card p-4 shadow-sm">
        <div class="flex items-start justify-between gap-3">
          <div>
            <h2 class="flex items-center gap-2 text-sm font-black tracking-tight">
              <Clock3 class="size-4 text-primary" />
              {{ t('customerService.analytics.replyEfficiency') }}
            </h2>
            <p class="mt-1 text-[14px] text-muted-foreground">
              {{ t('customerService.analytics.replyEfficiencyDescription') }}
            </p>
          </div>
          <span class="rounded-full bg-primary/10 px-2 py-1 text-[14px] font-black text-primary">
            {{ t('customerService.analytics.matchedTurns', { count: analytics?.reply_interval_count || 0 }) }}
          </span>
        </div>

        <div class="mt-6">
          <p class="text-4xl font-black tracking-tight text-foreground">
            {{ averageReplyLabel }}
          </p>
          <p class="mt-1 text-[14px] font-bold text-muted-foreground">{{ t('customerService.analytics.averageReplyInterval') }}</p>
        </div>

        <dl class="mt-6 divide-y divide-border/70 border-y border-border/70">
          <div class="flex items-center justify-between gap-3 py-3 text-[14px]">
            <dt class="text-muted-foreground">{{ t('customerService.analytics.matchedReplyTurns') }}</dt>
            <dd class="font-black tabular-nums text-foreground">{{ analytics?.reply_interval_count || 0 }}</dd>
          </div>
          <div class="flex items-center justify-between gap-3 py-3 text-[14px]">
            <dt class="text-muted-foreground">{{ t('customerService.analytics.unansweredCustomerTurns') }}</dt>
            <dd class="font-black tabular-nums text-foreground">{{ analytics?.unanswered_customer_turns || 0 }}</dd>
          </div>
          <div class="flex items-center justify-between gap-3 py-3 text-[14px]">
            <dt class="text-muted-foreground">{{ t('customerService.analytics.date') }}</dt>
            <dd class="font-black tabular-nums text-foreground">{{ analytics?.date || selectedDate }}</dd>
          </div>
        </dl>
      </section>
    </div>

    <section class="border-y py-4">
      <div class="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h2 class="flex items-center gap-2 text-sm font-black tracking-tight">
            <ShoppingCart class="size-4 text-primary" />
            {{ t('customerService.analytics.conversion') }}
          </h2>
          <p class="mt-1 text-[14px] text-muted-foreground">
            {{ t('customerService.analytics.conversionDescription') }}
          </p>
        </div>
        <span class="rounded-full bg-emerald-500/10 px-2 py-1 text-[14px] font-black text-emerald-700">
          {{ conversionLabel }}
        </span>
      </div>

      <div class="mt-5 grid gap-4 sm:grid-cols-3">
        <div class="rounded-2xl border bg-muted/25 p-4">
          <p class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">{{ t('customerService.analytics.chattingMembers') }}</p>
          <p class="mt-2 text-2xl font-black tabular-nums text-foreground">{{ analytics?.member_customer_count || 0 }}</p>
          <p class="mt-1 text-[14px] text-muted-foreground">{{ t('customerService.analytics.uniqueCustomers') }}</p>
        </div>
        <div class="rounded-2xl border bg-muted/25 p-4">
          <p class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">{{ t('customerService.analytics.completedPayments') }}</p>
          <p class="mt-2 text-2xl font-black tabular-nums text-foreground">{{ analytics?.converted_member_customer_count || 0 }}</p>
          <p class="mt-1 text-[14px] text-muted-foreground">{{ t('customerService.analytics.paidOrdersOnDate') }}</p>
        </div>
        <div class="rounded-2xl border bg-primary/5 p-4">
          <p class="text-[14px] font-black uppercase tracking-widest text-primary/70">{{ t('customerService.analytics.memberConversionRate') }}</p>
          <p class="mt-2 text-2xl font-black tabular-nums text-primary">{{ conversionLabel }}</p>
          <p class="mt-1 text-[14px] text-muted-foreground">{{ t('customerService.analytics.attributableMembersOnly') }}</p>
        </div>
      </div>

      <p class="mt-4 flex items-start gap-2 text-[14px] leading-5 text-muted-foreground">
        <Info class="mt-0.5 size-3.5 shrink-0" />
        {{ t('customerService.analytics.anonymousAttributionNote') }}
      </p>
    </section>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import {
  Clock3,
  Info,
  MapPin,
  MessagesSquare,
  RefreshCw,
  ShoppingCart,
} from '@lucide/vue'
import { toast } from 'vue-sonner'
import AdminPageHeader from '@/components/admin/AdminPageHeader.vue'
import AdminStatsGrid from '@/components/admin/AdminStatsGrid.vue'
import CustomerServiceRegionAnalytics from '@/components/admin/customer-service/CustomerServiceRegionAnalytics.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import customerServiceApi from '@/api/customerService'
import type { CustomerServiceAnalytics } from '@/modules/customer-service/customerServiceTypes'
import { useAdminI18n } from '@/i18n'

const todayLocalDate = () => {
  const now = new Date()
  const year = now.getFullYear()
  const month = String(now.getMonth() + 1).padStart(2, '0')
  const day = String(now.getDate()).padStart(2, '0')
  return `${year}-${month}-${day}`
}

const adminTimezoneOffsetMinutes = () => -new Date().getTimezoneOffset()

const selectedDate = ref(todayLocalDate())
const analytics = ref<CustomerServiceAnalytics | null>(null)
const loading = ref(false)
const { t } = useAdminI18n()

const averageReplyLabel = computed(() => formatDuration(Number(analytics.value?.average_reply_interval_seconds || 0)))

const conversionLabel = computed(() => {
  const members = Number(analytics.value?.member_customer_count || 0)
  if (!members) return t('customerService.analytics.noData')
  return `${Number(analytics.value?.member_conversion_rate || 0).toFixed(1)}%`
})

const statItems = computed(() => [
  {
    key: 'conversations',
    label: t('customerService.analytics.conversationsOnDate'),
    value: Number(analytics.value?.total_conversations || 0),
    icon: MessagesSquare,
    tone: 'blue',
  },
  {
    key: 'regions',
    label: t('customerService.analytics.knownRegionConversations'),
    value: Number(analytics.value?.known_region_count || 0),
    icon: MapPin,
    tone: 'green',
  },
  {
    key: 'reply-interval',
    label: t('customerService.analytics.averageReplyInterval'),
    value: averageReplyLabel.value,
    icon: Clock3,
    tone: 'amber',
  },
  {
    key: 'conversion',
    label: t('customerService.analytics.memberConversionRate'),
    value: conversionLabel.value,
    icon: ShoppingCart,
    tone: 'coral',
  },
])

const formatDuration = (seconds: number) => {
  if (!Number.isFinite(seconds) || seconds <= 0) return t('customerService.analytics.noData')
  if (seconds < 60) return t('customerService.analytics.seconds', { count: Math.round(seconds) })

  const minutes = Math.floor(seconds / 60)
  const remainingSeconds = Math.round(seconds % 60)
  if (minutes < 60) return t('customerService.analytics.minutesAndSeconds', { minutes, seconds: remainingSeconds })

  const hours = Math.floor(minutes / 60)
  const remainingMinutes = minutes % 60
  return t('customerService.analytics.hoursAndMinutes', { hours, minutes: remainingMinutes })
}

const loadAnalytics = async () => {
  loading.value = true
  try {
    analytics.value = await customerServiceApi.getAnalytics({
      date: selectedDate.value,
      tz_offset_minutes: adminTimezoneOffsetMinutes(),
    })
  } catch (error) {
    console.error('Failed to fetch customer-service analytics:', error)
    analytics.value = null
    toast.error(t('customerService.analytics.loadFailed'))
  } finally {
    loading.value = false
  }
}

onMounted(loadAnalytics)
</script>

