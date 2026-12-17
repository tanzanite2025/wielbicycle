import productApi from '@/api/products'
import { validateProductDeclarationIdentifiers } from './productRequiredMerchantManufacturerAndOptionalStandardIdentifierValidation'
import {
  createCarbonSpokeProductSpecificationForm,
  normalizeCarbonSpokeSpecificationForSubmission,
  validateCarbonSpokeSpecificationForSubmission,
} from './carbonSpokeDedicatedProductSpecificationFormValuesAndValidation'
import type { ProductEditorTypeAdapter } from './productEditorTypeAdapter'
import type { ProductFormRecord, ProductVariantForm } from './productEditorTypes'

const normalizeCarbonSpokeCurrency = (value: unknown): string => {
  const currency = String(value || '').trim().toUpperCase()
  return /^[A-Z]{3}$/.test(currency) ? currency : 'USD'
}

const carbonSpokeCurrencyDecimalPlaces = (currency: string): number => {
  if (['BHD', 'IQD', 'JOD', 'KWD', 'LYD', 'OMR', 'TND'].includes(currency)) return 3
  if (['BIF', 'CLP', 'DJF', 'GNF', 'JPY', 'KMF', 'KRW', 'MGA', 'PYG', 'RWF', 'UGX', 'VND', 'VUV', 'XAF', 'XOF', 'XPF'].includes(currency)) return 0
  return 2
}

const createCarbonSpokeProductVariantForm = (
  currency: string,
  isDefault: boolean,
  sortOrder: number,
): ProductVariantForm => ({
  id: null,
  manufacturer_product_identifier: '',
  standard_product_identifier: '',
  sku: '',
  title: '',
  currency,
  price: '0.00',
  stock: 0,
  weight_grams: 0,
  shipping_template_ids: [],
  is_default: isDefault,
  is_active: true,
  sort_order: sortOrder,
})

const restoreCarbonSpokeProductVariantForm = (
  variant: Record<string, any>,
  index: number,
  productCurrency: string,
): ProductVariantForm => {
  const currency = normalizeCarbonSpokeCurrency(variant.currency || productCurrency)
  const priceMinor = Number.isFinite(Number(variant.price_minor)) ? Number(variant.price_minor) : 0
  const decimalPlaces = carbonSpokeCurrencyDecimalPlaces(currency)
  return {
    ...createCarbonSpokeProductVariantForm(currency, false, index * 10),
    id: variant.id || null,
    manufacturer_product_identifier: String(variant.manufacturer_product_identifier || ''),
    standard_product_identifier: String(variant.standard_product_identifier || ''),
    sku: variant.sku || '',
    title: variant.title || '',
    price_minor: priceMinor,
    price: (priceMinor / (10 ** decimalPlaces)).toFixed(decimalPlaces),
    stock: Number(variant.stock || 0),
    weight_grams: variant.weight_grams ?? variant.weight ?? 0,
    shipping_template_ids: Array.isArray(variant.shipping_template_ids) ? [...variant.shipping_template_ids] : [],
    is_default: Boolean(variant.is_default),
    is_active: variant.is_active !== false,
    sort_order: variant.sort_order ?? index * 10,
  }
}

const normalizeCarbonSpokeProductVariant = (
  variant: ProductVariantForm,
  index: number,
  currency: string,
) => {
  const variantCurrency = normalizeCarbonSpokeCurrency(variant.currency || currency)
  const majorPrice = Number(variant.price)
  return {
    id: variant.id || undefined,
    manufacturer_product_identifier: String(variant.manufacturer_product_identifier || '').trim(),
    standard_product_identifier: String(variant.standard_product_identifier || '').trim(),
    shipping_template_ids: Array.from(new Set((Array.isArray(variant.shipping_template_ids)
      ? variant.shipping_template_ids
      : []).map(Number).filter(value => Number.isInteger(value) && value > 0))),
    sku: String(variant.sku || '').trim(),
    title: String(variant.title || '').trim(),
    currency: variantCurrency,
    price: String(variant.price ?? ''),
    price_minor: Number.isFinite(majorPrice)
      ? Math.round(majorPrice * (10 ** carbonSpokeCurrencyDecimalPlaces(variantCurrency)))
      : 0,
    stock: Number(variant.stock || 0),
    weight_grams: Number(variant.weight_grams || 0),
    is_default: Boolean(variant.is_default),
    is_active: variant.is_active !== false,
    sort_order: Number(variant.sort_order ?? index * 10),
  }
}

