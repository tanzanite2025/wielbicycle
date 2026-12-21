import { useI18n, useState } from '#imports'
import { useAuth } from '~/composables/useAuth'
import type { CouponValidationResponse } from './types/cart-calculation-types'

export const useCartDiscount = () => {
  const { request } = useAuth()
  const { t } = useI18n()
  const selectedCouponCode = useState('cart-selected-coupon-code', () => '')
  const couponPreview = useState<CouponValidationResponse | null>('cart-coupon-preview', () => null)
  const couponError = useState('cart-coupon-error', () => '')
  const isApplyingCoupon = useState('cart-coupon-validating', () => false)
  const requestRevision = useState('cart-coupon-validation-revision', () => 0)

  const invalidateCouponPreview = () => {
    requestRevision.value++
    couponPreview.value = null
    couponError.value = ''
    isApplyingCoupon.value = false
  }

  const removeCoupon = () => {
    invalidateCouponPreview()
    selectedCouponCode.value = ''
  }

  const applyCoupon = async (input: string, orderCurrency: string) => {
    const code = input.trim()
    if (!code) return false
    const currency = orderCurrency.trim().toUpperCase()
    invalidateCouponPreview()
    const revision = requestRevision.value
    isApplyingCoupon.value = true
    const fallback = t('checkout.modal.messages.unableRefreshQuote', 'Unable to refresh checkout quote')
    try {
      const preview = await request<CouponValidationResponse>('/marketing/coupons/validate', {
        method: 'POST',
        body: JSON.stringify({ code, currency }),
        headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
      }, fallback)
      if (revision !== requestRevision.value) return false
      if (!preview.valid || preview.coupon?.code !== code || preview.currency !== currency ||
          !Number.isSafeInteger(preview.discount_minor) || preview.discount_minor < 0) throw new Error(fallback)
      selectedCouponCode.value = code
      couponPreview.value = preview
      return true
    } catch (error) {
      if (revision === requestRevision.value) couponError.value = error instanceof Error ? error.message : fallback
      return false
    } finally {
      if (revision === requestRevision.value) isApplyingCoupon.value = false
    }
  }

  return { selectedCouponCode, couponPreview, couponError, isApplyingCoupon, applyCoupon, removeCoupon, invalidateCouponPreview }
}
