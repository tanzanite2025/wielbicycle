import { computed } from 'vue'
import { useAsyncData, useI18n } from '#imports'
import { ApiRequestError, useApiRequest } from '~/composables/useApiRequest'
import type { ShippingSupportContent, ShippingSupportContentResponse } from '~/types/shippingSupportContent'

const emptyContent: ShippingSupportContent = { overview: '', delivery_issues: '', updated_at: '' }
const maximumShippingContentRequestAttempts = 3

const shouldRetryShippingContentRequest = (error: unknown): boolean => {
  if (error instanceof TypeError) return true
  if (error instanceof DOMException && error.name === 'TimeoutError') return true
  if (!(error instanceof ApiRequestError)) return false
  return error.status === 408 || error.status === 429 || error.status >= 500
}

const requestShippingSupportContent = async (
  request: ReturnType<typeof useApiRequest>['request'],
  locale: string,
): Promise<ShippingSupportContentResponse> => {
  const controller = new AbortController()
  const timeout = setTimeout(() => controller.abort(new DOMException('Shipping content request timed out', 'TimeoutError')), 10_000)
  try {
    return await request<ShippingSupportContentResponse>('/content/shipping-support-content', {
      cache: 'no-store',
      headers: { accept: 'application/json' },
      query: { locale },
      signal: controller.signal,
    }, 'Failed to load shipping support content')
  } finally {
    clearTimeout(timeout)
  }
}

const waitBeforeShippingContentRetry = (retryNumber: number): Promise<void> => new Promise((resolve) => {
  setTimeout(resolve, 250 * 2 ** (retryNumber - 1))
})

export function useShippingSupportContent() {
  const { request } = useApiRequest()
  const { locale } = useI18n()
  const { data, pending, error, refresh } = useAsyncData<ShippingSupportContentResponse | null>(
    () => `shipping-support-content-${locale.value}`,
    async () => {
      for (let attempt = 1; attempt <= maximumShippingContentRequestAttempts; attempt += 1) {
        try {
          return await requestShippingSupportContent(request, locale.value)
        } catch (requestError) {
          if (attempt === maximumShippingContentRequestAttempts || !shouldRetryShippingContentRequest(requestError)) {
            throw requestError
          }
          await waitBeforeShippingContentRetry(attempt)
        }
      }
      throw new Error('Shipping support content request attempts were exhausted')
    },
    { default: () => null },
  )
  const content = computed(() => data.value?.content || emptyContent)
  const tabStatuses = computed(() => data.value?.tabs)
  const retry = async (): Promise<void> => {
    await refresh()
  }
  return { content, tabStatuses, pending, error, retry }
}
