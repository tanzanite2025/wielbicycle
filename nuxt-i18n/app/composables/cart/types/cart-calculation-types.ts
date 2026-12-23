import type {
  CartItem as StorefrontCartItem,
} from '~~/types/cart'

export type CartItem = Pick<
  StorefrontCartItem,
  'product_id' | 'variant_id' | 'price_minor' | 'currency' | 'quantity' | 'weight' | 'weight_grams'
>

export interface Coupon {
  id?: number
  code: string
  type: 'percentage' | 'fixed'
  value_minor?: number
  value_rate_decimal?: string
  currency?: string
  min_amount_minor?: number
  max_discount_minor?: number
}

export interface CouponValidationResponse {
  currency: string
  valid: boolean
  coupon: Coupon
  discount_minor: number
}
