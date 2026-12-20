import { computed, ref } from 'vue'
import { useLocalePath } from '#imports'
import { useAuth } from '~/composables/useAuth'
import type { StripePaymentSession } from '~/composables/useStripePayment'
import { createStripePaymentIntentForOrder } from '~/utils/stripeOrderPaymentApi'
import { STRIPE_RETURN_PATH, saveStripeReturnSession } from '~/utils/stripeReturn'
import { useAlipayPayment } from '~/composables/useAlipayPayment'
import { usePayPalPayment } from '~/composables/usePayPalPayment'
import { useWeChatPayment, type WeChatPaymentSession } from '~/composables/useWeChatPayment'

export function useCheckoutOrderPaymentProviderSession() {
  const auth = useAuth()
  const localePath = useLocalePath()
  const stripePaymentSession = ref<StripePaymentSession | null>(null)
  const { createPayPalOrder, redirectToPayPal } = usePayPalPayment()
  const { createAlipayOrder, redirectToAlipay } = useAlipayPayment()
  const { createWeChatOrder } = useWeChatPayment()

  const checkoutUrl = (path: string, orderNumber: string) => {
    if (!import.meta.client) return ''
    const target = new URL(localePath(path), window.location.origin)
    target.searchParams.set('order_number', orderNumber)
    return target.toString()
  }

  const stripeReturnUrl = computed(() => {
    const orderNumber = stripePaymentSession.value?.orderNumber
    return orderNumber ? checkoutUrl(STRIPE_RETURN_PATH, orderNumber) : ''
  })

  const startProviderPayment = async (method: string, orderNumber: string, idempotencyKey: string) => {
    if (method === 'paypal') {
      const session = await createPayPalOrder({
        orderNumber,
        returnUrl: checkoutUrl('/checkout/paypal/return', orderNumber),
        cancelUrl: checkoutUrl('/checkout/paypal/cancel', orderNumber),
        idempotencyKey,
      })
      redirectToPayPal(session)
      return
    }

    if (method === 'alipay') {
      const session = await createAlipayOrder({
        orderNumber,
        returnUrl: checkoutUrl('/checkout/alipay/return', orderNumber),
        cancelUrl: '',
        idempotencyKey,
      })
      redirectToAlipay(session)
      return
    }

    if (method === 'wechat') {
      const session: WeChatPaymentSession = await createWeChatOrder({ orderNumber, idempotencyKey })
      if (import.meta.client) {
        window.sessionStorage.setItem(`checkout:wechat:${orderNumber}`, JSON.stringify(session))
        window.location.assign(checkoutUrl('/checkout/wechat/pay', orderNumber))
      }
      return
    }

    const { clientSecret, publishableKey } = await createStripePaymentIntentForOrder(auth.request, orderNumber, idempotencyKey)
    if (!publishableKey) throw new Error('Stripe payment response is incomplete')
    stripePaymentSession.value = { clientSecret, publishableKey, orderNumber }
    saveStripeReturnSession({
      orderNumber,
      clientSecret,
      publishableKey,
    })
  }

  return { startProviderPayment, stripePaymentSession, stripeReturnUrl }
}