const validateCarbonSpokeProductSubmission = (
  payload: Record<string, any>,
  form: ProductFormRecord,
): Record<string, string> => {
  const errors = validateProductDeclarationIdentifiers(payload)
  if (!form.parent_id) {
    const specificationError = validateCarbonSpokeSpecificationForSubmission(payload.carbon_spoke_specification)
    if (specificationError) errors.carbon_spoke_specification = specificationError
  }
  if (!payload.name) errors.name = '请输入商品名称'
  if (!payload.slug) errors.slug = '请输入 URL slug'
  if (!payload.locale) errors.locale = '请选择语言'
  if (!/^[A-Z]{3}$/.test(payload.currency)) errors.currency = '请选择商品主基准币种'
  if (payload.hs_code && !/^\d{6}$/.test(payload.hs_code)) errors.hs_code = 'HS Code 必须是 6 位数字'
  if (payload.cn_code && !/^\d{8}$/.test(payload.cn_code)) errors.cn_code = 'CN Code 必须是 8 位数字'
  if (payload.country_of_origin && !/^[A-Z]{2}$/.test(payload.country_of_origin)) errors.country_of_origin = '请输入 2 位国家代码，例如 CN'
  if (payload.customs_description.length > 255) errors.customs_description = '英文报关品名不能超过 255 个字符'
  if (!payload.variants.length) errors.variants = '请至少添加一个 SKU 变体'
  else if (payload.variants.some((variant: Record<string, any>) => !variant.sku)) errors.variants = '每个变体都必须填写 SKU'
  else if (new Set(payload.variants.map((variant: Record<string, any>) => variant.sku.toLowerCase())).size !== payload.variants.length) errors.variants = '变体 SKU 不能重复'
  else if (payload.variants.some((variant: Record<string, any>) => Number(variant.price) <= 0)) errors.variants = '每个变体价格必须大于 0'
  else if (payload.variants.some((variant: Record<string, any>) => Number(variant.stock) < 0)) errors.variants = '变体库存不能为负数'
  else if (!payload.variants.some((variant: Record<string, any>) => variant.is_active !== false)) errors.variants = '请至少启用一个 SKU 变体'
  if (form.media.some(media => !String(media.url || '').trim())) errors.media = '媒体条目必须填写 URL，空条目请删除'
  else if (payload.media.filter((media: Record<string, any>) => media.media_type === 'image' && media.is_primary).length > 1) errors.media = '商品主图只能设置一张'
  return errors
}

const saveCarbonSpokeProductSubmission = async (
  payload: Record<string, any>,
  mode: 'create' | 'edit',
): Promise<Record<string, any>> => {
  if (mode === 'create') return productApi.create(payload)
  const { id, ...updatePayload } = payload
  return productApi.update(id, updatePayload)
}

const createCarbonSpokeProductForm = (currency: string, locale: string): ProductFormRecord => ({
  id: null,
  product_type: 'carbon_spoke',
  carbon_rim_specification: null,
  carbon_spoke_specification: createCarbonSpokeProductSpecificationForm(),
  bicycle_tire_specification: null,
  wheelset_specification: null,
  hub_specification: null,
  spoke_specification: null,
  spoke_nipple_specification: null,
  generic_product_schema: null,
  parent_id: null,
  product_category_id: null,
  brand_id: null,
  after_sales_template_id: null,
  packaging_template_id: null,
  customs_classification_profile_id: null,
  hs_code: '',
  cn_code: '',
  country_of_origin: '',
  customs_description: '',
  merchant_product_identifier: '',
  manufacturer_product_identifier: '',
  standard_product_identifier: '',
  name: '',
  slug: '',
  description: '',
  short_description: '',
  currency,
  status: 'active',
  locale,
  featured: false,
  variants: [],
  media: [],
})

