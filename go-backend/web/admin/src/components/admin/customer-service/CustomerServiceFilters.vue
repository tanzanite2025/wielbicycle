<template>
  <AdminFilterPanel>
    <form class="grid gap-3 lg:grid-cols-4 lg:gap-2 xl:grid-cols-[minmax(220px,2.4fr)_repeat(4,minmax(110px,1fr))_auto] xl:gap-3" @submit.prevent="emit('apply')">
      <label class="block min-w-0 space-y-1 lg:col-span-2 xl:col-span-1">
        <span class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/70 block">{{ t('customerService.filters.search') }}</span>
        <div class="relative">
          <Search class="pointer-events-none absolute left-3 top-1/2 size-3.5 -translate-y-1/2 text-muted-foreground/60" />
          <Input v-model="filters.search" class="h-9 w-full pl-9" :placeholder="t('customerService.filters.searchPlaceholder')" />
        </div>
      </label>

      <label class="block space-y-1 min-w-0">
        <span class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/70 block">{{ t('customerService.filters.view') }}</span>
        <Select v-model="filters.view">
          <SelectTrigger class="h-9 w-full"><SelectValue /></SelectTrigger>
          <SelectContent>
            <SelectItem value="inbox">{{ t('customerService.filters.inbox') }}</SelectItem>
            <SelectItem value="closed">{{ t('customerService.filters.closed') }}</SelectItem>
            <SelectItem value="archived">{{ t('customerService.filters.archived') }}</SelectItem>
            <SelectItem value="all">{{ t('customerService.filters.all') }}</SelectItem>
          </SelectContent>
        </Select>
      </label>

      <label class="block space-y-1 min-w-0">
        <span class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/70 block">{{ t('customerService.filters.status') }}</span>
        <Select v-model="filters.status">
          <SelectTrigger class="h-9 w-full"><SelectValue /></SelectTrigger>
          <SelectContent>
            <SelectItem value="all">{{ t('customerService.filters.all') }}</SelectItem>
            <SelectItem value="pending">{{ t('customerService.filters.pending') }}</SelectItem>
            <SelectItem value="active">{{ t('customerService.filters.active') }}</SelectItem>
            <SelectItem value="closed">{{ t('customerService.filters.closed') }}</SelectItem>
          </SelectContent>
        </Select>
      </label>

      <label class="block space-y-1 min-w-0">
        <span class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/70 block">{{ t('customerService.filters.identity') }}</span>
        <Select v-model="filters.identity">
          <SelectTrigger class="h-9 w-full"><SelectValue /></SelectTrigger>
          <SelectContent>
            <SelectItem value="all">{{ t('customerService.filters.allCustomers') }}</SelectItem>
            <SelectItem value="account">{{ t('customerService.filters.member') }}</SelectItem>
            <SelectItem value="anonymous">{{ t('customerService.filters.anonymousVisitor') }}</SelectItem>
          </SelectContent>
        </Select>
      </label>

      <label class="block space-y-1 min-w-0">
        <span class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/70 block">{{ t('customerService.filters.unread') }}</span>
        <Select v-model="filters.unread">
          <SelectTrigger class="h-9 w-full"><SelectValue /></SelectTrigger>
          <SelectContent>
            <SelectItem value="all">{{ t('customerService.filters.all') }}</SelectItem>
            <SelectItem value="unread">{{ t('customerService.filters.unreadOnly') }}</SelectItem>
          </SelectContent>
        </Select>
      </label>

      <div class="flex min-w-0 flex-wrap items-center gap-2 self-end lg:col-span-2 xl:col-span-1 xl:flex-nowrap">
        <Button type="submit" class="h-9 shrink-0 justify-center rounded-full px-3 font-black text-[14px] uppercase tracking-wider" :disabled="loading">
          <Search class="size-3.5" />
          {{ t('customerService.filters.query') }}
        </Button>
        <Button type="button" variant="outline" class="h-9 shrink-0 justify-center rounded-full px-3 font-black text-[14px] uppercase tracking-wider" @click="emit('reset')">
          <RotateCcw class="size-3.5" />
          {{ t('customerService.filters.reset') }}
        </Button>
        <Button type="button" variant="outline" class="h-9 shrink-0 justify-center rounded-full px-3 font-black text-[14px] uppercase tracking-wider" @click="emit('open-notification-settings')">
          <Bell class="size-3.5" />
          {{ t('customerService.filters.notificationSettings') }}
        </Button>
      </div>
    </form>
  </AdminFilterPanel>
</template>

<script setup lang="ts">
import { Bell, RotateCcw, Search } from '@lucide/vue'
import AdminFilterPanel from '@/components/admin/AdminFilterPanel.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { useAdminI18n } from '@/i18n'

interface CustomerServiceFiltersState {
  search: string
  view: string
  status: string
  identity: string
  unread: string
  [key: string]: string
}

withDefaults(defineProps<{
  filters: CustomerServiceFiltersState
  loading?: boolean
}>(), {
  loading: false,
})

const emit = defineEmits<{
  (event: 'apply'): void
  (event: 'reset'): void
  (event: 'open-notification-settings'): void
}>()

const { t } = useAdminI18n()
</script>
