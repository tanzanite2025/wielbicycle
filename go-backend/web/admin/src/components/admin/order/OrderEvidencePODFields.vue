<template>
  <section class="space-y-3 rounded-2xl border border-dashed border-border/80 p-3">
    <div>
      <span class="field-label">{{ t('orderEvidencePage.pod.title') }}</span>
      <p class="mt-1 text-[14px] text-muted-foreground">
        {{ t('orderEvidencePage.pod.description') }}
      </p>
    </div>

    <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
      <label class="block space-y-1">
        <span class="field-label">{{ t('orderEvidencePage.pod.trackingNumber') }}</span>
        <Input
          :model-value="modelValue.tracking_number"
          :placeholder="t('orderEvidencePage.pod.trackingNumberExample')"
          :disabled="disabled"
          @update:model-value="updateText('tracking_number', $event)"
        />
      </label>
      <label class="block space-y-1">
        <span class="field-label">{{ t('orderEvidencePage.pod.deliveredAt') }}</span>
        <Input
          type="datetime-local"
          :model-value="modelValue.delivered_at"
          :disabled="disabled"
          @update:model-value="updateText('delivered_at', $event)"
        />
      </label>
    </div>

    <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
      <label class="block space-y-1">
        <span class="field-label">{{ t('orderEvidencePage.pod.recipient') }}</span>
        <Input
          :model-value="modelValue.recipient_name"
          :placeholder="t('orderEvidencePage.pod.recipientExample')"
          :disabled="disabled"
          @update:model-value="updateText('recipient_name', $event)"
        />
      </label>
      <label class="block space-y-1">
        <span class="field-label">{{ t('orderEvidencePage.pod.proofReference') }}</span>
        <Input
          :model-value="modelValue.proof_reference"
          :placeholder="t('orderEvidencePage.pod.proofReferenceExample')"
          :disabled="disabled"
          @update:model-value="updateText('proof_reference', $event)"
        />
      </label>
    </div>

    <label class="block space-y-1">
      <span class="field-label">{{ t('orderEvidencePage.pod.deliveryNote') }}</span>
      <Textarea
        :model-value="modelValue.delivery_note"
        class="min-h-20"
        :placeholder="t('orderEvidencePage.pod.deliveryNoteExample')"
        :disabled="disabled"
        @update:model-value="updateText('delivery_note', $event)"
      />
    </label>
  </section>
</template>

<script setup lang="ts">
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import type { OrderEvidenceSignedPODForm } from '@/modules/order/orderEvidenceStructuredTypes'
import { useAdminI18n } from '@/i18n'

const { t } = useAdminI18n()

const props = withDefaults(defineProps<{
  modelValue: OrderEvidenceSignedPODForm
  disabled?: boolean
}>(), {
  disabled: false,
})

const emit = defineEmits<{
  (event: 'update:modelValue', value: OrderEvidenceSignedPODForm): void
}>()

const updateText = (
  key: keyof OrderEvidenceSignedPODForm,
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
