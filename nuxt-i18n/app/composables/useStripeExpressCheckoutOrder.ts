import type { Ref } from 'vue'
import { useI18n } from '#imports'
import { checkoutQuotesHaveSameReviewedAmounts } from '~/utils/checkoutQuotesHaveSameReviewedAmounts'
import type { StripeExpressCheckoutElementConfirmEvent } from '@stripe/stripe-js'
import { useAuth } from '~/composables/useAuth'
import { createIdempotencyKey } from '~/utils/idempotency'
import { useStorefrontContext } from '~/composables/useStorefrontContext'
import { useShippingQuote, type CheckoutQuoteRequest } from '~/composables/useShippingQuote'
import { useStripeWalletShippingQuoteReview } from '~/composables/useStripeWalletShippingQuoteReview'
import { buildOrderAddressFromStripeExpressCheckoutDetails } from '~/utils/stripeExpressCheckoutShippingAndBillingAddresses'
import { createStripePaymentIntentForOrder, fetchStripePublishableKey } from '~/utils/stripeOrderPaymentApi'
import { unwrapApiEnvelope, type ApiEnvelope } from '~/utils/apiEnvelope'

export interface StripeExpressCheckoutOrderSession {
  orderNumber: string
  clientSecret: string
  publishableKey: string
  amountMinor: number
  currency: string
}

type PreviewProductAddition = CheckoutQuoteRequest['preview_product_addition']

