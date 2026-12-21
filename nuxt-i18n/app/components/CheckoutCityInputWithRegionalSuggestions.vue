<template>
  <div>
    <label>
      <span class="checkout-label">{{ t('checkout.stepper.shipping.city') }}</span>
      <input ref="cityInput" v-model.trim="city" class="checkout-input" type="text"
        autocomplete="shipping address-level2" :list="manual ? undefined : listId" />
    </label>
    <datalist :id="listId"><option v-for="name in suggestions" :key="name" :value="name" /></datalist>
    <button v-if="country && !manual" type="button" class="text-sm underline" @click="enterDeliveryCityManually">
      {{ t('checkout.destination.manualCity') }}
    </button>
  </div>
</template>
<script setup lang="ts">
import { ref, useId, watch } from 'vue'
import { useI18n } from '#imports'
import { useApiRequest } from '~/composables/useApiRequest'
import { unwrapApiEnvelope, type ApiEnvelope } from '~/utils/apiEnvelope'

const props = defineProps<{ country: string; state: string }>()
const city = defineModel<string>({ required: true })
const { t } = useI18n()
const { request } = useApiRequest()
const suggestions = ref<string[]>([])
const manual = ref(false)
const cityInput = ref<HTMLInputElement>()
const listId = useId()
function enterDeliveryCityManually() {
  manual.value = true
  cityInput.value?.focus()
}
watch(() => [props.country, props.state], () => { manual.value = false })
watch(() => [props.country, props.state, city.value, manual.value] as const, ([country, state, q, manualEntry], _, onCleanup) => {
  suggestions.value = []
  if (!country || !state || manualEntry) return
  const controller = new AbortController()
  const timer = setTimeout(async () => {
    try {
      const result = await request<ApiEnvelope<string[]>>('/checkout/city-suggestions', { query: { country, state, q }, signal: controller.signal })
      if (!controller.signal.aborted) suggestions.value = unwrapApiEnvelope(result) || []
    } catch { /* City suggestions are optional; keep the entered delivery address. */ }
  }, 180)
  onCleanup(() => { clearTimeout(timer); controller.abort() })
}, { immediate: true })
</script>
