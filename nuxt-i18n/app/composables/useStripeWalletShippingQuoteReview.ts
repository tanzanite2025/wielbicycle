import { ref, watch, type Ref } from 'vue'
import { useI18n } from '#imports'
import type { StripeExpressCheckoutElementShippingAddressChangeEvent } from '@stripe/stripe-js'
import type { useAuth } from '~/composables/useAuth'
import type { CheckoutQuoteRequest, CheckoutQuoteResult } from '~/composables/useShippingQuote'
import { buildExpressCheckoutShippingQuoteAddress } from '~/utils/stripeExpressCheckoutShippingAndBillingAddresses'

type PreviewProductAddition = CheckoutQuoteRequest['preview_product_addition']
type WalletAmountControl = { updateExpressCheckoutPaymentAmount: (minor: number, currency: string) => Promise<void> }

interface WalletShippingQuoteDependencies {
  ensureSession: ReturnType<typeof useAuth>['ensureSession']
  quoteCheckout: (request: CheckoutQuoteRequest) => Promise<CheckoutQuoteResult>
  couponCode?: Readonly<Ref<string>>
  displayCurrency: Readonly<Ref<string>>
}

export function useStripeWalletShippingQuoteReview({ ensureSession, quoteCheckout, displayCurrency, couponCode }: WalletShippingQuoteDependencies) {
  const { t } = useI18n()
  const reviewedWalletQuote = ref<CheckoutQuoteResult | null>(null)
  const reviewedWalletLineItems = ref<Array<{ name: string; amount: number }>>([])
  const stripeExpressCheckoutError = ref('')
  let addressRevision = 0
  let pendingWalletAmountUpdate = Promise.resolve()
  const clearReviewedWalletQuote = () => {
    addressRevision++
    reviewedWalletQuote.value = null
    reviewedWalletLineItems.value = []
  }

  if (couponCode) watch(couponCode, clearReviewedWalletQuote, { flush: 'sync' })

  const reviewWalletShippingAddress = async (
    shippingEvent: StripeExpressCheckoutElementShippingAddressChangeEvent,
    element: WalletAmountControl | null,
    previewProductAddition?: PreviewProductAddition,
  ) => {
    clearReviewedWalletQuote()
    const revision = addressRevision
    stripeExpressCheckoutError.value = ''
    try {
      const session = await ensureSession()
      if (!session || !element || revision !== addressRevision) return shippingEvent.reject()
      const quote = await quoteCheckout({
        shipping_address: buildExpressCheckoutShippingQuoteAddress(shippingEvent, String(session.email || ''), String(session.profile?.phone || '')),
        display_currency: String(displayCurrency.value || '').trim().toUpperCase(),
        payment_method: 'card',
        ...(couponCode?.value ? { coupon_code: couponCode.value } : {}),
        ...(previewProductAddition ? { preview_product_addition: previewProductAddition } : {}),
      })
      if (revision !== addressRevision) return shippingEvent.reject()
      if (!quote.shipping_quote?.id || !quote.shipping_quote.selected_plan?.id) throw new Error('Express Checkout quote did not include a shipping plan')
      const subtotalAmount = Number(quote?.subtotal_minor)
      const shippingAmount = Number(quote.shipping_fee_minor)
      const taxAmount = Number(quote.tax_minor)
      const memberDiscountAmount = Number(quote?.member_discount_minor || 0)
      const couponDiscountAmount = Number(quote?.coupon_discount_minor || 0)
      const discountAmount = Number(quote?.discount_minor || 0)
      const amountMinor = Number(quote?.payment_amount_minor ?? quote?.total_minor)
      const quoteCurrency = String(quote?.payment_currency || quote?.currency || '').trim().toUpperCase()
      const quoteAmounts = [
        subtotalAmount,
        shippingAmount,
        taxAmount,
        memberDiscountAmount,
        couponDiscountAmount,
        discountAmount,
        amountMinor,
      ]
      if (quoteAmounts.some(amount => !Number.isSafeInteger(amount) || amount < 0)) {
        throw new Error('Express Checkout quote contains an invalid amount')
      }
      if (amountMinor <= 0 || !/^[A-Z]{3}$/.test(quoteCurrency)) {
        throw new Error('Express Checkout quote did not include a payable total')
      }

      const otherDiscountAmount = Math.max(0, discountAmount - memberDiscountAmount - couponDiscountAmount)
      const sameCurrency = quoteCurrency === quote.currency.toUpperCase()
      const lineItems = sameCurrency ? [
        { name: t('checkout.stepper.summary.subtotal', 'Subtotal'), amount: subtotalAmount },
        ...(shippingAmount > 0 ? [{ name: t('checkout.stepper.summary.shipping', 'Shipping'), amount: shippingAmount }] : []),
        ...(taxAmount > 0 ? [{ name: t('checkout.stepper.summary.tax', 'Tax'), amount: taxAmount }] : []),
        ...(memberDiscountAmount > 0 ? [{ name: t('checkout.stepper.summary.memberDiscount', 'Member discount'), amount: -memberDiscountAmount }] : []),
        ...(couponDiscountAmount > 0 ? [{ name: t('checkout.stepper.summary.couponDiscount', 'Coupon discount'), amount: -couponDiscountAmount }] : []),
        ...(otherDiscountAmount > 0 ? [{ name: t('checkout.stepper.summary.discount', 'Discount'), amount: -otherDiscountAmount }] : []),
      ] : [{ name: t('checkout.stepper.summary.total', 'Total'), amount: amountMinor }]
      const representedTotal = lineItems.reduce((sum, item) => sum + item.amount, 0)
      if (representedTotal !== amountMinor) {
        lineItems.push({
          name: t('checkout.stepper.summary.adjustment', 'Order adjustment'),
          amount: amountMinor - representedTotal,
        })
      }

      // Stripe updates are asynchronous. Finish an older update before applying the latest address.
      const update = pendingWalletAmountUpdate.then(async () => {
        if (revision === addressRevision) await element.updateExpressCheckoutPaymentAmount(amountMinor, quoteCurrency)
      })
      pendingWalletAmountUpdate = update.catch(() => {})
      await update
      if (revision !== addressRevision) return shippingEvent.reject()
      reviewedWalletQuote.value = quote
      reviewedWalletLineItems.value = lineItems
      shippingEvent.resolve({ lineItems })
    } catch (error) {
      if (revision === addressRevision) stripeExpressCheckoutError.value = error instanceof Error ? error.message : 'Shipping could not be calculated'
      shippingEvent.reject()
    }
  }

  return {
    reviewWalletShippingAddress,
    clearReviewedWalletQuote,
    reviewedWalletQuote,
    reviewedWalletLineItems,
    stripeExpressCheckoutError,
  }
}
