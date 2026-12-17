import { bicycleTireProductEditorTypeAdapter } from './bicycleTireProductEditorTypeAdapter'
import { carbonRimProductEditorTypeAdapter } from './carbonRimProductEditorTypeAdapter'
import { carbonSpokeProductEditorTypeAdapter } from './carbonSpokeProductEditorTypeAdapter'
import { genericProductEditorTypeAdapter } from './genericProductEditorTypeAdapter'
import { hubProductEditorTypeAdapter } from './hubProductEditorTypeAdapter'
import { spokeNippleProductEditorTypeAdapter } from './spokeNippleProductEditorTypeAdapter'
import { spokesProductEditorTypeAdapter } from './spokesProductEditorTypeAdapter'
import type { ProductEditorTypeAdapter } from './productEditorTypeAdapter'
import { wheelsetProductEditorTypeAdapter } from './wheelsetProductEditorTypeAdapter'

const productEditorTypeAdapters: Record<string, ProductEditorTypeAdapter> = {
  '': genericProductEditorTypeAdapter,
  carbon_rim: carbonRimProductEditorTypeAdapter,
  carbon_spoke: carbonSpokeProductEditorTypeAdapter,
  bicycle_tire: bicycleTireProductEditorTypeAdapter,
  wheelset: wheelsetProductEditorTypeAdapter,
  hub: hubProductEditorTypeAdapter,
  spoke: spokesProductEditorTypeAdapter,
  spoke_nipple: spokeNippleProductEditorTypeAdapter,
}

export const getProductEditorTypeAdapter = (productType: string | null | undefined): ProductEditorTypeAdapter =>
  productEditorTypeAdapters[String(productType || '')] || genericProductEditorTypeAdapter
