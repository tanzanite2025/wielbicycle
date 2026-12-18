<template>
  <section class="shrink-0 space-y-3 rounded-lg border border-dashed border-border/80 bg-card p-3" :aria-label="t('pageFeedback.risk.title')">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <div class="flex min-w-0 items-center gap-2">
        <ShieldAlert class="size-4 shrink-0 text-muted-foreground" />
        <div class="min-w-0">
          <h2 class="truncate text-sm font-black">{{ t('pageFeedback.risk.title') }}</h2>
          <p class="text-[14px] text-muted-foreground">{{ t('pageFeedback.risk.window', { hours: overview?.window_hours || 24 }) }}</p>
        </div>
      </div>
      <AdminStatusBadge v-if="overview" :tone="pageFeedbackRiskTone(overview.level)">
        {{ pageFeedbackRiskLabel(overview.level) }}
      </AdminStatusBadge>
      <span v-else class="text-[14px] text-muted-foreground">{{ loading ? t('common.loading') : t('pageFeedback.risk.unavailable') }}</span>
    </div>

    <div v-if="overview" class="space-y-3">
      <AdminStatsGrid :items="statItems" />

      <div class="grid grid-cols-1 gap-3 xl:grid-cols-2">
        <div class="min-w-0 rounded-md border border-border/70 bg-muted/10 p-3">
          <div class="mb-2 flex items-center gap-2">
            <MessageSquareWarning class="size-3.5 text-muted-foreground" />
            <h3 class="text-[14px] font-bold">{{ t('pageFeedback.risk.hotPages') }}</h3>
          </div>
          <div v-if="overview.hot_pages.length" class="space-y-1">
            <button
              v-for="page in overview.hot_pages"
              :key="`${page.page_path}:${page.thread_key}`"
              type="button"
              class="flex w-full min-w-0 items-center justify-between gap-3 rounded-md px-2 py-1.5 text-left transition-colors hover:bg-muted"
              :title="t('pageFeedback.risk.filterFeedback', { target: displayPageFeedbackPath(page) })"
              @click="emit('filter-page', {
                kind: page.filter_kind || (page.page_path ? 'page_path' : 'thread_key'),
                value: page.filter_value || page.page_path || page.thread_key,
              })"
            >
              <span class="min-w-0">
                <span class="block truncate text-[14px] font-semibold">{{ displayPageFeedbackTitle(page) }}</span>
                <span class="block truncate font-mono text-[14px] text-muted-foreground">{{ displayPageFeedbackPath(page) }}</span>
              </span>
              <span class="shrink-0 text-right text-[14px] text-muted-foreground">
                <strong class="block text-[14px] tabular-nums text-foreground">{{ page.feedback_count }}</strong>
                {{ t('pageFeedback.risk.pendingCount', { count: page.pending_count }) }}
              </span>
            </button>
          </div>
          <p v-else class="text-[14px] text-muted-foreground">{{ t('pageFeedback.risk.noHotPages') }}</p>
        </div>

        <div class="min-w-0 rounded-md border border-border/70 bg-muted/10 p-3">
          <div class="mb-2 flex items-center gap-2">
            <Fingerprint class="size-3.5 text-muted-foreground" />
            <h3 class="text-[14px] font-bold">{{ t('pageFeedback.risk.sourceBursts') }}</h3>
          </div>
          <div v-if="overview.source_bursts.length" class="space-y-1">
            <div
              v-for="source in overview.source_bursts"
              :key="source.source_hash_preview"
              class="flex min-w-0 items-center justify-between gap-3 rounded-md px-2 py-1.5"
            >
              <span class="min-w-0">
                <span class="block truncate font-mono text-[14px]">{{ displaySourceHashPreview(source.source_hash_preview) }}</span>
                <span class="block text-[14px] text-muted-foreground">{{ t('pageFeedback.risk.pagesWithFeedback', { count: source.page_count }) }}</span>
              </span>
              <span class="shrink-0 text-right text-[14px] text-muted-foreground">
                <strong class="block text-[14px] tabular-nums text-foreground">{{ source.feedback_count }}</strong>
                {{ t('pageFeedback.risk.pendingCount', { count: source.pending_count }) }}
              </span>
            </div>
          </div>
          <p v-else class="text-[14px] text-muted-foreground">{{ t('pageFeedback.risk.noSourceBursts') }}</p>
        </div>
      </div>

      <p v-if="overview.rate_limit.unavailable" class="text-[14px] text-amber-700">
        {{ t('pageFeedback.risk.rateLimitUnavailable') }}
      </p>
      <p v-else-if="overview.rate_limit.redis_unavailable > 0 || overview.rate_limit.fallback_total > 0" class="text-[14px] text-muted-foreground">
        {{ t('pageFeedback.risk.rateLimitFallbackSummary', {
          unavailableCount: overview.rate_limit.redis_unavailable,
          blockedCount: overview.rate_limit.fallback_total,
        }) }}
      </p>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { Fingerprint, MessageSquareWarning, ShieldAlert } from '@lucide/vue'
import AdminStatsGrid from '@/components/admin/AdminStatsGrid.vue'
import AdminStatusBadge from '@/components/admin/AdminStatusBadge.vue'
import type { PageFeedbackRiskOverview } from '@/api/pageFeedback'
import { useAdminI18n } from '@/i18n'
import {
  displayPageFeedbackPath,
  displayPageFeedbackTitle,
  displaySourceHashPreview,
  pageFeedbackRiskLabel,
  pageFeedbackRiskTone,
} from '@/modules/content-feedback/pageFeedbackTypes'

const { t } = useAdminI18n()

const props = defineProps<{
  overview: PageFeedbackRiskOverview | null
  loading: boolean
}>()

const emit = defineEmits<{
  'filter-page': [filter: { kind: 'page_path' | 'thread_key'; value: string }]
}>()

const statItems = computed(() => {
  if (!props.overview) return []
  const totals = props.overview.totals
  const rateLimit = props.overview.rate_limit
  return [
    { key: 'pending', label: t('pageFeedback.status.pending'), value: totals.pending_total, tone: 'amber', icon: ShieldAlert },
    { key: 'stale', label: t('pageFeedback.risk.pendingOver24Hours'), value: totals.pending_over_24h, tone: 'coral', icon: MessageSquareWarning },
    { key: 'last-hour', label: t('pageFeedback.risk.pastHour'), value: totals.last_hour_total, tone: 'blue', icon: Fingerprint },
    {
      key: 'blocked',
      label: t('pageFeedback.risk.rateLimitBlocks'),
      value: rateLimit.total,
      tone: rateLimit.total > 0 ? 'coral' : 'green',
      icon: ShieldAlert,
    },
  ]
})

</script>

