import { computed, ref, watch } from 'vue'
import { useApiRequest } from '~/composables/useApiRequest'
import { unwrapApiEnvelope, type ApiEnvelope } from '~/utils/apiEnvelope'

interface CheckoutDestinationCoverage {
  country: string
  all_subdivisions: boolean
  subdivisions: string[]
}

export function useCartShippingDestinationsWithEnabledTaxRules(
  cartRequestKey: () => string,
  previewProductId?: () => number | undefined,
) {
  const { request } = useApiRequest()
  const destinations = ref<CheckoutDestinationCoverage[]>([])
  const status = ref<'idle' | 'loading' | 'ready' | 'error'>('idle')
  const retryCount = ref(0)
  watch([cartRequestKey, () => previewProductId?.(), retryCount], async ([key, preview], _, onCleanup) => {
    destinations.value = []
    if (!key || !import.meta.client) {
      status.value = 'idle'
      return
    }
    const controller = new AbortController()
    onCleanup(() => controller.abort())
    status.value = 'loading'
    try {
      const response = await request<ApiEnvelope<CheckoutDestinationCoverage[]>>('/checkout/shipping-destinations', {
        query: { preview_product_id: preview }, signal: controller.signal,
      })
      if (controller.signal.aborted) return
      const coverage = unwrapApiEnvelope(response)
      if (!Array.isArray(coverage)) throw new Error('Invalid checkout destination response')
      destinations.value = coverage
      status.value = 'ready'
    } catch {
      if (!controller.signal.aborted) status.value = 'error'
    }
  }, { immediate: true })
  const countryCodes = computed(() => destinations.value.map(destination => destination.country))
  const retryDestinationLookup = () => { retryCount.value++ }
  return { destinations, countryCodes, status, retryDestinationLookup }
}
