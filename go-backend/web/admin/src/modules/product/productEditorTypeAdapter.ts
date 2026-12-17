import type { ProductFormRecord, ProductVariantForm } from './productEditorTypes'

export type ProductEditorMode = 'create' | 'edit'
export type ProductEditorMediaNormalizer = () => ProductFormRecord['media']
export type ProductEditorMediaRestorer = (product: Record<string, any>) => ProductFormRecord['media']

export type ProductEditorSystemCategoryKey = 'carbonSpoke' | 'carbonRim' | 'bicycleTire' | 'wheelset' | 'spokes' | 'spokeNipples' | 'hub'

export interface ProductEditorTypeAdapter {
  productType: string
  requiredSystemCategoryKey?: ProductEditorSystemCategoryKey
  systemCategoryLoadErrorMessage?: string
  systemCategoryEditMismatchMessage?: string
  systemCategorySubmitMismatchMessage?: (displayPath: string) => string
  loadsBicycleTireCatalog?: boolean
  initialStatus: 'active' | 'inactive'
  initialVariantCount: number
  allowsEmptyVariantListWhenInactive: boolean
  allowsIncompleteVariantPriceWhenInactive: boolean
  allowsProductCategoryChange: boolean
  createProductForm(currency: string, locale: string): ProductFormRecord
  createProductVariant(form: ProductFormRecord, currency: string, isDefault: boolean, sortOrder: number): ProductVariantForm
  restoreProductFormFromRecord(
    product: Record<string, any>,
    currency: string,
    locale: string,
    restoreMedia: ProductEditorMediaRestorer,
  ): ProductFormRecord
  buildProductSubmission(form: ProductFormRecord, normalizeMedia: ProductEditorMediaNormalizer): Record<string, any>
  validateProductSubmission(payload: Record<string, any>, form: ProductFormRecord): Record<string, string>
  saveProductSubmission(payload: Record<string, any>, mode: ProductEditorMode): Promise<Record<string, any>>
  getAddVariantBlockedMessage(parentID: ProductFormRecord['parent_id']): string
  getRemoveVariantBlockedMessage(variant: ProductVariantForm | undefined): string
}
