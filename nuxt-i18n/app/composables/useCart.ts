import { ref, computed, effectScope, watch, type EffectScope } from 'vue'
import { useCookie, useRuntimeConfig } from '#imports'
import type { CartItem } from '~~/types/cart'
import { useAuth } from '~/composables/useAuth'
import { useCartCalculation } from '~/composables/useCartCalculation'
import { useBehaviorEvents } from '~/composables/useBehaviorEvents'
import { useOverlayBackStack } from '~/composables/useOverlayBackStack'
import { useShippingQuote, type ShippingQuoteResult } from '~/composables/useShippingQuote'
import { useStorefrontContext } from '~/composables/useStorefrontContext'
import { formatMinorMoney } from '~/utils/money'
import { activateStorefrontClientOverlays } from '~/utils/clientOverlays'
import { isExpectedAnonymousApiMiss, logUnexpectedApiError } from '~/utils/storefrontApiFailures'
import {
  createStorefrontMediaContext,
  normalizeStorefrontMediaUrl,
} from '~/utils/storefrontMedia'
import {
  findPrimaryProductMediaItem,
  getProductLevelMediaItems,
  getVariantLevelMediaItems,
  getVisibleProductMediaItems,
} from '~/utils/productMediaScopesAndPrimaryImage'

const cartItems = ref<CartItem[]>([])
const isCartOpen = ref(false)
const isCheckoutOpen = ref(false)
const cartVariant = ref<'default' | 'checkout-bottom' | 'lever-bottom' | 'chat-bottom'>('default')
const preferredCheckoutPaymentMethod = ref('')
const hasLoadedCartSummary = ref(false)
const isLoadingCartSummary = ref(false)
const isLoadingCartForInteraction = ref(false)
const isLoadingCart = computed(() => isLoadingCartSummary.value || isLoadingCartForInteraction.value)
const cartShippingQuote = ref<ShippingQuoteResult | null>(null)
const isRefreshingCartShippingQuote = ref(false)
const pendingCartWrites = ref(0)
let cartShippingQuoteRevision = 0
let cartShippingQuoteRefreshTimer: ReturnType<typeof setTimeout> | null = null
let cartShippingQuoteExpiryTimer: ReturnType<typeof setTimeout> | null = null
let pendingCartShippingQuoteRefresh: (() => Promise<ShippingQuoteResult | null>) | null = null
let cartLifecycleWatchScope: EffectScope | null = null

const invalidateCartShippingQuote = () => {
  cartShippingQuoteRevision += 1
  cartShippingQuote.value = null
  isRefreshingCartShippingQuote.value = false
}

let eventListenersAdded = false
let hasRequestedCartSummary = false

const cartItemKey = (variantId: number) => variantId

const normalizeCurrencyCode = (value: unknown) => {
  const code = String(value || '').trim().toUpperCase()
  return /^[A-Z]{3}$/.test(code) ? code : ''
}

const normalizeCheckoutPaymentMethod = (value?: string | null) => {
  const method = String(value || '').trim().toLowerCase()
  if (['stripe', 'credit_card', 'credit-card'].includes(method)) return 'card'
  if (['card', 'paypal', 'alipay', 'wechat'].includes(method)) return method
  return ''
}

const extractCartSummaryItems = (payload: unknown): unknown[] => {
  let current = payload
  for (let depth = 0; depth < 3; depth += 1) {
    if (!current || typeof current !== 'object' || Array.isArray(current)) return []
    const record = current as Record<string, unknown>
    if (Array.isArray(record.items)) return record.items
    current = record.data
  }
  return []
}

