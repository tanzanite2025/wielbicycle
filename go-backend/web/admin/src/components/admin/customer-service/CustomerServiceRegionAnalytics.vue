<template>
  <section class="rounded-3xl border bg-card p-4 shadow-sm">
    <div class="mb-3 flex flex-wrap items-center justify-between gap-3">
      <div>
        <h2 class="flex items-center gap-2 text-sm font-black uppercase tracking-tight">
          <BarChart3 class="size-4 text-primary" />
          {{ t('customerService.regions.title') }}
        </h2>
        <p class="mt-1 text-[14px] text-muted-foreground">
          {{ t('customerService.regions.description') }}
        </p>
      </div>
      <div class="flex items-center gap-2 text-[14px] font-bold text-muted-foreground">
        <span>{{ analytics?.date || '—' }}</span>
        <span>·</span>
        <span>{{ t('customerService.regions.totalConversations', { count: analytics?.total_conversations || 0 }) }}</span>
      </div>
    </div>

    <div v-if="loading" class="flex h-20 items-center justify-center text-muted-foreground">
      <LoaderCircle class="size-5 animate-spin" />
    </div>
    <div v-else-if="!regionRows.length" class="rounded-2xl border border-dashed p-4 text-[14px] text-muted-foreground">
      {{ t('customerService.regions.empty') }}
    </div>
    <div v-else class="grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
      <article
        v-for="region in regionRows"
        :key="region.region_label"
        class="rounded-2xl border bg-muted/25 p-3"
      >
        <div class="flex items-start justify-between gap-3">
          <div class="min-w-0">
            <p class="truncate text-sm font-black text-foreground">{{ region.region_label }}</p>
            <p class="mt-1 text-[14px] text-muted-foreground">
              {{ t('customerService.regions.membersAndVisitors', { members: region.member_count || 0, visitors: region.visitor_count || 0 }) }}
            </p>
          </div>
          <span class="rounded-full bg-primary/10 px-2 py-1 text-[14px] font-black text-primary">
            {{ region.count }}
          </span>
        </div>
        <div class="mt-3 h-1.5 overflow-hidden rounded-full bg-background">
          <div
            class="h-full rounded-full bg-primary"
            :style="{ width: `${Math.max(4, Number(region.percent || 0))}%` }"
          />
        </div>
        <p class="mt-2 text-[14px] font-bold text-muted-foreground">
          {{ Number(region.percent || 0).toFixed(1) }}%
        </p>
      </article>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { BarChart3, LoaderCircle } from '@lucide/vue'
import type { CustomerServiceAnalytics, CustomerServiceAnalyticsRegion } from '@/modules/customer-service/customerServiceTypes'
import { useAdminI18n } from '@/i18n'

const { t } = useAdminI18n()

const props = withDefaults(defineProps<{
  analytics?: CustomerServiceAnalytics | null
  loading?: boolean
}>(), {
  analytics: null,
  loading: false,
})

const regionRows = computed<CustomerServiceAnalyticsRegion[]>(() => props.analytics?.regions || [])
</script>

