<template>
  <div>
    <Button
      type="button"
      variant="outline"
      class="h-9 min-h-9 w-full min-w-0 justify-center px-2 text-sm"
      :disabled="loading"
      :aria-label="`编辑 SKU ${variant.sku || '待填写'} 成本资料`"
      @click="openHubDedicatedSupplierCostDialog"
    >
      <span class="block max-w-full truncate">{{ supplierCostSummary }}</span>
    </Button>

    <Dialog :open="dialogOpen" @update:open="updateHubDedicatedSupplierCostDialogOpenState">
      <DialogContent size="xl" mobile-height="available" class="max-h-[92dvh] overflow-y-auto">
        <DialogHeader>
          <DialogTitle>{{ variant.sku || 'SKU' }} 成本资料</DialogTitle>
          <DialogDescription>填写该 SKU 的单位成本和供应商信息，点完成后金额显示在 SKU 成本列。</DialogDescription>
        </DialogHeader>
        <HubDedicatedProductCostProfitSection
          v-if="dialogDraft"
          :variants="[variant]"
          :drafts="[dialogDraft]"
          :currency="currency"
          :can-edit="canEdit"
          :loading="loading"
          :saving="saving"
          :pending="pending"
          :error="error"
          :last-saved-at="lastSavedAt"
          :hide-variant-tabs="true"
          @retry="emit('retry')"
        />
        <DialogFooter>
          <Button type="button" variant="outline" @click="updateHubDedicatedSupplierCostDialogOpenState(false)">取消</Button>
          <Button type="button" :disabled="!canEdit || !dialogDraft" @click="applyHubDedicatedSupplierCostDialogDraft">完成</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import HubDedicatedProductCostProfitSection from '@/components/admin/product/HubDedicatedProductCostProfitSection.vue'
import type { ProductSupplierCostProfitDraft } from '@/composables/product/useProductSupplierCostProfitDraft'
import { formatMinorMoney } from '@/lib/dashboardPresentation'
import type { ProductVariantForm } from '@/modules/product/productEditorTypes'

const props = withDefaults(defineProps<{
  variant: ProductVariantForm
  draft: ProductSupplierCostProfitDraft
  currency?: string
  canEdit?: boolean
  loading?: boolean
  saving?: boolean
  pending?: boolean
  error?: string
  lastSavedAt?: string
}>(), {
  currency: 'USD',
  canEdit: false,
  loading: false,
  saving: false,
  pending: false,
  error: '',
  lastSavedAt: '',
})

const emit = defineEmits<{
  (event: 'retry'): void
}>()

const dialogOpen = ref(false)
const dialogDraft = ref<ProductSupplierCostProfitDraft | null>(null)
const supplierCostSummary = computed(() => {
  if (!props.draft.unitCostKnown || props.draft.unitCostMinor == null) return '未填写'
  return formatMinorMoney(props.draft.unitCostMinor, props.draft.currency || props.currency)
})

const openHubDedicatedSupplierCostDialog = (): void => {
  dialogDraft.value = { ...props.draft }
  dialogOpen.value = true
}

const updateHubDedicatedSupplierCostDialogOpenState = (open: boolean): void => {
  dialogOpen.value = open
  if (open) return
  dialogDraft.value = null
}

const applyHubDedicatedSupplierCostDialogDraft = (): void => {
  if (!dialogDraft.value) return
  Object.assign(props.draft, dialogDraft.value)
  updateHubDedicatedSupplierCostDialogOpenState(false)
}
</script>
