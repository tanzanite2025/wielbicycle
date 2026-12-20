<template>
 <section class="rounded-[24px] border border-dashed border-border/80 bg-card p-4 shadow-none">
 <div class="flex flex-col gap-3 xl:flex-row xl:items-start xl:justify-between">
 <div class="min-w-0">
          <p class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/60">{{ t('urlRouteCatalog.controlPanel') }}</p>
          <h2 class="mt-1 text-sm font-black">{{ t('urlRouteCatalog.filterTitle') }}</h2>
        <p class="mt-1 text-[14px] text-muted-foreground">
          <template v-if="mode !== 'canonical'">当前语言 {{ localeLabel }} 显示 {{ paginationTotal }} 条。点击上方“未检查”可筛出待检查 URL，勾选后执行检查。每个 URL 只保留最近一次结果，移出清单的路径自动清理。</template>
          <template v-else>当前语言 {{ localeLabel }} 显示 {{ paginationTotal }} 条。点击“未检查”筛出待检查的冲突路由，勾选后执行检查。</template>
        </p>
      </div>
 <div class="shrink-0 text-left text-[14px] font-mono text-muted-foreground xl:text-right">
        <p>{{ t('urlRouteCatalog.manifest') }} · {{ stats.manifest_version || '未同步' }}</p>
        <p class="mt-1">{{ t('urlRouteCatalog.lastSync') }} · {{ formatRouteCatalogDate(stats.last_synced_at) }}</p>
        <p class="mt-1">{{ t('urlRouteCatalog.lastCheck') }} · {{ formatRouteCatalogDate(stats.last_checked_at) }}</p>
      </div>
    </div>

 <form class="mt-4 grid grid-cols-1 gap-3 md:grid-cols-2 xl:grid-cols-[minmax(220px,1.5fr)_repeat(4,minmax(120px,1fr))_auto]" @submit.prevent="emit('apply')">
 <label class="block space-y-1">
 <span class="block text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">{{ t('urlRouteCatalog.filters.search') }}</span>
        <Input v-model="filters.search" placeholder="标题、路径、slug 或来源键" />
      </label>

 <label class="block space-y-1">
 <span class="block text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">{{ t('urlRouteCatalog.filters.source') }}</span>
        <Select v-model="filters.source_type">
          <SelectTrigger><SelectValue placeholder="全部来源" /></SelectTrigger>
          <SelectContent>
            <SelectItem value="all">全部来源</SelectItem>
            <SelectItem value="static">静态页面</SelectItem>
            <SelectItem value="product">产品</SelectItem>
            <SelectItem value="blog">Blog</SelectItem>
            <SelectItem v-if="mode !== 'canonical'" value="alias">兼容路由</SelectItem>
          </SelectContent>
        </Select>
      </label>

 <label class="block space-y-1">
 <span class="block text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">{{ t('urlRouteCatalog.filters.entry') }}</span>
        <Select v-model="filters.entry_status">
          <SelectTrigger><SelectValue placeholder="全部台账状态" /></SelectTrigger>
          <SelectContent>
            <SelectItem value="all">全部台账状态</SelectItem>
            <SelectItem value="active">有效</SelectItem>
            <SelectItem v-if="mode !== 'canonical'" value="alias">兼容</SelectItem>
            <SelectItem value="duplicate">重复</SelectItem>
          </SelectContent>
        </Select>
      </label>

 <label class="block space-y-1">
 <span class="block text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">{{ t('urlRouteCatalog.filters.check') }}</span>
        <Select v-model="filters.check_status">
          <SelectTrigger><SelectValue placeholder="全部检查状态" /></SelectTrigger>
          <SelectContent>
            <SelectItem value="all">全部检查状态</SelectItem>
            <SelectItem value="checked">已检查</SelectItem>
            <SelectItem value="unchecked">未检查</SelectItem>
            <SelectItem value="ok">正常</SelectItem>
            <SelectItem value="redirect">发生跳转</SelectItem>
            <SelectItem value="redirect_chain">重定向链</SelectItem>
            <SelectItem value="redirect_target_mismatch">跳转目标不一致</SelectItem>
            <SelectItem value="not_found">404</SelectItem>
            <SelectItem value="server_error">5xx</SelectItem>
            <SelectItem value="canonical_mismatch">Canonical 不一致</SelectItem>
            <SelectItem value="error">检查失败</SelectItem>
          </SelectContent>
        </Select>
      </label>

 <label class="block space-y-1">
 <span class="block text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">{{ t('urlRouteCatalog.filters.searchable') }}</span>
        <Select v-model="filters.searchable">
          <SelectTrigger><SelectValue placeholder="全部搜索属性" /></SelectTrigger>
          <SelectContent>
            <SelectItem value="all">全部搜索属性</SelectItem>
            <SelectItem value="true">可被全局搜索</SelectItem>
            <SelectItem value="false">不进入全局搜索</SelectItem>
          </SelectContent>
        </Select>
      </label>

 <div class="flex items-end gap-2">
 <Button type="submit" class="h-9 px-3 text-[14px] font-black uppercase tracking-wider" :disabled="loading">
 <Search class="size-3.5" />
          查询
        </Button>
 <Button type="button" variant="outline" class="h-9 px-3 text-[14px] font-black uppercase tracking-wider" :disabled="loading" @click="emit('reset')">
          重置
        </Button>
      </div>
    </form>

 <div class="mt-4 flex flex-col gap-3 border-t border-dashed border-border/70 pt-3 text-[14px] sm:flex-row sm:items-center sm:justify-between">
      <label v-if="mode !== 'canonical'" class="flex items-center gap-2">
        <Switch v-model="filters.includeAliases" size="sm" />
        <span>显示兼容路由</span>
 <span class="text-muted-foreground">如 /faq、旧产品路径</span>
      </label>
 <span class="font-mono text-[14px] text-muted-foreground">
        可搜索 {{ stats.searchable }} · 可检查 {{ stats.checkable }} · 已检查 {{ stats.checked }} · 未检查 {{ stats.unchecked }}
      </span>
    </div>
  </section>
</template>

<script setup lang="ts">
import { Search } from '@lucide/vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Switch } from '@/components/ui/switch'
import type { StorefrontRouteCatalogFilters } from '@/composables/url-management/useStorefrontRouteCatalog'
import type { StorefrontRouteCatalogStats } from '@/modules/url-management/routeCatalogTypes'
import { formatRouteCatalogDate } from '@/modules/url-management/routeCatalogPresentation'
import { useAdminI18n } from '@/i18n'

const { t } = useAdminI18n()

defineProps<{
  filters: StorefrontRouteCatalogFilters
  stats: StorefrontRouteCatalogStats
  paginationTotal: number
  localeLabel: string
  mode?: 'catalog' | 'canonical'
  loading?: boolean
}>()

const emit = defineEmits<{
  (event: 'apply'): void
  (event: 'reset'): void
}>()
</script>
