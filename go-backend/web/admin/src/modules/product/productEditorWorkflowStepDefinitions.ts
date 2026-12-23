export interface ProductEditorWorkflowStep {
  id: string
  label: string
  errorKeys?: readonly string[]
  matchesError?: (errors: Readonly<Record<string, string>>) => boolean
}

const productDetailsErrorKeys = [
  'name',
  'slug',
  'product_category_id',
  'locale',
  'currency',
  'description',
  'media',
] as const

const customsInformationErrorKeys = [
  'hs_code',
  'cn_code',
  'country_of_origin',
  'customs_description',
  'customs_classification_profile_id',
  'merchant_product_identifier',
  'manufacturer_product_identifier',
  'standard_product_identifier',
] as const

const publishingErrorKeys = [
  'status',
  'after_sales_template_id',
  'packaging_template_id',
  'featured',
] as const

export interface ProductEditorWorkflowStepDefinitionsOptions {
  additionalProductDetailsErrorKeys?: readonly string[]
  productDetailsMatchesError?: ProductEditorWorkflowStep['matchesError']
  productSpecificSteps?: readonly ProductEditorWorkflowStep[]
}

export const createProductEditorWorkflowStepDefinitions = (
  options: ProductEditorWorkflowStepDefinitionsOptions = {},
): ProductEditorWorkflowStep[] => [
  {
    id: 'product-details',
    label: '商品资料',
    errorKeys: [...productDetailsErrorKeys, ...(options.additionalProductDetailsErrorKeys || [])],
    matchesError: options.productDetailsMatchesError,
  },
  ...(options.productSpecificSteps || []),
  { id: 'sales-variants', label: 'SKU 与库存', errorKeys: ['variants'] },
  { id: 'customs-information', label: '清关资料', errorKeys: customsInformationErrorKeys },
  { id: 'publishing', label: '发布设置', errorKeys: publishingErrorKeys },
]
