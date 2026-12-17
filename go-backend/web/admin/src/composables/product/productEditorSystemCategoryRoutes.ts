import type { ProductEditorSystemCategoryKey } from '@/modules/product/productEditorTypeAdapter'

interface ProductEditorSystemCategoryRecord {
  id: number
}

interface ProductEditorSystemCategoryLoader {
  loadRequiredSystemCategory(): Promise<ProductEditorSystemCategoryRecord>
  getSystemCategoryDisplayPath(): string
}

export type ProductEditorSystemCategoryLoaders = Record<ProductEditorSystemCategoryKey, ProductEditorSystemCategoryLoader>

export const createProductEditorSystemCategoryRoutes = (
  loaders: ProductEditorSystemCategoryLoaders,
): Record<ProductEditorSystemCategoryKey, ProductEditorSystemCategoryLoader> => ({
  carbonSpoke: loaders.carbonSpoke,
  carbonRim: loaders.carbonRim,
  bicycleTire: loaders.bicycleTire,
  wheelset: loaders.wheelset,
  spokes: loaders.spokes,
  spokeNipples: loaders.spokeNipples,
  hub: loaders.hub,
})