const resolveProductThumbnail = (
  product: any,
  mediaContext: ReturnType<typeof createStorefrontMediaContext>,
  variantId?: number | string | null,
): string => {
  const media = Array.isArray(product?.media) ? product.media : []
  const imageMedia = getVisibleProductMediaItems(media).filter(mediaItem => mediaItem.media_type === 'image')
  const selectedVariantImages = getVariantLevelMediaItems(imageMedia, Number(variantId || 0))
  const productImages = getProductLevelMediaItems(imageMedia)
  const selectedVariantImage = findPrimaryProductMediaItem(selectedVariantImages)
  const primaryImage = selectedVariantImages.length
    ? selectedVariantImage
    : findPrimaryProductMediaItem(productImages)
  const imageVariants: Record<string, any> = primaryImage?.image_variants && typeof primaryImage.image_variants === 'object'
    ? primaryImage.image_variants
    : {}

  return normalizeStorefrontMediaUrl(
    (selectedVariantImages.length ? '' : product?.thumbnail || product?.featured_image) ||
      imageVariants.thumbnail?.url ||
      primaryImage?.thumbnail_url ||
      imageVariants.card?.url ||
      primaryImage?.url,
    mediaContext,
  )
}

const normalizeBackendCartItem = (
  item: any,
  fallbackCurrency = 'USD',
  mediaContext: ReturnType<typeof createStorefrontMediaContext>,
): CartItem | null => {
  const productId = Number(item.product_id || 0)
  const variantId = Number(item.variant_id || 0)
  if (
    !Number.isSafeInteger(productId) || productId <= 0
    || !Number.isSafeInteger(variantId) || variantId <= 0
  ) return null
  const product = item.product || {}
  const variant = item.variant || {}
  const thumbnail = resolveProductThumbnail(product, mediaContext, variantId)
  const itemCurrency = normalizeCurrencyCode(item.currency || variant.currency || product.currency) || normalizeCurrencyCode(fallbackCurrency) || 'USD'
  const fulfillmentMode = product.fulfillment_mode === 'made_to_order' ? 'made_to_order' : 'stock'
  const baseTitle = product.name || 'Unknown Product'
  const variantTitle = String(variant.title || '').trim()
  const variantLabel = variantTitle && variantTitle.toLowerCase() !== 'default' ? variantTitle : ''
  const displayTitle = [baseTitle, variantLabel].filter(Boolean).join(' - ')

  return {
    id: cartItemKey(variantId),
    product_id: productId,
    variant_id: variantId,
    name: displayTitle,
    title: displayTitle,
    slug: product.slug || '',
    price_minor: Number(item.price_minor ?? item.price ?? 0),
    currency: itemCurrency,
    quantity: item.quantity,
    image: thumbnail,
    thumbnail,
    categories: product.categories || [],
    fulfillment_mode: fulfillmentMode,
  }
}