export const carbonSpokeProductEditorTypeAdapter: ProductEditorTypeAdapter = {
  productType: 'carbon_spoke',
  requiredSystemCategoryKey: 'carbonSpoke',
  systemCategoryLoadErrorMessage: '读取碳纤维辐条系统分类失败，请重试',
  systemCategoryEditMismatchMessage: '碳纤维辐条商品分类不正确，请检查系统分类配置',
  systemCategorySubmitMismatchMessage: displayPath => `碳纤维辐条商品必须归入 ${displayPath}`,
  initialStatus: 'active',
  initialVariantCount: 1,
  allowsEmptyVariantListWhenInactive: false,
  allowsIncompleteVariantPriceWhenInactive: false,
  allowsProductCategoryChange: false,

  createProductForm: createCarbonSpokeProductForm,

  createProductVariant: (_form, currency, isDefault, sortOrder) =>
    createCarbonSpokeProductVariantForm(currency, isDefault, sortOrder),

  restoreProductFormFromRecord: (product, currency, locale, restoreMedia) => {
    const productCurrency = normalizeCarbonSpokeCurrency(product.currency || currency)
    const variants = Array.isArray(product.variants)
      ? product.variants.map((variant: Record<string, any>, index: number) => (
          restoreCarbonSpokeProductVariantForm(variant, index, productCurrency)
        ))
      : []
    if (!variants.length) variants.push(createCarbonSpokeProductVariantForm(productCurrency, true, 0))
    if (!variants.some(variant => variant.is_default)) variants[0].is_default = true
    return {
      ...createCarbonSpokeProductForm(productCurrency, locale),
      id: product.id,
      carbon_spoke_specification: createCarbonSpokeProductSpecificationForm(product.carbon_spoke_specification),
      parent_id: product.parent_id || null,
      product_category_id: product.product_category_id ?? product.product_category?.id ?? null,
      brand_id: product.brand_id ?? product.brand?.id ?? null,
      after_sales_template_id: product.after_sales_template_id ?? product.after_sales_template?.id ?? null,
      packaging_template_id: product.packaging_template_id ?? product.packaging_template?.id ?? null,
      customs_classification_profile_id: product.customs_classification_profile_id ?? product.customs_classification_profile?.id ?? null,
      hs_code: String(product.hs_code || ''),
      cn_code: String(product.cn_code || ''),
      country_of_origin: String(product.country_of_origin || ''),
      customs_description: String(product.customs_description || ''),
      merchant_product_identifier: String(product.merchant_product_identifier || ''),
      manufacturer_product_identifier: String(product.manufacturer_product_identifier || ''),
      standard_product_identifier: String(product.standard_product_identifier || ''),
      name: product.name || '',
      slug: product.slug || '',
      description: product.description || '',
      short_description: product.short_description || product.short_desc || '',
      currency: productCurrency,
      status: product.status || 'active',
      locale: product.locale || locale,
      featured: Boolean(product.featured),
      variants,
      media: restoreMedia(product),
    }
  },

  buildProductSubmission: (form, normalizeMedia) => ({
    product_type: 'carbon_spoke',
    carbon_spoke_specification: form.parent_id
      ? undefined
      : normalizeCarbonSpokeSpecificationForSubmission(form.carbon_spoke_specification),
    id: form.id,
    product_category_id: form.product_category_id,
    brand_id: form.brand_id,
    name: form.name.trim(),
    slug: form.slug.trim(),
    description: form.description,
    short_description: form.short_description,
    currency: normalizeCarbonSpokeCurrency(form.currency),
    locale: form.locale,
    customs_classification_profile_id: form.customs_classification_profile_id || null,
    hs_code: String(form.hs_code || '').trim(),
    cn_code: String(form.cn_code || '').trim(),
    country_of_origin: String(form.country_of_origin || '').trim().toUpperCase(),
    customs_description: String(form.customs_description || '').trim(),
    merchant_product_identifier: String(form.merchant_product_identifier || '').trim(),
    manufacturer_product_identifier: String(form.manufacturer_product_identifier || '').trim(),
    standard_product_identifier: String(form.standard_product_identifier || '').trim(),
    variants: form.variants.map((variant, index) => normalizeCarbonSpokeProductVariant(variant, index, form.currency)),
    media: normalizeMedia(),
    after_sales_template_id: form.after_sales_template_id,
    packaging_template_id: form.packaging_template_id,
    status: form.status,
    featured: form.featured,
  }),

  validateProductSubmission: validateCarbonSpokeProductSubmission,
  saveProductSubmission: saveCarbonSpokeProductSubmission,
  getAddVariantBlockedMessage: () => '',
  getRemoveVariantBlockedMessage: () => '',
}
