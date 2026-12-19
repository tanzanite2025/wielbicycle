<template>
  <Dialog :open="open" @update:open="emit('update:open', $event)">
    <DialogContent
      size="full"
      mobile-height="available"
      class="h-[min(88dvh,60rem)] max-h-[calc(100dvh-2rem)] grid-rows-[auto_minmax(0,1fr)] gap-0 rounded-2xl p-0"
      @open-auto-focus.prevent
    >
      <DialogHeader class="shrink-0 border-b px-5 py-4 pr-14">
        <DialogTitle>{{ dialogTitle }}</DialogTitle>
        <DialogDescription class="sr-only">{{ dialogDescription }}</DialogDescription>
      </DialogHeader>

      <div class="min-h-0 overflow-hidden p-3 sm:p-4">
        <CustomerServiceInboxWorkbench
          v-if="open"
          :show-header="false"
          :show-stats="false"
        />
      </div>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import CustomerServiceInboxWorkbench from '@/components/admin/customer-service/CustomerServiceInboxWorkbench.vue'
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { useAdminI18n } from '@/i18n'
import { computed } from 'vue'

interface CustomerServiceInboxDialogProps {
  open?: boolean
  title?: string
  description?: string
}

const props = withDefaults(defineProps<CustomerServiceInboxDialogProps>(), {
  open: false,
  title: '',
  description: '',
})

const { t } = useAdminI18n()
const dialogTitle = computed(() => props.title || t('customerService.title'))
const dialogDescription = computed(() => props.description || t('customerService.description'))

const emit = defineEmits<{
  (event: 'update:open', value: boolean): void
}>()
</script>
