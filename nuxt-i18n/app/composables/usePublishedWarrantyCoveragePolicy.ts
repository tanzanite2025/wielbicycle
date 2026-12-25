import { computed } from 'vue'
import { useAsyncData, useI18n } from '#imports'
import { useApiRequest } from '~/composables/useApiRequest'
import type { RefundCancellationPolicyResponse } from '~/types/refundCancellationPolicy'
import { normalizeStorefrontLocaleCode } from '~/utils/storefrontLocales'

export function usePublishedWarrantyCoveragePolicy() {
  const { locale } = useI18n()
  const { request } = useApiRequest()
  const storefrontLocale = computed(() => normalizeStorefrontLocaleCode(locale.value) || 'en')

  return useAsyncData(
    () => 'warranty-coverage-policy-' + storefrontLocale.value,
    () => request<RefundCancellationPolicyResponse>('/content/warranty-coverage-policy', {
      cache: 'no-store',
      query: { locale: storefrontLocale.value },
      headers: { accept: 'application/json' },
    }, 'Failed to load warranty coverage policy'),
  )
}
