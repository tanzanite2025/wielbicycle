export interface CartItem {
  id: number | string
  product_id: number
  variant_id: number
  title: string
  /** Authoritative unit price in the item's currency minor unit. */
  price_minor: number
  currency?: string
  quantity: number
  slug?: string
  name?: string
  sku?: string
  thumbnail?: string
  image?: string
  weight?: number
  weight_grams?: number
  category?: string
  categories?: unknown[]
  tags?: string[]
  fulfillment_mode?: 'stock' | 'made_to_order'
}