export const useCart = () => {
  const runtimeConfig = useRuntimeConfig()
  const mediaContext = createStorefrontMediaContext(runtimeConfig)
  const auth = useAuth()
  const calculation = useCartCalculation()
  const shippingQuoteApi = useShippingQuote()
  const { countryCode, baseCurrency, displayCurrency } = useStorefrontContext()
  const { track: trackBehaviorEvent } = useBehaviorEvents()
  const overlayBackStack = useOverlayBackStack()

  const loadCartFromBackend = async () => {
    hasRequestedCartSummary = true
    isLoadingCartSummary.value = true
    try {
      const summary = await auth.request<any>('/cart/summary')
      invalidateCartShippingQuote()
      cartItems.value = extractCartSummaryItems(summary)
        .map((item: any) => normalizeBackendCartItem(item, baseCurrency.value, mediaContext))
        .filter((item): item is CartItem => Boolean(item))
      hasLoadedCartSummary.value = true
    } catch (e) {
      if (isExpectedAnonymousApiMiss(e)) {
        invalidateCartShippingQuote()
        cartItems.value = []
        hasLoadedCartSummary.value = true
        return
      }
      logUnexpectedApiError('Failed to load cart from backend', e, isExpectedAnonymousApiMiss)
    } finally {
      isLoadingCartSummary.value = false
    }
  }

  const reloadCartFromBackend = async () => {
    await loadCartFromBackend()
  }

  const loadCartForInteraction = async () => {
    if (!import.meta.client || hasLoadedCartSummary.value || isLoadingCart.value) return
    isLoadingCartForInteraction.value = true
    try {
      if (!auth.initialized.value) await auth.ensureSession()
      const result = await syncGuestCart()
      if (result.success || !result.itemsCount) await loadCartFromBackend()
    } finally {
      isLoadingCartForInteraction.value = false
    }
  }

  const syncGuestCart = async (): Promise<{
    success: boolean
    error?: string
    itemsCount?: number
  }> => {
    if (!import.meta.client) {
      return { success: false, error: 'Not in client' }
    }

    try {
      const saved = localStorage.getItem('commerce_platform_cart')
      if (!saved) return { success: true, itemsCount: 0 }

      const storedItems = JSON.parse(saved)
      if (!Array.isArray(storedItems) || storedItems.length === 0) {
        localStorage.removeItem('commerce_platform_cart')
        return { success: true, itemsCount: 0 }
      }

      const payload = storedItems.flatMap((item: any) => {
        const productId = Number(item?.product_id || 0)
        const variantId = Number(item?.variant_id || 0)
        const quantity = Math.floor(Number(item?.quantity || 0))
        if (
          !Number.isSafeInteger(productId) || productId <= 0
          || !Number.isSafeInteger(variantId) || variantId <= 0
          || !Number.isSafeInteger(quantity) || quantity <= 0
        ) {
          return []
        }
        return [{ product_id: productId, variant_id: variantId, quantity }]
      })

      if (payload.length === 0) {
        localStorage.removeItem('commerce_platform_cart')
        return { success: true, itemsCount: 0 }
      }

      let lastError: unknown
      for (let attempt = 1; attempt <= 3; attempt++) {
        try {
          await auth.request('/cart/sync', {
            method: 'POST',
            body: JSON.stringify(payload),
          })

          localStorage.removeItem('commerce_platform_cart')

          return {
            success: true,
            itemsCount: payload.length,
          }
        } catch (e) {
          lastError = e
          console.warn(`[Cart] Sync attempt ${attempt}/3 failed:`, e)

          if (attempt < 3) {
            await new Promise(resolve => setTimeout(resolve, attempt * 1000))
          }
        }
      }

      console.error('[Cart] Failed to sync guest cart after 3 attempts:', lastError)

      return {
        success: false,
        error: lastError instanceof Error ? lastError.message : 'Sync failed',
        itemsCount: payload.length,
      }
    } catch (e) {
      console.error('[Cart] Failed to parse guest cart', e)

      return {
        success: false,
        error: 'Failed to parse cart data',
      }
    }
  }

  const syncAction = async (
    action: 'add' | 'update' | 'remove' | 'clear',
    productId?: number,
    quantity?: number,
    variantId?: number,
  ) => {
    pendingCartWrites.value++
    try {
      if (action === 'add') {
        await auth.request('/cart/add', {
          method: 'POST',
          body: JSON.stringify({ product_id: productId, variant_id: variantId, quantity }),
        })
      } else if (action === 'update') {
        await auth.request(`/cart/items/${productId}`, {
          method: 'PUT',
          body: JSON.stringify({ variant_id: variantId, quantity }),
        })
      } else if (action === 'remove') {
        const params = new URLSearchParams()
        if (variantId) params.set('variant_id', String(variantId))
        const suffix = params.size ? `?${params.toString()}` : ''
        await auth.request(`/cart/items/${productId}${suffix}`, { method: 'DELETE' })
      } else if (action === 'clear') {
        await auth.request('/cart/clear', { method: 'POST' })
      }
    } catch (e) {
      console.error('Cart sync failed', e)
      await loadCartFromBackend()
    } finally {
      pendingCartWrites.value--
    }
  }

  if (import.meta.client && !eventListenersAdded) {
    eventListenersAdded = true

    window.addEventListener('open-cart-drawer', () => {
      openCart()
    })
  }

  const cartCount = computed(() => cartItems.value.reduce((sum, item) => sum + item.quantity, 0))
  const subtotal = computed(() => calculation.calculateSubtotal(cartItems.value))
  const cartCurrency = computed(() => {
    const firstCurrency = cartItems.value.map(item => normalizeCurrencyCode(item.currency)).find(Boolean)
    return firstCurrency || baseCurrency.value || 'USD'
  })
  const couponOrderCurrency = computed(() => displayCurrency.value || cartCurrency.value)
  const cartCouponInputsLoading = computed(() => pendingCartWrites.value > 0 || isLoadingCart.value)
  const shipping = computed(() => Number(
    cartShippingQuote.value?.selected_plan?.shipping_fee_minor
      ?? cartShippingQuote.value?.shipping_fee_minor
      ?? 0,
  ))

  const refreshShippingQuote = async () => {
    const currentRevision = ++cartShippingQuoteRevision
    const marketCountry = String(countryCode.value || '').trim().toUpperCase()
    const destinationCountry = marketCountry
    if (!cartItems.value.length || !destinationCountry || destinationCountry === 'ZZ') {
      cartShippingQuote.value = null
      isRefreshingCartShippingQuote.value = false
      return null
    }

    isRefreshingCartShippingQuote.value = true
    const result = await shippingQuoteApi.quoteCartItems(
      cartItems.value,
      destinationCountry,
      cartCurrency.value,
      displayCurrency.value,
    )
    if (currentRevision !== cartShippingQuoteRevision) return null
    cartShippingQuote.value = result
    isRefreshingCartShippingQuote.value = false
    return result
  }

  const scheduleShippingQuoteRefresh = () => {
    if (!import.meta.client) return
    invalidateCartShippingQuote()
    pendingCartShippingQuoteRefresh = refreshShippingQuote
    if (cartShippingQuoteRefreshTimer) clearTimeout(cartShippingQuoteRefreshTimer)
    cartShippingQuoteRefreshTimer = setTimeout(() => {
      cartShippingQuoteRefreshTimer = null
      const refresh = pendingCartShippingQuoteRefresh
      pendingCartShippingQuoteRefresh = null
      if (refresh) void refresh()
    }, 300)
  }

  if (import.meta.client && !cartLifecycleWatchScope) {
    cartLifecycleWatchScope = effectScope(true)
    cartLifecycleWatchScope.run(() => {
      watch(auth.isAuthenticated, async (isAuthenticated) => {
        if (!isAuthenticated) {
          invalidateCartShippingQuote()
          cartItems.value = []
          hasLoadedCartSummary.value = false
          return
        }

        // Restoring a session on page load should leave the cart idle.
        if (!hasRequestedCartSummary || isLoadingCartForInteraction.value) return
        hasLoadedCartSummary.value = false
        const result = await syncGuestCart()
        if (!result.success && result.itemsCount) {
          console.error('[Cart] Failed to sync cart:', result.error)
          const retry = window.confirm(
            `Cart sync failed for ${result.itemsCount} item(s). Local data is kept.\n\nRefresh and retry?`,
          )
          if (retry) window.location.reload()
          return
        }
        await loadCartFromBackend()
      })
      watch(() => auth.user.value?.id, calculation.removeCoupon)
      watch([
        () => JSON.stringify(cartItems.value.map(item => [item.variant_id, item.quantity, item.price_minor, item.currency])),
        couponOrderCurrency, cartCouponInputsLoading,
      ], () => {
        if (!cartItems.value.length) return calculation.removeCoupon()
        calculation.invalidateCouponPreview()
        if (!cartCouponInputsLoading.value && calculation.selectedCouponCode.value) {
          void calculation.applyCoupon(calculation.selectedCouponCode.value, couponOrderCurrency.value)
        }
      })
      watch(
        [cartItems, countryCode, displayCurrency, cartCurrency],
        scheduleShippingQuoteRefresh,
        { deep: true, immediate: true },
      )
      watch(cartShippingQuote, (quote) => {
        if (cartShippingQuoteExpiryTimer) clearTimeout(cartShippingQuoteExpiryTimer)
        if (!quote) return

        const expiresAt = Date.parse(quote.expires_at)
        if (!Number.isFinite(expiresAt)) return
        cartShippingQuoteExpiryTimer = setTimeout(
          scheduleShippingQuoteRefresh,
          Math.max(0, Math.min(expiresAt - Date.now() + 1, 2_147_483_647)),
        )
      })
      watch(isCartOpen, (open) => {
        if (open) scheduleShippingQuoteRefresh()
      })
    })
  }

  const addToCart = (product: Omit<CartItem, 'quantity'>, quantity = 1) => {
    const productId = Number(product.product_id)
    const variantId = Number(product.variant_id || 0)
    if (!productId || !Number.isInteger(variantId) || variantId <= 0) {
      return { success: false, message: 'A SKU is required before adding this product to the cart.' }
    }
    const itemId = cartItemKey(variantId)
    const existingItem = cartItems.value.find(item => item.id === itemId)
    const quantityToAdd = Math.max(1, Math.floor(Number(quantity) || 1))
    const itemCurrency = normalizeCurrencyCode(product.currency) || normalizeCurrencyCode(baseCurrency.value) || 'USD'
    const cartCurrencies = new Set(
      cartItems.value
        .map(item => normalizeCurrencyCode(item.currency))
        .filter(Boolean),
    )
    if (cartCurrencies.size > 0 && [...cartCurrencies].some(currency => currency !== itemCurrency)) {
      return {
        success: false,
        message: `购物车已有 ${[...cartCurrencies].join(', ')} 商品，不能加入 ${itemCurrency} 商品。请先清空购物车或分开结算。`,
      }
    }
    const normalizedProduct = {
      ...product,
      currency: itemCurrency,
      weight: product.weight ?? (product.weight_grams ? product.weight_grams / 1000 : undefined),
    }
    let syncPromise: Promise<void>
    invalidateCartShippingQuote()

    if (existingItem) {
      existingItem.quantity += quantityToAdd
      syncPromise = syncAction('update', productId, existingItem.quantity, variantId)
    } else {
      cartItems.value.push({ ...normalizedProduct, id: itemId, product_id: productId, variant_id: variantId, quantity: quantityToAdd })
      syncPromise = syncAction('add', productId, quantityToAdd, variantId)
    }

    trackBehaviorEvent({
      eventType: 'add_to_cart',
      productId,
      metadata: {
        source: 'cart_action',
        variant_id: variantId,
        quantity: quantityToAdd,
        cart_action: existingItem ? 'increment' : 'add',
      },
    })

    return { success: true, message: 'Added to cart', syncPromise }
  }

  const updateQuantity = (id: number | string, quantity: number) => {
    const item = cartItems.value.find(item => item.id === id)
    if (!item) return
    if (quantity <= 0) {
      removeFromCart(id)
      return
    }
    invalidateCartShippingQuote()
    item.quantity = quantity
    syncAction('update', item.product_id, quantity, item.variant_id)
  }

  const incrementQuantity = (id: number | string) => {
    const item = cartItems.value.find(item => item.id === id)
    if (!item) return
    invalidateCartShippingQuote()
    item.quantity++
    syncAction('update', item.product_id, item.quantity, item.variant_id)
    return { success: true }
  }

  const decrementQuantity = (id: number | string) => {
    const item = cartItems.value.find(item => item.id === id)
    if (!item) return
    if (item.quantity <= 1) {
      removeFromCart(id)
      return
    }
    invalidateCartShippingQuote()
    item.quantity--
    syncAction('update', item.product_id, item.quantity, item.variant_id)
  }

  const removeFromCart = (id: number | string) => {
    const index = cartItems.value.findIndex(item => item.id === id)
    if (index > -1) {
      const item = cartItems.value[index]
      if (!item) return
      invalidateCartShippingQuote()
      cartItems.value.splice(index, 1)
      syncAction('remove', item.product_id, undefined, item.variant_id)
    }
  }

  const clearCart = async () => {
    invalidateCartShippingQuote()
    cartItems.value = []
    if (import.meta.client) {
      localStorage.removeItem('commerce_platform_cart')
    }
    await syncAction('clear')
  }

  const closeCartState = () => {
    isCartOpen.value = false
  }

  const closeCheckoutState = () => {
    isCheckoutOpen.value = false
  }

  const openCart = () => {
    activateStorefrontClientOverlays()
    cartVariant.value = 'default'
    isCartOpen.value = true
    void loadCartForInteraction()
    overlayBackStack.open('cart-drawer', closeCartState)
  }

  const closeCart = () => {
    void overlayBackStack.close('cart-drawer')
    closeCartState()
  }

  const toggleCart = () => {
    if (isCartOpen.value) {
      closeCart()
    } else {
      openCart()
    }
  }
  const openCheckout = (paymentMethod?: string) => {
    activateStorefrontClientOverlays()
    preferredCheckoutPaymentMethod.value = normalizeCheckoutPaymentMethod(paymentMethod)
    void loadCartForInteraction()

    const restoreCartOnClose = isCartOpen.value
    if (restoreCartOnClose) {
      overlayBackStack.setResume('cart-drawer', () => {
        isCartOpen.value = true
      })
      overlayBackStack.open('checkout-modal', closeCheckoutState, {
        mode: 'push',
      })
    } else {
      overlayBackStack.open('checkout-modal', closeCheckoutState)
    }

    isCartOpen.value = false
    isCheckoutOpen.value = true
  }

  const closeCheckout = async () => {
    const closePromise = overlayBackStack.close('checkout-modal')
    closeCheckoutState()
    await closePromise
  }

  const backToCart = async () => {
    await closeCheckout()
    openCartFromCheckout()
  }
  const openCartFromCheckout = () => {
    activateStorefrontClientOverlays()
    cartVariant.value = 'checkout-bottom'
    isCartOpen.value = true
    void loadCartForInteraction()
    overlayBackStack.open('cart-drawer', closeCartState)
  }
  const openCartFromLever = () => {
    activateStorefrontClientOverlays()
    cartVariant.value = 'lever-bottom'
    isCartOpen.value = true
    void loadCartForInteraction()
    overlayBackStack.open('cart-drawer', closeCartState, { mode: 'push' })
  }
  const openCartFromChat = () => {
    activateStorefrontClientOverlays()
    cartVariant.value = 'chat-bottom'
    isCartOpen.value = true
    void loadCartForInteraction()
    overlayBackStack.open('cart-drawer', closeCartState, { mode: 'push' })
  }

  const formatPrice = (price: number, currency = cartCurrency.value || baseCurrency.value || 'USD') => {
    try {
      if (!currency) return new Intl.NumberFormat('en-US', { minimumFractionDigits: 2, maximumFractionDigits: 2 }).format(price)
      return new Intl.NumberFormat('en-US', { style: 'currency', currency }).format(price)
    } catch {
      return `${currency || ''} ${Number(price || 0).toFixed(2)}`.trim()
    }
  }

  const formatMinorPrice = (priceMinor: number | string | null | undefined, currency = cartCurrency.value || baseCurrency.value || 'USD') => {
    return formatMinorMoney(priceMinor, currency)
  }

  return {
    cartItems,
    isCartOpen,
    isCheckoutOpen,
    cartVariant,
    preferredCheckoutPaymentMethod,
    hasLoadedCartSummary,
    isLoadingCart,

    cartCount,
    subtotal,
    shipping,
    cartCurrency,
    couponOrderCurrency,
    cartCouponInputsLoading,
    cartShippingQuote,
    isRefreshingCartShippingQuote,
    refreshShippingQuote,
    calculation,
    loadCartForInteraction,
    reloadCartFromBackend,

    addToCart,
    updateQuantity,
    incrementQuantity,
    decrementQuantity,
    removeFromCart,
    clearCart,

    openCart,
    closeCart,
    toggleCart,
    openCheckout,
    closeCheckout,
    backToCart,
    openCartFromCheckout,
    openCartFromLever,
    openCartFromChat,

    formatPrice,
    formatMinorPrice,
  }
}
