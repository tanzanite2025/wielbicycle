import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import { fileURLToPath } from 'node:url'
import path from 'node:path'
import { compileScript, parse } from '@vue/compiler-sfc'
import { createServer } from 'vite'
import { createRenderer, h, nextTick, reactive, ref } from 'vue'
import type { CheckoutQuoteRequest } from '../app/composables/useShippingQuote'

const root = fileURLToPath(new URL('..', import.meta.url))
const modalPath = path.join(root, 'app/components/CheckoutModal.vue')
const { descriptor } = parse(await readFile(modalPath, 'utf8'), { filename: modalPath })
const modalScript = compileScript(descriptor, { id: 'checkout-modal' }).content
const requestFormPath = path.join(root, 'app/components/CheckoutShippingDestinationCoverageRequest.vue')
const requestFormDescriptor = parse(await readFile(requestFormPath, 'utf8'), { filename: requestFormPath }).descriptor
const requestFormScript = compileScript(requestFormDescriptor, { id: 'checkout-destination-request' }).content
const couponEntryPath = path.join(root, 'app/components/CartCouponCodeEntry.vue')
const couponEntryScript = compileScript(parse(await readFile(couponEntryPath, 'utf8'), { filename: couponEntryPath }).descriptor, { id: 'cart-coupon-entry' }).content
const sentDestinationRequests: Array<Record<string, string>> = []
let failDestinationRequest = false
const requests: CheckoutQuoteRequest[] = []
const orders: Record<string, unknown>[] = []
function checkoutQuoteResponse(id: string, shipping: number, tax = 0) {
  const plan = { id: id + '-plan', legs: [] }
  return {
    currency: 'USD', shipping_fee_minor: shipping, tax_minor: tax, total_minor: 1000 + shipping + tax,
    subtotal_minor: 1000, shipping_quote: { id, selected_plan: plan, plans: [plan], items: [{ product_id: 1, variant_id: 2, quantity: 1 }] },
  }
}
type Quote = ReturnType<typeof checkoutQuoteResponse>
let requestQuote: (request: CheckoutQuoteRequest) => Promise<Quote>
class ApiRequestError extends Error {
  constructor(readonly code: string) { super(code) }
}
const selectedCouponCode = ref('')
const nuxtState = new Map<string, ReturnType<typeof ref>>()
let previewResponse: (request: {code: string; currency: string}) => Promise<unknown>
const buyer = { id: 1, email: 'buyer@example.test' }
const cartItems = ref([{ product_id: 1, quantity: 1, price_minor: 1000, configuration_hash: 'original' }])
const paymentRequests: { url: string; idempotencyKey?: string }[] = []
let stripeIntentIncludesPublishableKey = true
let onOrderRequestReceived: (() => void) | undefined
const auth = {
  user: ref(buyer), isAuthenticated: ref(true), ensureSession: async () => buyer,
  request: async (url: string, options: { body: string; headers: Record<string, string> }) => {
    if (url === '/marketing/coupons/validate') return previewResponse(JSON.parse(options.body))
    paymentRequests.push({ url, idempotencyKey: options.headers['Idempotency-Key'] })
    if (url === '/payment/stripe/express-checkout/config') return { data: { publishable_key: 'fallback-key' } }
    if (url === '/payment/stripe/payment-intents') return { data: {
      client_secret: 'test-secret', ...(stripeIntentIncludesPublishableKey ? { publishable_key: 'test-key' } : {}),
    } }
    assert.equal(url, '/orders')
    orders.push(JSON.parse(options.body))
    onOrderRequestReceived?.()
    return { order_number: 'test-order' }
  },
}
const destinations = ref([{ country: 'US', all_subdivisions: true, subdivisions: [] as string[] }])
const dependencies = {
  useApiRequest: () => ({ request: async (url: string, options: { body: string }) => {
    assert.equal(url, '/checkout/shipping-destination-requests')
    sentDestinationRequests.push(JSON.parse(options.body))
    if (failDestinationRequest) throw new Error('Temporary failure')
  } }),
  useCartShippingDestinationsWithEnabledTaxRules: () => ({ destinations, status: ref('ready'), retryDestinationLookup: () => {} }),
  useAuth: () => auth,
  useState: (key: string, init: () => unknown) => {
    if (!nuxtState.has(key)) nuxtState.set(key, ref(init()))
    return nuxtState.get(key)
  },
  useI18n: () => ({ locale: ref('en'), t: (key: string, fallback: string) => fallback || key }),
  useLocalePath: () => (url: string) => url, navigateTo: () => {},
  useCart: () => ({
    cartItems, cartCurrency: ref('USD'), subtotal: ref(1000), isCheckoutOpen: ref(true),
    couponOrderCurrency: ref('USD'), cartCouponInputsLoading: ref(false),
    calculation: { selectedCouponCode, isApplyingCoupon: ref(false) }, preferredCheckoutPaymentMethod: ref('card'),
  }),
  useShippingQuote: () => ({ quoteCheckout: (request: CheckoutQuoteRequest) => {
    requests.push(request)
    return requestQuote(request)
  } }),
  usePaymentMethods: () => ({ paymentMethodOptions: ref([{ id: 'card', enabled: true, available: true }]), loadPaymentMethods: async () => {} }),
  useWeChatPayment: () => ({}), useAlipayPayment: () => ({}), usePayPalPayment: () => ({}),
  useStorefrontContext: () => ({ displayCurrency: ref('USD') }), ApiRequestError,
}
const mockedExports = Object.keys(dependencies)
const virtualDependencies = '/test-checkout-modal-dependencies.ts'
Object.assign(globalThis, { checkoutModalTestDependencies: dependencies })
const server = await createServer({
  root, configFile: false, define: { 'import.meta.dev': 'false' },
  resolve: { alias: [
    { find: '#imports', replacement: virtualDependencies },
    ...mockedExports.filter(name => name.startsWith('use')).map(name => ({
      find: '~/composables/' + name, replacement: virtualDependencies,
    })),
    ...['CartCouponCodeEntry', 'StripePaymentElement', 'CheckoutCityInputWithRegionalSuggestions', 'CheckoutShippingDestinationCoverageRequest'].map(name => ({
      find: '~/components/' + name + '.vue', replacement: '/test-payment-element.ts',
    })),
    { find: '~', replacement: path.join(root, 'app') },
  ] },
  optimizeDeps: { noDiscovery: true },
  server: { middlewareMode: true, hmr: false, ws: false, watch: null },
  plugins: [{
    name: 'checkout-modal-controlled-api', enforce: 'pre',
    resolveId(source) {
      if (['/test-checkout-modal.ts', '/test-destination-request.ts', '/test-coupon-entry.ts', virtualDependencies, '/test-payment-element.ts'].includes(source)) return source
    },
    load(id) {
      if (id === '/test-coupon-entry.ts') return couponEntryScript
      if (id === '/test-destination-request.ts') return requestFormScript
      if (id === '/test-checkout-modal.ts') return `import { useStorefrontContext } from '${virtualDependencies}';\n${modalScript}`
      if (id === virtualDependencies) return `export const { ${mockedExports.join(',')} } = globalThis.checkoutModalTestDependencies`
      if (id === '/test-payment-element.ts') return 'export default {}'
    },
  }],
})

