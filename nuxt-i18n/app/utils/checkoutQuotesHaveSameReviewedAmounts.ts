import type { CheckoutQuoteResult } from '../composables/useShippingQuote'

export function checkoutQuotesHaveSameReviewedAmounts(
  reviewed: CheckoutQuoteResult | null,
  confirmed: CheckoutQuoteResult,
): boolean {
  if (!reviewed?.shipping_quote?.id || !reviewed.shipping_quote.selected_plan?.id) return false
  return reviewed.shipping_quote.id === confirmed.shipping_quote?.id
    && reviewed.shipping_quote.selected_plan.id === confirmed.shipping_quote.selected_plan?.id
    && (reviewed.coupon_code || '') === (confirmed.coupon_code || '')
    && String(reviewed.coupon_discount_minor) === String(confirmed.coupon_discount_minor)
    && reviewed.currency === confirmed.currency
    && reviewed.payment_currency === confirmed.payment_currency
    && String(reviewed.subtotal_minor) === String(confirmed.subtotal_minor)
    && String(reviewed.shipping_fee_minor) === String(confirmed.shipping_fee_minor)
    && String(reviewed.tax_minor) === String(confirmed.tax_minor)
    && String(reviewed.discount_minor) === String(confirmed.discount_minor)
    && String(reviewed.total_minor) === String(confirmed.total_minor)
    && String(reviewed.payment_amount_minor) === String(confirmed.payment_amount_minor)
}
