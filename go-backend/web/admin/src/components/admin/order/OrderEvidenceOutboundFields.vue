<template>
  <section class="space-y-3 rounded-2xl border border-dashed border-border/80 p-3">
    <div>
      <span class="field-label">{{ t('orderEvidencePage.outbound.title') }}</span>
      <p class="mt-1 text-[14px] text-muted-foreground">
        {{ t('orderEvidencePage.outbound.description') }}
      </p>
    </div>

    <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
      <label class="block space-y-1">
        <span class="field-label">{{ t('orderEvidencePage.outbound.grossWeight') }}</span>
        <Input
          type="number"
          min="1"
          step="1"
          inputmode="numeric"
          :model-value="displayNumber(modelValue.gross_weight_g)"
          :placeholder="t('orderEvidencePage.outbound.grossWeightExample')"
          :disabled="disabled"
          @update:model-value="updateNumber('gross_weight_g', $event)"
        />
      </label>
      <label class="block space-y-1">
        <span class="field-label">{{ t('orderEvidencePage.outbound.packages') }}</span>
        <Input
          type="number"
          min="1"
          max="100"
          step="1"
          inputmode="numeric"
          :model-value="displayNumber(modelValue.package_count)"
          :placeholder="t('orderEvidencePage.outbound.packagesExample')"
          :disabled="disabled"
          @update:model-value="updateNumber('package_count', $event)"
        />
      </label>
    </div>

    <label class="block space-y-1">
      <span class="field-label">{{ t('orderEvidencePage.outbound.packagingMethod') }}</span>
      <Input
        :model-value="modelValue.packaging_method"
        :placeholder="t('orderEvidencePage.outbound.packagingMethodExample')"
        :disabled="disabled"
        @update:model-value="updateText('packaging_method', $event)"
      />
    </label>

    <label class="block space-y-1">
      <span class="field-label">{{ t('orderEvidencePage.outbound.packagingNote') }}</span>
      <Textarea
        :model-value="modelValue.packaging_note"
        class="min-h-20"
        :placeholder="t('orderEvidencePage.outbound.packagingNoteExample')"
        :disabled="disabled"
        @update:model-value="updateText('packaging_note', $event)"
      />
    </label>
  </section>
</template>

<script setup lang="ts">
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import type { OrderEvidenceOutboundWeightPackagingForm } from '@/modules/order/orderEvidenceStructuredTypes'
import { useAdminI18n } from '@/i18n'

const { t } = useAdminI18n()

const props = withDefaults(defineProps<{
  modelValue: OrderEvidenceOutboundWeightPackagingForm
  disabled?: boolean
}>(), {
  disabled: false,
})

const emit = defineEmits<{
  (event: 'update:modelValue', value: OrderEvidenceOutboundWeightPackagingForm): void
}>()

const displayNumber = (value: number | null): string => (
  value === null || value === undefined ? '' : String(value)
)

const updateNumber = (
  key: 'gross_weight_g' | 'package_count',
  value: string | number,
): void => {
  const parsed = Number(String(value).trim())
  emit('update:modelValue', {
    ...props.modelValue,
    [key]: Number.isFinite(parsed) && parsed > 0 ? Math.trunc(parsed) : null,
  })
}

const updateText = (
  key: 'packaging_method' | 'packaging_note',
  value: string | number,
): void => {
  emit('update:modelValue', {
    ...props.modelValue,
    [key]: String(value),
  })
}
</script>

<style scoped>
.field-label {
  display: block;
  font-size: 14px;
  font-weight: 900;
  letter-spacing: 0.08em;
  text-transform: uppercase;
  color: hsl(var(--muted-foreground) / 0.75);
}
</style>