export function useStripeExpressCheckoutOrder(couponCode?: Readonly<Ref<string>>) {
  const { t } = useI18n()
  const auth = useAuth()
  const { quoteCheckout } = useShippingQuote()
  const { displayCurrency } = useStorefrontContext()
  const walletReview = useStripeWalletShippingQuoteReview({ ensureSession: auth.ensureSession, quoteCheckout, displayCurrency, couponCode })

  const loadStripeExpressCheckoutPublishableKey = () => fetchStripePublishableKey(auth.request)

  const createLocalOrderFromStripeExpressCheckoutConfirmation = async (
    confirmationEvent: StripeExpressCheckoutElementConfirmEvent,
    idempotencyKey: string,
    ensureCartReady?: () => Promise<void>,
    previewProductAddition?: PreviewProductAddition,
  ) => {
    const reviewed = walletReview.reviewedWalletQuote.value
    if (!reviewed?.shipping_quote?.selected_plan?.id) throw new Error(t('checkout.modal.messages.unableRefreshQuote', 'Unable to refresh checkout quote'))
    const session = await auth.ensureSession()
    if (!session) {
      throw new Error('Please sign in before using Apple Pay or Google Pay')
    }

    const shippingAddress = buildOrderAddressFromStripeExpressCheckoutDetails(
      confirmationEvent.shippingAddress,
      confirmationEvent.billingDetails,
      String(session.email || ''),
    )
    const billingDetails = confirmationEvent.billingDetails
    const billingAddress = billingDetails?.address
      ? buildOrderAddressFromStripeExpressCheckoutDetails(
          { name: billingDetails.name, address: billingDetails.address },
          billingDetails,
          shippingAddress.email,
          'billing',
        )
      : shippingAddress

    const quote = await quoteCheckout({
      shipping_address: shippingAddress,
      display_currency: String(displayCurrency.value || '').trim().toUpperCase(),
      payment_method: 'card',
      ...(reviewed.coupon_code ? { coupon_code: reviewed.coupon_code } : {}),
      shipping_quote_id: reviewed.shipping_quote.id,
      selected_quote_plan_id: reviewed.shipping_quote.selected_plan.id,
      ...(previewProductAddition ? { preview_product_addition: previewProductAddition } : {}),
    })
    if (reviewed !== walletReview.reviewedWalletQuote.value || !checkoutQuotesHaveSameReviewedAmounts(reviewed, quote)) {
      throw new Error(t('checkout.modal.messages.priceUpdated', 'The price or configuration has changed. Please review the latest total.'))
    }
    const expectedTotalMinor = Number(quote?.total_minor)
    if (!Number.isSafeInteger(expectedTotalMinor) || expectedTotalMinor < 0) {
      throw new Error('Express Checkout quote did not include a valid total')
    }
    const shippingQuoteID = String(quote?.shipping_quote?.id || '').trim()
    const selectedQuotePlanID = String(quote?.shipping_quote?.selected_plan?.id || '').trim()
    if (!shippingQuoteID || !selectedQuotePlanID) {
      throw new Error('Express Checkout quote did not include a shipping plan')
    }
    const quoteCurrency = String(quote?.currency || '').trim().toUpperCase()
    if (!/^[A-Z]{3}$/.test(quoteCurrency)) {
      throw new Error('Express Checkout quote did not include a valid currency')
    }
    const paymentAmountMinor = Number(quote?.payment_amount_minor ?? expectedTotalMinor)
    const paymentCurrency = String(quote?.payment_currency || quoteCurrency).trim().toUpperCase()
    if (!Number.isSafeInteger(paymentAmountMinor) || paymentAmountMinor <= 0 || !/^[A-Z]{3}$/.test(paymentCurrency)) {
      throw new Error('Express Checkout quote did not include a valid payment amount')
    }

    const quotedItems = quote.shipping_quote?.items
    if (!quotedItems?.length) throw new Error('Express Checkout quote has no items')
    if (ensureCartReady) await ensureCartReady()
    if ((couponCode?.value || '') !== (quote.coupon_code || '')) {
      throw new Error(t('checkout.modal.messages.priceUpdated', 'The price or configuration has changed. Please review the latest total.'))
    }
    const response = await auth.request<ApiEnvelope<{ order_number?: string }>>('/orders', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        Accept: 'application/json',
        'Idempotency-Key': idempotencyKey,
      },
      body: JSON.stringify({
        items: quotedItems.map(item => ({
          product_id: item.product_id,
          variant_id: item.variant_id || null,
          quantity: item.quantity,
        })),
        shipping_address: shippingAddress,
        billing_address: billingAddress,
        payment_method: 'card',
        shipping_method: 'standard',
        shipping_quote_id: shippingQuoteID,
        selected_quote_plan_id: selectedQuotePlanID,
        expected_total_minor: expectedTotalMinor,
        display_currency: String(displayCurrency.value || '').trim().toUpperCase(),
        ...(String(quote?.coupon_code || '').trim()
          ? { coupon_code: String(quote?.coupon_code || '').trim() }
          : {}),
      }),
    }, 'Express Checkout order creation failed')
    const order = unwrapApiEnvelope<{ order_number?: string }>(response)
    if (!order?.order_number) {
      throw new Error('Express Checkout order creation failed')
    }
    return {
      orderNumber: order.order_number,
      amountMinor: paymentAmountMinor,
      currency: paymentCurrency,
    }
  }

  const createStripeExpressCheckoutOrderAndPaymentSession = async (
    confirmationEvent: StripeExpressCheckoutElementConfirmEvent,
    ensureCartReady?: () => Promise<void>,
    previewProductAddition?: PreviewProductAddition,
  ): Promise<StripeExpressCheckoutOrderSession> => {
    const idempotencyKey = createIdempotencyKey('stripe-express-checkout')
    const order = await createLocalOrderFromStripeExpressCheckoutConfirmation(
      confirmationEvent,
      idempotencyKey,
      ensureCartReady,
      previewProductAddition,
    )
    const payment = await createStripePaymentIntentForOrder(auth.request, order.orderNumber, idempotencyKey)
    const publishableKey = payment.publishableKey || await loadStripeExpressCheckoutPublishableKey()
    return {
      orderNumber: order.orderNumber,
      clientSecret: payment.clientSecret,
      publishableKey,
      amountMinor: order.amountMinor,
      currency: order.currency,
    }
  }

  return {
    loadStripeExpressCheckoutPublishableKey,
    createStripeExpressCheckoutOrderAndPaymentSession,
    ...walletReview,
  }
}
