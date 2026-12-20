import { onBeforeUnmount, ref, type Ref } from 'vue'
import { useI18n } from '#imports'
import { ApiRequestError } from '~/composables/useApiRequest'
import { useShippingQuote, type CheckoutQuoteRequest, type CheckoutQuoteResult } from '~/composables/useShippingQuote'

export function isCheckoutShippingUnavailableError(error: unknown): boolean {
  return error instanceof ApiRequestError && [
    'shipping_rate_unavailable', 'shipping_quote_plan_unavailable', 'country_not_supported',
  ].includes(error.code || '')
}

interface CheckoutQuoteRefreshOptions {
  buildRequest: () => CheckoutQuoteRequest | null
  checkoutError: Ref<string>
  reloadCartFromBackend: () => Promise<unknown>
  resetCheckoutSubmissionKey: () => void
}

export function useCheckoutShippingQuoteRefresh({
  buildRequest, checkoutError, reloadCartFromBackend, resetCheckoutSubmissionKey,
}: CheckoutQuoteRefreshOptions) {
  const { t } = useI18n()
  const shippingQuoteApi = useShippingQuote()
  const checkoutQuote = ref<CheckoutQuoteResult | null>(null)
  const selectedQuotePlanID = ref<string | null>(null)
  let checkoutQuoteRevision = 0
  let quoteTimer: ReturnType<typeof setTimeout> | null = null

  const shippingUnavailableMessage = () => t(
    'checkout.stepper.shipping.unavailableFallback',
    'Shipping unavailable for this country.',
  )

  const taxRateUnavailableMessage = () => t(
    'checkout.modal.messages.taxRateUnavailable',
    'Tax cannot be calculated for this address. Please choose a supported address or contact support.',
  )

  const checkoutPriceReviewMessage = () => t(
    'checkout.modal.messages.priceUpdated',
    'The price or configuration has changed. We loaded the latest total. Please review it and continue when ready.',
  )

  const resetPendingCheckoutQuoteRefresh = () => {
    checkoutQuoteRevision++
    if (quoteTimer) clearTimeout(quoteTimer)
    quoteTimer = null
  }

  const discardQuoteAndPlan = () => {
    checkoutQuote.value = null
    selectedQuotePlanID.value = null
  }

  const clearCheckoutQuoteSelection = () => {
    resetPendingCheckoutQuoteRefresh()
    discardQuoteAndPlan()
  }

  const refreshCheckoutQuote = async (): Promise<CheckoutQuoteResult | null> => {
    resetPendingCheckoutQuoteRefresh()
    const revision = checkoutQuoteRevision
    const request = buildRequest()
    if (!request) {
      discardQuoteAndPlan()
      return null
    }
    const quoteID = checkoutQuote.value?.shipping_quote?.id
    const planID = selectedQuotePlanID.value
    try {
      let nextQuote: CheckoutQuoteResult
      if (quoteID && planID) {
        try {
          nextQuote = await shippingQuoteApi.quoteCheckout({
            ...request, shipping_quote_id: quoteID, selected_quote_plan_id: planID,
          })
        } catch (error) {
          if (revision !== checkoutQuoteRevision) return null
          if (!(error instanceof ApiRequestError) || error.code !== 'shipping_quote_stale') throw error
          discardQuoteAndPlan()
          resetCheckoutSubmissionKey()
          nextQuote = await shippingQuoteApi.quoteCheckout(request)
        }
      } else {
        nextQuote = await shippingQuoteApi.quoteCheckout(request)
      }
      if (revision !== checkoutQuoteRevision) return null
      if (!nextQuote.shipping_quote?.id || !nextQuote.shipping_quote.selected_plan?.id) {
        throw new Error(shippingUnavailableMessage())
      }
      checkoutQuote.value = nextQuote
      selectedQuotePlanID.value = nextQuote.shipping_quote.selected_plan.id
      checkoutError.value = ''
      return checkoutQuote.value
    } catch (error) {
      if (revision !== checkoutQuoteRevision) return null
      discardQuoteAndPlan()
      if (error instanceof ApiRequestError && (
        error.code === 'order_total_changed'
        || error.code === 'product_configuration_price_changed'
      )) {
        resetCheckoutSubmissionKey()
        await reloadCartFromBackend()
        if (revision === checkoutQuoteRevision) checkoutError.value = checkoutPriceReviewMessage()
      } else if (isCheckoutShippingUnavailableError(error)) {
        checkoutError.value = shippingUnavailableMessage()
      } else if (error instanceof ApiRequestError && error.code === 'tax_rate_unavailable') {
        checkoutError.value = taxRateUnavailableMessage()
      } else {
        checkoutError.value = t('checkout.modal.messages.unableRefreshQuote', 'Unable to refresh checkout quote')
      }
      return null
    }
  }

  const scheduleQuoteRefresh = () => {
    resetPendingCheckoutQuoteRefresh()
    quoteTimer = setTimeout(() => { void refreshCheckoutQuote() }, 300)
  }

  onBeforeUnmount(resetPendingCheckoutQuoteRefresh)
  return {
    checkoutQuote, selectedQuotePlanID, refreshCheckoutQuote, scheduleQuoteRefresh, clearCheckoutQuoteSelection,
    shippingUnavailableMessage, taxRateUnavailableMessage, checkoutPriceReviewMessage,
  }
}
