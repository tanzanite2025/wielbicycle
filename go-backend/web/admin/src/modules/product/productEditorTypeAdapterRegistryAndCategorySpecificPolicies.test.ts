import { describe, expect, it } from 'vitest'
import { getProductEditorTypeAdapter } from './productEditorTypeAdapterRegistry'
import { createEmptySpokeNippleProductSpecificationForm } from './spokeNippleDedicatedProductSpecificationFormValuesAndValidation'
import type { ProductFormRecord } from './productEditorTypes'

describe('product editor type adapter registry', () => {
  it('routes each supported product type to its category adapter', () => {
    const supportedProductTypes = [
      '',
      'carbon_rim',
      'carbon_spoke',
      'bicycle_tire',
      'wheelset',
      'hub',
      'spoke',
      'spoke_nipple',
    ]

    for (const productType of supportedProductTypes) {
      expect(getProductEditorTypeAdapter(productType).productType).toBe(productType)
    }
  })

  it('gives each product type its own form, payload, validation, and save functions', () => {
    const supportedProductTypes = [
      '',
      'carbon_rim',
      'carbon_spoke',
      'bicycle_tire',
      'wheelset',
      'hub',
      'spoke',
      'spoke_nipple',
    ]
    const adapters = supportedProductTypes.map(productType => getProductEditorTypeAdapter(productType))
    const payloads = adapters.map((adapter) => {
      const form = adapter.createProductForm('USD', 'en')
      return adapter.buildProductSubmission(form, () => [])
    })

    expect(new Set(adapters.map(adapter => adapter.createProductForm)).size).toBe(adapters.length)
    expect(new Set(adapters.map(adapter => adapter.buildProductSubmission)).size).toBe(adapters.length)
    expect(new Set(adapters.map(adapter => adapter.validateProductSubmission)).size).toBe(adapters.length)
    expect(new Set(adapters.map(adapter => adapter.saveProductSubmission)).size).toBe(adapters.length)
    for (const payload of payloads) {
      expect(payload).toHaveProperty('name')
      expect(payload).toHaveProperty('brand_id')
      expect(payload).toHaveProperty('customs_classification_profile_id')
      expect(payload).toHaveProperty('variants')
      expect(payload).toHaveProperty('media')
      expect(payload).toHaveProperty('after_sales_template_id')
      expect(payload).toHaveProperty('packaging_template_id')
    }
  })

  it('keeps category defaults for inactive drafts and products that begin without SKUs', () => {
    expect(getProductEditorTypeAdapter('carbon_rim')).toMatchObject({
      initialStatus: 'inactive',
      initialVariantCount: 1,
      allowsEmptyVariantListWhenInactive: true,
      allowsIncompleteVariantPriceWhenInactive: true,
    })
    expect(getProductEditorTypeAdapter('spoke')).toMatchObject({
      initialStatus: 'inactive',
      initialVariantCount: 0,
      allowsEmptyVariantListWhenInactive: true,
    })
    expect(getProductEditorTypeAdapter('spoke_nipple')).toMatchObject({
      initialStatus: 'inactive',
      initialVariantCount: 0,
      allowsEmptyVariantListWhenInactive: true,
    })
  })

  it('retains the carbon rim draft behavior of omitting blank SKU rows from submission', () => {
    const adapter = getProductEditorTypeAdapter('carbon_rim')
    const productForm = adapter.createProductForm('USD', 'en')
    productForm.status = 'inactive'
    const blankVariant = adapter.createProductVariant(productForm, 'USD', false, 0)
    blankVariant.title = 'Blank row'
    const filledVariant = adapter.createProductVariant(productForm, 'USD', true, 10)
    filledVariant.sku = 'RIM-MATTE'
    filledVariant.title = 'Matte'
    productForm.variants = [blankVariant, filledVariant]

    expect(adapter.buildProductSubmission(productForm, () => []).variants).toEqual([
      expect.objectContaining({ sku: 'RIM-MATTE', title: 'Matte' }),
    ])
  })

  it('keeps carbon spoke specification validation disabled for translation copies', () => {
    const adapter = getProductEditorTypeAdapter('carbon_spoke')
    const productForm = adapter.createProductForm('USD', 'en')
    productForm.parent_id = 42
    const payload = {
      product_type: 'carbon_spoke',
      name: 'Carbon spoke',
      slug: 'carbon-spoke',
      locale: 'en',
      currency: 'USD',
      hs_code: '',
      cn_code: '',
      country_of_origin: '',
      customs_description: '',
      merchant_product_identifier: 'MERCHANT-1',
      manufacturer_product_identifier: 'MANUFACTURER-1',
      standard_product_identifier: '',
      variants: [{ sku: 'CARBON-SPOKE-1', price: '10', stock: 1, is_active: true }],
      media: [],
    }

    expect(adapter.validateProductSubmission(payload, productForm)).not.toHaveProperty('carbon_spoke_specification')
    productForm.parent_id = null
    expect(adapter.validateProductSubmission(payload, productForm)).toHaveProperty('carbon_spoke_specification')
  })

  it('restores the spoke nipple specification into its own form field', () => {
    const adapter = getProductEditorTypeAdapter('spoke_nipple')
    const specification = createEmptySpokeNippleProductSpecificationForm()
    const form = adapter.restoreProductFormFromRecord({
      id: 12,
      product_type: 'spoke_nipple',
      currency: 'USD',
      status: 'inactive',
      spoke_nipple_specification: specification,
      variants: [],
    }, 'USD', 'en', () => [])

    expect(form.spoke_nipple_specification).toBeTruthy()
    expect(form.spoke_nipple_specification).toMatchObject(specification)
  })
})
