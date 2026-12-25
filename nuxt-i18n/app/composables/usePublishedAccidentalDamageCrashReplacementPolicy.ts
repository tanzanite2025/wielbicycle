import { computed } from 'vue'
import { useAsyncData, useI18n } from '#imports'
import { useApiRequest } from '~/composables/useApiRequest'
import type { RefundCancellationPolicyResponse } from '~/types/refundCancellationPolicy'
import { normalizeStorefrontLocaleCode } from '~/utils/storefrontLocales'

export function usePublishedAccidentalDamageCrashReplacementPolicy() {
  const { locale } = useI18n()
  const { request } = useApiRequest()
  const storefrontLocale = computed(() => normalizeStorefrontLocaleCode(locale.value) || 'en')

  return useAsyncData(
    () => 'accidental-damage-crash-replacement-policy-' + storefrontLocale.value,
    () => request<RefundCancellationPolicyResponse>('/content/accidental-damage-crash-replacement-policy', {
      cache: 'no-store',
      query: { locale: storefrontLocale.value },
      headers: { accept: 'application/json' },
    }, 'Failed to load accidental damage and crash replacement policy'),
  )
}