// Mount the component's real setup and watchers. The network and payment provider stay local to the test.
const renderer = createRenderer<object, object>({
  createElement: () => ({}), createText: () => ({}), createComment: () => ({}),
  insert() {}, remove() {}, patchProp() {}, setText() {}, setElementText() {},
  parentNode: () => null, nextSibling: () => null,
})
try {
  const { default: couponEntry } = await server.ssrLoadModule('/test-coupon-entry.ts')
  const { useCartDiscount } = await server.ssrLoadModule('/app/composables/cart/useCartDiscount.ts')
  const drawerDiscount = useCartDiscount()
  const checkoutDiscount = useCartDiscount()
  const couponForm = renderer.createApp({ ...couponEntry, render: () => null }, {
    currency: 'EUR', discount: drawerDiscount, signedIn: true, disabled: false,
  })
  const couponEntryState = (couponForm.mount({}).$ as unknown as { setupState: Record<string, any> }).setupState
  try {
    couponEntryState.enteredCode = ' FIRST-ONLY '
    const preview = { valid: true, coupon: { code: 'FIRST-ONLY' }, currency: 'EUR', discount_minor: 863 }
    previewResponse = async body => { assert.deepEqual(body, { code: 'FIRST-ONLY', currency: 'EUR' }); return preview }
    await couponEntryState.applyEnteredCouponCode()
    assert.equal(checkoutDiscount.selectedCouponCode.value, 'FIRST-ONLY')
    assert.equal(checkoutDiscount.couponPreview.value.discount_minor, 863)
    let finishPreview!: (value: unknown) => void
    previewResponse = () => new Promise(resolve => { finishPreview = resolve })
    const pending = drawerDiscount.applyCoupon('FIRST-ONLY', 'EUR')
    checkoutDiscount.removeCoupon()
    finishPreview(preview)
    assert.equal(await pending, false)
    assert.equal(drawerDiscount.selectedCouponCode.value, '')
    assert.equal(drawerDiscount.couponPreview.value, null)
    previewResponse = async () => { throw new Error('Coupon does not apply to cart items') }
    couponEntryState.enteredCode = 'EXCLUDED'
    await couponEntryState.applyEnteredCouponCode()
    assert.match(drawerDiscount.couponError.value, /does not apply/)
    assert.equal(checkoutDiscount.selectedCouponCode.value, '')
  } finally { couponForm.unmount() }
  const { default: requestForm } = await server.ssrLoadModule('/test-destination-request.ts')
  const component = { ...requestForm, render: () => null }
  const shippingProps = reactive({ country: 'US', region: 'CA', city: 'Oakland', postalCode: '94601', email: buyer.email, cartKey: 'original' })
  const requestFormApp = renderer.createApp({ render: () => h(component, shippingProps) })
  const host = requestFormApp.mount({})
  try {
    const form = (host.$.subTree.component as unknown as { setupState: Record<string, any> }).setupState
    Object.assign(shippingProps, { country: 'CA', region: 'ON', city: 'Ottawa', postalCode: 'K1A0B1' })
    await nextTick()
    assert.equal(form.destination.country, 'CA')
    assert.equal(form.destination.postal_code, 'K1A0B1')
    form.destination.country = 'JP'
    form.clearRequestLocalityAfterCountryChange()
    shippingProps.city = 'Toronto'
    await nextTick()
    assert.equal(form.destination.country, 'JP')
    assert.equal(form.destination.city, '')
    failDestinationRequest = true
    await form.submitDestinationCoverageRequest()
    assert.equal(form.failed, true)
    failDestinationRequest = false
    await form.submitDestinationCoverageRequest()
    assert.equal(form.submitted, true)
    assert.equal(sentDestinationRequests.length, 2)
    assert.ok(sentDestinationRequests[0]?.request_id)
    assert.deepEqual(sentDestinationRequests[0], sentDestinationRequests[1])
    shippingProps.cartKey = 'changed'
    await nextTick()
    await form.submitDestinationCoverageRequest()
    assert.notEqual(sentDestinationRequests[2]?.request_id, sentDestinationRequests[1]?.request_id)
  } finally { requestFormApp.unmount() }
  const { default: modal } = await server.ssrLoadModule('/test-checkout-modal.ts')
  const app = renderer.createApp({ ...modal, render: () => null })
  const mounted = app.mount({}).$ as unknown as { setupState: Record<string, any> }
  const checkout = mounted.setupState
  try {
    Object.assign(checkout.form, { name: 'Test Buyer', phone: '5550100', country: 'US', city: 'Los Angeles', state: 'CA', address: '10 Main St', zip: '90001' })
    await nextTick()
    selectedCouponCode.value = 'FIRST-ONLY'
    await nextTick()
    requestQuote = async () => ({ ...checkoutQuoteResponse('with-coupon', 100), coupon_code: 'FIRST-ONLY' })
    await checkout.refreshCheckoutQuote()
    assert.equal(requests.at(-1)?.coupon_code, 'FIRST-ONLY')
    selectedCouponCode.value = ''
    await nextTick()
    assert.equal(checkout.checkoutQuote === null, true)
    requestQuote = async () => checkoutQuoteResponse('without-coupon', 100)
    await checkout.refreshCheckoutQuote()
    assert.equal(requests.at(-1)?.coupon_code, undefined)
    let finishPreviousAddress!: (quote: Quote) => void
    requestQuote = () => new Promise(resolve => { finishPreviousAddress = resolve })
    const previousAddress = checkout.refreshCheckoutQuote()
    checkout.form.zip = '94103'
    await nextTick()
    finishPreviousAddress(checkoutQuoteResponse('old-address', 100))
    await previousAddress
    assert.equal(checkout.checkoutQuote === null, true, 'the previous response is discarded even during the debounce')
    assert.equal(checkout.canSubmit, false)

    let rejectOlderRequest!: (error: Error) => void
    requestQuote = () => new Promise((_, reject) => { rejectOlderRequest = reject })
    const olderRequest = checkout.refreshCheckoutQuote()
    requestQuote = async () => checkoutQuoteResponse('current', 200)
    await checkout.refreshCheckoutQuote()
    rejectOlderRequest(new ApiRequestError('country_not_supported'))
    await olderRequest
    assert.equal(checkout.canSubmit, true, 'a backend plan enables checkout in production')
    assert.equal(checkout.checkoutError, '')

    requestQuote = async request => {
      if (request.shipping_quote_id) throw new ApiRequestError('shipping_quote_stale')
      return checkoutQuoteResponse('replacement', 300)
    }
    await checkout.submitOrder()
    assert.equal(orders.length, 0)
    assert.equal(requests.at(-2)?.shipping_quote_id, 'current')
    assert.equal(requests.at(-1)?.shipping_quote_id, undefined)
    assert.equal(checkout.checkoutQuote.total_minor, 1300)
    assert.match(checkout.checkoutError, /review/i)

    requestQuote = async () => checkoutQuoteResponse('replacement', 300, 75)
    await checkout.submitOrder()
    assert.equal(orders.length, 0, 'a tax change on the same freight quote needs review')
    assert.equal(checkout.checkoutQuote.total_minor, 1375)
    onOrderRequestReceived = () => { checkout.selectedMethod = 'paypal' }
    await checkout.submitOrder()
    onOrderRequestReceived = undefined
    assert.equal(orders.length, 1)
    assert.equal(orders[0]?.payment_method, 'card')
    assert.equal(orders[0]?.expected_total_minor, 1375)
    assert.equal(orders[0]?.shipping_quote_id, 'replacement')
    assert.equal(orders[0]?.selected_quote_plan_id, 'replacement-plan')

    assert.equal(checkout.stripePaymentSession.publishableKey, 'test-key')
    assert.equal(paymentRequests.at(-1)?.url, '/payment/stripe/payment-intents')
    assert.ok(paymentRequests.at(-1)?.idempotencyKey)
    assert.equal(paymentRequests.at(-1)?.idempotencyKey, paymentRequests.at(-2)?.idempotencyKey)
    checkout.selectedMethod = 'card'
    await nextTick()
    await checkout.refreshCheckoutQuote()
    checkout.form.state = 'NY'
    await nextTick()
    assert.equal(checkout.canSubmit, false)
    await checkout.refreshCheckoutQuote()
    assert.equal(requests.at(-1)?.shipping_quote_id, undefined)
    assert.equal(requests.at(-1)?.shipping_address.state, 'NY')
    cartItems.value[0]!.configuration_hash = 'changed'
    await nextTick()
    assert.equal(checkout.canSubmit, false)
    requestQuote = async () => { throw new ApiRequestError('shipping_quote_plan_unavailable') }
    await checkout.refreshCheckoutQuote()
    assert.equal(checkout.canSubmit, false)
    assert.match(checkout.checkoutError, /shipping unavailable/i)
    requestQuote = async () => { throw new ApiRequestError('exchange_rate_unavailable') }
    await checkout.refreshCheckoutQuote()
    assert.match(checkout.checkoutError, /refresh checkout quote/i)
    destinations.value = [{ country: 'US', all_subdivisions: false, subdivisions: ['CA'] }]
    await nextTick()
    const requestsBeforeUncoveredState = requests.length
    await checkout.refreshCheckoutQuote()
    assert.equal(requests.length, requestsBeforeUncoveredState)
    assert.equal(checkout.form.state, 'NY')
    destinations.value = []
    await nextTick()
    assert.equal(checkout.canSubmit, false)
    assert.equal(checkout.form.country, 'US', 'preserve the address for the coverage request')
    destinations.value = [{ country: 'US', all_subdivisions: false, subdivisions: ['NY'] }]
    checkout.form.city = 'Locally spelled village'
    requestQuote = async () => checkoutQuoteResponse('manually-entered-city', 300)
    await nextTick()
    await checkout.refreshCheckoutQuote()
    assert.equal(checkout.canSubmit, true)
    assert.equal(requests.at(-1)?.shipping_address.city, 'Locally spelled village')
  } finally { app.unmount() }
  const { useStripeExpressCheckoutOrder } = await server.ssrLoadModule('/app/composables/useStripeExpressCheckoutOrder.ts')
  selectedCouponCode.value = 'WALLET'
  const wallet = useStripeExpressCheckoutOrder(selectedCouponCode)
  const address = { line1: '10 Main St', city: 'Los Angeles', state: 'CA', country: 'US', postal_code: '90001' }
  const confirmation = { shippingAddress: { name: 'Test Buyer', address }, billingDetails: { email: buyer.email, phone: '5550100' } }
  const addition = { product_id: 1, variant_id: 2, quantity: 1 }
  const walletAmounts: number[] = []
  const walletControl = { updateExpressCheckoutPaymentAmount: async (minor: number) => { walletAmounts.push(minor) } }
  const walletEvent = {
    name: 'Test Buyer', address,
    resolve: ({ lineItems }: { lineItems: Array<{ name: string; amount: number }> }) => {
      assert.deepEqual(lineItems.map(item => item.amount), [1000, 300, 75])
    },
    reject: () => assert.fail('expected a wallet rate for the address'),
  }
  let cartWrites = 0
  const confirmAddition = async () => { cartWrites++ }
  orders.length = 0
  await assert.rejects(wallet.createStripeExpressCheckoutOrderAndPaymentSession(confirmation, confirmAddition, addition))
  requestQuote = async () => ({ ...checkoutQuoteResponse('wallet', 300, 75), coupon_code: 'WALLET' })
  await wallet.reviewWalletShippingAddress(walletEvent, walletControl, addition)
  assert.equal(requests.at(-1)?.coupon_code, 'WALLET')
  assert.deepEqual(requests.at(-1)?.preview_product_addition, addition)
  assert.deepEqual(walletAmounts, [1375])
  assert.equal(cartWrites, 0)
  requestQuote = async () => checkoutQuoteResponse('wallet', 300, 77)
  await assert.rejects(wallet.createStripeExpressCheckoutOrderAndPaymentSession(confirmation, confirmAddition, addition), /review/i)
  assert.equal(orders.length, 0)
  assert.equal(cartWrites, 0)
  requestQuote = async () => ({ ...checkoutQuoteResponse('wallet', 300, 75), coupon_code: 'WALLET' })
  stripeIntentIncludesPublishableKey = false
  const billingDetails = { ...confirmation.billingDetails, name: 'Invoice Recipient', address: {
    line1: '20 Invoice Road', city: 'Ottawa', state: 'CA-ON', country: 'CA', postal_code: 'K1A0B1',
  } }
  await assert.rejects(wallet.createStripeExpressCheckoutOrderAndPaymentSession({ ...confirmation, billingDetails: {
    ...billingDetails, address: { ...billingDetails.address, line1: '' },
  } }, confirmAddition, addition), /billing address/)
  assert.equal(orders.length, 0)
  const session = await wallet.createStripeExpressCheckoutOrderAndPaymentSession({ ...confirmation, billingDetails }, confirmAddition, addition)
  assert.equal((orders[0]?.billing_address as { state: string }).state, 'ON')
  assert.equal((orders[0]?.billing_address as { address1: string }).address1, '20 Invoice Road')
  assert.equal(cartWrites, 1)
  assert.equal(orders[0]?.expected_total_minor, 1375)
  assert.equal(orders[0]?.coupon_code, 'WALLET')
  assert.equal(orders[0]?.shipping_quote_id, 'wallet')
  assert.deepEqual(orders[0]?.items, [{ product_id: 1, variant_id: 2, quantity: 1 }])
  assert.equal(orders[0]?.preview_product_addition, undefined)
  assert.equal(session.amountMinor, 1375)
  assert.equal(session.publishableKey, 'fallback-key')
  assert.equal(paymentRequests.at(-2)?.url, '/payment/stripe/payment-intents')
  assert.ok(paymentRequests.at(-2)?.idempotencyKey)
  assert.equal(paymentRequests.at(-3)?.idempotencyKey, paymentRequests.at(-2)?.idempotencyKey)

  selectedCouponCode.value = ''
  assert.equal(wallet.reviewedWalletQuote.value, null)
  let finishOldWalletAddress!: (quote: Quote) => void
  let rejectedAddresses = 0
  requestQuote = () => new Promise(resolve => { finishOldWalletAddress = resolve })
  const outdated = wallet.reviewWalletShippingAddress({ ...walletEvent, reject: () => { rejectedAddresses++ } }, walletControl)
  await Promise.resolve()
  requestQuote = async () => checkoutQuoteResponse('updated-wallet-address', 300, 75)
  await wallet.reviewWalletShippingAddress(walletEvent, walletControl)
  finishOldWalletAddress(checkoutQuoteResponse('outdated-wallet-address', 100))
  await outdated
  assert.equal(rejectedAddresses, 1)
  assert.equal(wallet.reviewedWalletQuote.value.shipping_quote.id, 'updated-wallet-address')
  assert.deepEqual(walletAmounts, [1375, 1375])
  console.log('Checkout modal and wallet freight review, request ordering and submission passed.')
} finally {
  await server.close()
  Reflect.deleteProperty(globalThis, 'checkoutModalTestDependencies')
}
