<template>
  <AdminFilterPanel class="shrink-0">
    <form
      class="grid grid-cols-1 gap-3 xl:grid-cols-[150px_220px_220px_minmax(0,1fr)_auto]"
      @submit.prevent="apply"
    >
      <label class="block space-y-1">
        <span class="block text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">{{ t('pageFeedback.statusLabel') }}</span>
        <select v-model="draft.status" class="h-9 w-full rounded-md border border-dashed border-border bg-background px-3 text-sm">
          <option v-for="status in pageFeedbackStatuses" :key="status" :value="status">{{ pageFeedbackStatusLabel(status) }}</option>
          <option value="all">{{ pageFeedbackStatusLabel('all') }}</option>
        </select>
      </label>

      <label class="block space-y-1">
        <span class="block text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">{{ t('pageFeedback.filters.pagePath') }}</span>
        <Input v-model="draft.pagePath" placeholder="/membershipandpoints/exchange" />
      </label>

      <label class="block space-y-1">
        <span class="block text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">{{ t('pageFeedback.threadKey') }}</span>
        <Input v-model="draft.threadKey" placeholder="membership-exchange" />
      </label>

      <label class="block space-y-1">
        <span class="block text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">{{ t('pageFeedback.filters.search') }}</span>
        <Input v-model="draft.search" :placeholder="t('pageFeedback.filters.searchPlaceholder')" />
      </label>

      <div class="flex items-end gap-2">
        <Button type="submit" class="h-9 px-3 text-[14px] font-black uppercase tracking-wider" :disabled="loading">
          <Search class="size-3.5" />
          {{ t('pageFeedback.filters.search') }}
        </Button>
        <Button type="button" variant="outline" class="h-9 px-3 text-[14px] font-black uppercase tracking-wider" @click="reset">
          {{ t('pageFeedback.filters.reset') }}
        </Button>
      </div>
    </form>
  </AdminFilterPanel>
</template>

<script setup lang="ts">
import { reactive, watch } from 'vue'
import { Search } from '@lucide/vue'
import AdminFilterPanel from '@/components/admin/AdminFilterPanel.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { useAdminI18n } from '@/i18n'
import { pageFeedbackStatuses, pageFeedbackStatusLabel, type PageFeedbackFiltersState } from '@/modules/content-feedback/pageFeedbackTypes'

const { t } = useAdminI18n()

const props = defineProps<{
  filters: PageFeedbackFiltersState
  loading: boolean
}>()

const emit = defineEmits<{
  apply: [filters: PageFeedbackFiltersState]
  reset: []
}>()

const draft = reactive<PageFeedbackFiltersState>({ ...props.filters })

watch(
  () => props.filters,
  (value) => Object.assign(draft, value),
  { deep: true },
)

const apply = (): void => {
  emit('apply', {
    status: draft.status,
    pagePath: draft.pagePath.trim(),
    threadKey: draft.threadKey.trim(),
    search: draft.search.trim(),
  })
}

const reset = (): void => {
  emit('reset')
}
</script>

