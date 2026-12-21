<template>
  <details class="sm:col-span-2">
    <summary class="cursor-pointer underline">{{ t('checkout.destination.request') }}</summary>
    <form class="mt-3 grid gap-3 sm:grid-cols-2" @submit.prevent="submitDestinationCoverageRequest">
      <p class="sm:col-span-2">{{ t('checkout.destination.description') }}</p>
      <label>{{ t('checkout.stepper.shipping.countryRegion') }}
        <select v-model="destination.country" required class="checkout-input" @change="clearRequestLocalityAfterCountryChange">
          <option disabled value="">{{ t('checkout.stepper.shipping.selectCountry') }}</option>
          <option v-for="country in countries" :key="country.code" :value="country.code">{{ country.label }}</option>
        </select>
      </label>
      <label>{{ t('checkout.stepper.shipping.stateLabel') }}
        <input v-model.trim="destination.region" class="checkout-input" maxlength="120" />
      </label>
      <label>{{ t('checkout.stepper.shipping.city') }}
        <input v-model.trim="destination.city" class="checkout-input" maxlength="120" />
      </label>
      <label>{{ t('checkout.stepper.shipping.zip') }}
        <input v-model.trim="destination.postal_code" class="checkout-input" maxlength="32" />
      </label>
      <label>{{ t('checkout.modal.actions.email') }}
        <input v-model.trim="destination.reply_email" class="checkout-input" type="email" required maxlength="254" autocomplete="email" />
      </label>
      <button type="submit" class="underline" :disabled="pending || submitted">{{ t('checkout.destination.send') }}</button>
      <p v-if="submitted" role="status">{{ t('checkout.destination.received') }}</p>
      <p v-if="failed" role="alert">{{ t('checkout.destination.failed') }}</p>
    </form>
  </details>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from '#imports'
import { useApiRequest } from '~/composables/useApiRequest'
import { checkoutAddressCountryCodes } from '~/data/checkoutStateProvinceCatalog'
import { createCheckoutRequestUuid } from '~/utils/idempotency'

const props = defineProps<{ country: string; region: string; city: string; postalCode: string; email: string; cartKey: string }>()
const { t, locale } = useI18n()
const { request } = useApiRequest()
const countries = computed(() => {
  const labels = new Intl.DisplayNames([locale.value.replace('_', '-')], { type: 'region' })
  return checkoutAddressCountryCodes.map(code => ({ code, label: labels.of(code) || code }))
    .sort((a, b) => a.label.localeCompare(b.label))
})
const shippingLocality = computed(() => ({ country: props.country, region: props.region, city: props.city, postal_code: props.postalCode }))
const destination = reactive({ ...shippingLocality.value, reply_email: props.email })
const pending = ref(false)
const submitted = ref(false)
const failed = ref(false)
let requestId = ''
function clearRequestLocalityAfterCountryChange() {
  Object.assign(destination, { region: '', city: '', postal_code: '' })
}
watch(shippingLocality, (current, previous) => {
  if (destination.country === previous.country && destination.region === previous.region &&
      destination.city === previous.city && destination.postal_code === previous.postal_code) {
    Object.assign(destination, current)
  }
})
watch(() => props.email, (current, previous) => {
  if (destination.reply_email === previous) destination.reply_email = current
})
watch([destination, () => props.cartKey], () => {
  requestId = ''
  submitted.value = false
  failed.value = false
}, { deep: true, flush: 'sync' })
async function submitDestinationCoverageRequest() {
  if (pending.value || submitted.value) return
  let submittedId = requestId
  pending.value = true
  failed.value = false
  try {
    requestId ||= createCheckoutRequestUuid()
    submittedId = requestId
    await request('/checkout/shipping-destination-requests', {
      method: 'POST', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ ...destination, request_id: submittedId }),
    })
    if (requestId === submittedId) submitted.value = true
  } catch {
    if (requestId === submittedId) failed.value = true
  } finally {
    pending.value = false
  }
}
</script>
