import type { ApiRequestFunction } from '~/composables/useApiRequest'
import { unwrapApiEnvelope, type ApiEnvelope } from '~/utils/apiEnvelope'

interface StripePublishableKeyResponse {
  publishableKey?: string
  publishable_key?: string
}

interface StripePaymentIntentResponse extends StripePublishableKeyResponse {
  clientSecret?: string
  client_secret?: string
}

export async function fetchStripePublishableKey(request: ApiRequestFunction): Promise<string> {
  const response = await request<ApiEnvelope<StripePublishableKeyResponse>>(
    '/payment/stripe/express-checkout/config',
    { method: 'GET', headers: { Accept: 'application/json' } },
    'Stripe payment is not configured',
  )
  const config = unwrapApiEnvelope<StripePublishableKeyResponse>(response)
  const key = String(config?.publishableKey || config?.publishable_key || '').trim()
  if (!key) throw new Error('Stripe publishable key is missing')
  return key
}

export async function createStripePaymentIntentForOrder(request: ApiRequestFunction, orderNumber: string, idempotencyKey: string) {
  const response = await request<ApiEnvelope<StripePaymentIntentResponse>>('/payment/stripe/payment-intents', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', Accept: 'application/json', 'Idempotency-Key': idempotencyKey },
    body: JSON.stringify({ order_number: orderNumber }),
  }, 'Stripe payment intent creation failed')
  const payment = unwrapApiEnvelope<StripePaymentIntentResponse>(response)
  const clientSecret = String(payment?.clientSecret || payment?.client_secret || '').trim()
  if (!clientSecret) throw new Error('Stripe payment response is incomplete')
  return { clientSecret, publishableKey: String(payment?.publishableKey || payment?.publishable_key || '').trim() }
}
