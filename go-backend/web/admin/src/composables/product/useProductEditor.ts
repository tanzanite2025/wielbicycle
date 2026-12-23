import { computed, reactive, ref } from 'vue'
import { toast } from 'vue-sonner'
import productApi from '@/api/products'
import { useProductMediaManager } from '@/composables/product/useProductMediaManager'
import { useProductEditorRequiredSystemCategories } from '@/composables/product/useProductEditorRequiredSystemCategories'
import { createProductEditorSystemCategoryRoutes } from '@/composables/product/productEditorSystemCategoryRoutes'
import { useBicycleTireProductEditorCatalog } from '@/composables/product/useBicycleTireProductEditorCatalog'
import { buildProductMediaFormValues } from '@/lib/productMediaForm'
import { getProductEditorTypeAdapter } from '@/modules/product/productEditorTypeAdapterRegistry'
import axios from '@/utils/axios'
import type { ProductFormRecord, ProductVariantForm } from '@/modules/product/productEditorTypes'

type ProductEditorMode = 'create' | 'edit'

interface ProductEditorCallbackResult {
  keepDialogOpen?: boolean
}

export const useProductEditor = (options: Record<string, any> = {}) => {
  const refreshProducts = options.refreshProducts || (() => Promise.resolve())
  const resolveDefaultLocale = () => options.defaultLocale?.value || options.defaultLocale || ''
  const afterProductLoaded = options.afterProductLoaded as (
    product: any | null,
    mode: ProductEditorMode,
  ) => Promise<void> | void
  const afterProductSaved = options.afterProductSaved as (
    product: any,
    mode: ProductEditorMode,
  ) => Promise<ProductEditorCallbackResult | void> | ProductEditorCallbackResult | void
  const defaultPrimaryCurrency = 'USD'
  const normalizeCurrencyCode = (value: any) => String(value || '').trim().toUpperCase()
  const validCurrencyCodeOrDefault = (value: any) => {
    const code = normalizeCurrencyCode(value)
    return /^[A-Z]{3}$/.test(code) ? code : defaultPrimaryCurrency
  }

  const {
    carbonRimSystemCategoryDisplayPath,
    carbonSpokeSystemCategoryDisplayPath,
    bicycleTireSystemCategoryDisplayPath,
    wheelsetSystemCategoryDisplayPath,
    spokesSystemCategoryDisplayPath,
    spokeNipplesSystemCategoryDisplayPath,
    hubSystemCategoryDisplayPath,
    loadRequiredCarbonSpokeSystemCategory,
    loadRequiredCarbonRimSystemCategory,
    loadRequiredBicycleTireSystemCategory,
    loadRequiredWheelsetSystemCategory,
    loadRequiredSpokesSystemCategory,
    loadRequiredSpokeNipplesSystemCategory,
    loadRequiredHubSystemCategory,
  } = useProductEditorRequiredSystemCategories()
  const productEditorSystemCategoryRoutes = createProductEditorSystemCategoryRoutes({
    carbonSpoke: {
      loadRequiredSystemCategory: loadRequiredCarbonSpokeSystemCategory,
      getSystemCategoryDisplayPath: () => carbonSpokeSystemCategoryDisplayPath.value,
    },
    carbonRim: {
      loadRequiredSystemCategory: loadRequiredCarbonRimSystemCategory,
      getSystemCategoryDisplayPath: () => carbonRimSystemCategoryDisplayPath.value,
    },
    bicycleTire: {
      loadRequiredSystemCategory: loadRequiredBicycleTireSystemCategory,
      getSystemCategoryDisplayPath: () => bicycleTireSystemCategoryDisplayPath.value,
    },
    wheelset: {
      loadRequiredSystemCategory: loadRequiredWheelsetSystemCategory,
      getSystemCategoryDisplayPath: () => wheelsetSystemCategoryDisplayPath.value,
    },
    spokes: {
      loadRequiredSystemCategory: loadRequiredSpokesSystemCategory,
      getSystemCategoryDisplayPath: () => spokesSystemCategoryDisplayPath.value,
    },
    spokeNipples: {
      loadRequiredSystemCategory: loadRequiredSpokeNipplesSystemCategory,
      getSystemCategoryDisplayPath: () => spokeNipplesSystemCategoryDisplayPath.value,
    },
    hub: {
      loadRequiredSystemCategory: loadRequiredHubSystemCategory,
      getSystemCategoryDisplayPath: () => hubSystemCategoryDisplayPath.value,
    },
  })
  const primaryCurrency = ref(defaultPrimaryCurrency)
  const currencyPolicyLoaded = ref(false)
  const dialogVisible = ref(false)
  const dialogMode = ref<'create' | 'edit'>('create')
  const submitting = ref(false)
  const productEditorSuccessfulSaveRevision = ref(0)
  const formErrors = reactive<Record<string, string>>({})

  const productFormAdapter = getProductEditorTypeAdapter('')
  const productForm = reactive<ProductFormRecord>(
    productFormAdapter.createProductForm(validCurrencyCodeOrDefault(primaryCurrency.value), resolveDefaultLocale()),
  )

  const clearFormErrors = () => Object.keys(formErrors).forEach((key) => delete formErrors[key])
  const clearFieldError = (field: string) => { delete formErrors[field] }

  const {
    uploadingMedia,
    addMediaUrl,
    handleMediaUpload,
    setPrimaryMedia,
    moveMedia,
    removeMedia,
    normalizeFormMedia
  } = useProductMediaManager(productForm, { clearFieldError })

  const {
    schwalbeTireCatalogItems,
    schwalbeTireCatalogLoading,
    schwalbeTireCatalogError,
    selectedSchwalbeTireArticleNo,
    fetchSchwalbeTireCatalog,
    setBicycleTireProductFromSchwalbeCatalog,
  } = useBicycleTireProductEditorCatalog(productForm, clearFieldError)
  const defaultVariantIndex = computed(() => {
    const index = productForm.variants.findIndex((variant: any) => variant.is_default)
    return index >= 0 ? index : 0
  })
  const productCategorySelectValue = computed(() => productForm.product_category_id == null ? '__none__' : String(productForm.product_category_id))
  const brandSelectValue = computed(() => productForm.brand_id == null ? '__none__' : String(productForm.brand_id))
  const afterSalesTemplateSelectValue = computed(() => productForm.after_sales_template_id == null ? '__none__' : String(productForm.after_sales_template_id))
  const packagingTemplateSelectValue = computed(() => productForm.packaging_template_id == null ? '__none__' : String(productForm.packaging_template_id))
  const setProductBrand = (value: string) => {
    productForm.brand_id = value === '__none__' ? null : Number(value)
    clearFieldError('brand_id')
  }
  const setProductCategory = (value: string) => {
    if (!getProductEditorTypeAdapter(productForm.product_type).allowsProductCategoryChange) return
    productForm.product_category_id = value === '__none__' ? null : Number(value)
    clearFieldError('product_category_id')
  }
  const setProductInformationTemplate = (field: string, value: string) => {
    productForm[field] = value === '__none__' ? null : Number(value)
    clearFieldError(field)
  }
  const applyCustomsClassification = (profile: Record<string, any>) => {
    productForm.customs_classification_profile_id = profile?.id ? Number(profile.id) : null
    productForm.hs_code = String(profile?.hs_code || '')
    productForm.cn_code = String(profile?.cn_code || '')
    productForm.country_of_origin = String(profile?.country_of_origin || '').toUpperCase()
    productForm.customs_description = String(profile?.customs_description || '')
    ;['hs_code', 'cn_code', 'country_of_origin', 'customs_description'].forEach(clearFieldError)
  }
  const clearCustomsClassification = () => {
    productForm.customs_classification_profile_id = null
  }
  const primaryPriceCurrency = () => validCurrencyCodeOrDefault(primaryCurrency.value)

  const fetchPrimaryPricingCurrency = async (force = false) => {
    if (!force && currencyPolicyLoaded.value) return primaryPriceCurrency()
    try {
      const response = await axios.get('/api/admin/settings/currency-policy')
      primaryCurrency.value = validCurrencyCodeOrDefault(response.data?.policy?.primary_currency)
      currencyPolicyLoaded.value = true
    } catch (error) {
      console.error('Failed to fetch primary pricing currency:', error)
      primaryCurrency.value = defaultPrimaryCurrency
    }
    return primaryPriceCurrency()
  }

  const createEmptyVariant = (
    overrides: Record<string, any> = {},
    productType = productForm.product_type,
  ): ProductVariantForm => getProductEditorTypeAdapter(productType).createProductVariant(
    productForm,
    primaryPriceCurrency(),
    Boolean(overrides.is_default),
    Number(overrides.sort_order ?? productForm.variants.length * 10),
  )

  const addVariant = (): void => {
    const blockedMessage = getProductEditorTypeAdapter(productForm.product_type)
      .getAddVariantBlockedMessage(productForm.parent_id)
    if (blockedMessage) {
      toast.warning(blockedMessage)
      return
    }
    productForm.variants.push(createEmptyVariant({ is_default: productForm.variants.length === 0 }))
    clearFieldError('variants')
  }

  const removeVariant = (index: number): void => {
    const blockedMessage = getProductEditorTypeAdapter(productForm.product_type)
      .getRemoveVariantBlockedMessage(productForm.variants[index])
    if (blockedMessage) {
      toast.warning(blockedMessage)
      return
    }
    const productEditorTypeAdapter = getProductEditorTypeAdapter(productForm.product_type)
    const minimumVariantCount = productForm.status === 'inactive' && productEditorTypeAdapter.allowsEmptyVariantListWhenInactive
      ? 0
      : 1
    if (productForm.variants.length <= minimumVariantCount) {
      toast.warning('至少保留一个变体')
      return
    }
    const wasDefault = productForm.variants[index]?.is_default
    productForm.variants.splice(index, 1)
    if (wasDefault) setDefaultVariant(0)
  }

  const setDefaultVariant = (index: number) => {
    productForm.variants.forEach((variant: any, currentIndex: number) => { variant.is_default = currentIndex === index })
  }

  const ensureDefaultVariantIsEnabled = () => {
    if (!productForm.variants.length) return
    const currentDefaultIndex = productForm.variants.findIndex((variant: any) => variant.is_default)
    if (productForm.status === 'inactive' && currentDefaultIndex >= 0) return
    const activeDefaultIndex = productForm.variants.findIndex((variant: any) => variant.is_default && variant.is_active !== false)
    if (activeDefaultIndex >= 0) return
    const firstActiveIndex = productForm.variants.findIndex((variant: any) => variant.is_active !== false)
    setDefaultVariant(firstActiveIndex >= 0 ? firstActiveIndex : 0)
  }

  const setVariantActive = (index: number, isActive: boolean) => {
    const variant = productForm.variants[index]
    if (!variant) return
    variant.is_active = Boolean(isActive)
    ensureDefaultVariantIsEnabled()
    clearFieldError('variants')
  }

  const replaceProductForm = (form: ProductFormRecord) => {
    Object.keys(productForm).forEach((key) => {
      if (!(key in form)) delete productForm[key]
    })
    Object.assign(productForm, form)
  }

  const createProductFormForType = (
    productEditorTypeAdapter: ReturnType<typeof getProductEditorTypeAdapter>,
    productCategoryID: number | null,
  ): ProductFormRecord => {
    const form = productEditorTypeAdapter.createProductForm(primaryPriceCurrency(), resolveDefaultLocale())
    form.product_category_id = productCategoryID
    form.variants = Array.from({ length: productEditorTypeAdapter.initialVariantCount }, (_, index) => (
      productEditorTypeAdapter.createProductVariant(form, form.currency, index === 0, index * 10)
    ))
    return form
  }

  const validateProductSubmission = (
    payload: Record<string, any>,
    productEditorTypeAdapter: ReturnType<typeof getProductEditorTypeAdapter>,
  ): boolean => {
    clearFormErrors()
    Object.assign(formErrors, productEditorTypeAdapter.validateProductSubmission(payload, productForm))
    if (productForm.media.some((item: any) => !String(item.url || '').trim())) {
      formErrors.media = '媒体条目必须填写 URL，空条目请删除'
    }
    if (Object.keys(formErrors).length > 0) {
      toast.error('请检查商品表单中的必填项')
      return false
    }
    return true
  }

  const notifyProductLoaded = async (product: any | null, mode: ProductEditorMode) => {
    if (!afterProductLoaded) return
    try {
      await afterProductLoaded(product, mode)
    } catch (error) {
      console.error('Failed to load independent product add-on data:', error)
    }
  }

  const notifyProductSaved = async (product: any, mode: ProductEditorMode): Promise<ProductEditorCallbackResult> => {
    if (!afterProductSaved) return {}
    try {
      return (await afterProductSaved(product, mode)) || {}
    } catch (error) {
      // Product persistence has already succeeded. Keep the dialog open so an
      // independent add-on failure can be retried without submitting again.
      console.error('Failed to save independent product add-on data:', error)
      return { keepDialogOpen: true }
    }
  }

  const getRequiredSystemCategoryRouteForProductType = (productType: string | undefined) => {
    const systemCategoryKey = getProductEditorTypeAdapter(productType).requiredSystemCategoryKey
    return systemCategoryKey ? productEditorSystemCategoryRoutes[systemCategoryKey] : null
  }

  const showCreateDialog = async (productType = '') => {
    const productEditorTypeAdapter = getProductEditorTypeAdapter(productType)
    const requiredSystemCategoryRoute = getRequiredSystemCategoryRouteForProductType(productType)
    let productCategoryID: number | null = null
    if (requiredSystemCategoryRoute) {
      try {
        productCategoryID = (await requiredSystemCategoryRoute.loadRequiredSystemCategory()).id
      } catch (error) {
        toast.error(error instanceof Error
          ? error.message
          : productEditorTypeAdapter.systemCategoryLoadErrorMessage || '读取商品系统分类失败，请重试')
        return
      }
    }

    await fetchPrimaryPricingCurrency()
    dialogMode.value = 'create'
    replaceProductForm(createProductFormForType(productEditorTypeAdapter, productCategoryID))
    clearFormErrors()
    await notifyProductLoaded(null, 'create')
    dialogVisible.value = true
    if (productEditorTypeAdapter.loadsBicycleTireCatalog) void fetchSchwalbeTireCatalog()
  }

  const showEditDialog = async (product: any) => {
    dialogMode.value = 'edit'
    let detail = product
    try {
      await fetchPrimaryPricingCurrency()
      detail = await productApi.get(product.id)
      const productEditorTypeAdapter = getProductEditorTypeAdapter(detail.product_type)
      const requiredSystemCategoryRoute = getRequiredSystemCategoryRouteForProductType(detail.product_type)
      if (requiredSystemCategoryRoute) {
        const category = await requiredSystemCategoryRoute.loadRequiredSystemCategory()
        if (detail.product_category_id !== category.id) {
          throw new Error(productEditorTypeAdapter.systemCategoryEditMismatchMessage || '商品分类不正确，请检查系统分类配置')
        }
      }
    } catch (error) {
      toast.error(error instanceof Error ? error.message : '获取商品详情失败，请重试后再编辑')
      return
    }

    const productEditorTypeAdapter = getProductEditorTypeAdapter(detail.product_type)
    replaceProductForm(productEditorTypeAdapter.restoreProductFormFromRecord(
      detail,
      primaryPriceCurrency(),
      resolveDefaultLocale(),
      buildProductMediaFormValues,
    ))
    clearFormErrors()
    await notifyProductLoaded(detail, 'edit')
    dialogVisible.value = true
    if (productEditorTypeAdapter.loadsBicycleTireCatalog) await fetchSchwalbeTireCatalog()
  }

  const submitForm = async () => {
    if (submitting.value || uploadingMedia.value) return
    submitting.value = true
    try {
      const productEditorTypeAdapter = getProductEditorTypeAdapter(productForm.product_type)
      ensureDefaultVariantIsEnabled()
      const payload = productEditorTypeAdapter.buildProductSubmission(productForm, normalizeFormMedia)
      const requiredSystemCategoryRoute = getRequiredSystemCategoryRouteForProductType(productEditorTypeAdapter.productType)
      if (requiredSystemCategoryRoute) {
        const category = await requiredSystemCategoryRoute.loadRequiredSystemCategory()
        if (payload.product_category_id !== category.id) {
          formErrors.product_category_id = productEditorTypeAdapter.systemCategorySubmitMismatchMessage?.(
            requiredSystemCategoryRoute.getSystemCategoryDisplayPath(),
          ) || '商品必须归入对应的系统分类'
          toast.error(formErrors.product_category_id)
          return
        }
      }
      if (!validateProductSubmission(payload, productEditorTypeAdapter)) return
      const savedMode = dialogMode.value
      const savedProduct = await productEditorTypeAdapter.saveProductSubmission(payload, savedMode)
      toast.success(savedMode === 'create' ? '商品创建成功' : '商品更新成功')
      productForm.id = savedProduct.id
      dialogMode.value = 'edit'
      productForm.variants.forEach((variant: any) => {
        const saved = savedProduct.variants?.find((item: any) => item.sku === variant.sku)
        if (saved) variant.id = saved.id
      })
      productEditorSuccessfulSaveRevision.value += 1
      const afterSaveResult = await notifyProductSaved(savedProduct, savedMode)
      if (!afterSaveResult.keepDialogOpen) dialogVisible.value = false
      await refreshProducts()
    } catch (error: any) {
      formErrors.submit = error?.response?.data?.error || error?.message || '商品保存失败，请检查资料后重试'
      toast.error(formErrors.submit)
      console.error('Failed to save product:', error)
    } finally {
      submitting.value = false
    }
  }

  const closeDialog = () => {
    dialogVisible.value = false
  }

  return {
    carbonRimSystemCategoryDisplayPath,
    carbonSpokeSystemCategoryDisplayPath,
    bicycleTireSystemCategoryDisplayPath,
    wheelsetSystemCategoryDisplayPath,
    spokesSystemCategoryDisplayPath,
    spokeNipplesSystemCategoryDisplayPath,
    hubSystemCategoryDisplayPath,
    schwalbeTireCatalogItems,
    schwalbeTireCatalogLoading,
    schwalbeTireCatalogError,
    selectedSchwalbeTireArticleNo,
    dialogVisible,
    dialogMode,
    submitting,
    productEditorSuccessfulSaveRevision,
    formErrors,
    productForm,
    uploadingMedia,
    defaultVariantIndex,
    productCategorySelectValue,
    brandSelectValue,
    afterSalesTemplateSelectValue,
    packagingTemplateSelectValue,
    setProductBrand,
    setProductCategory,
    setProductInformationTemplate,
    applyCustomsClassification,
    clearCustomsClassification,
    clearFieldError,
    addMediaUrl,
    handleMediaUpload,
    setPrimaryMedia,
    moveMedia,
    removeMedia,
    addVariant,
    removeVariant,
    setDefaultVariant,
    setVariantActive,
    fetchSchwalbeTireCatalog,
    setSchwalbeTireCatalogModel: setBicycleTireProductFromSchwalbeCatalog,
    showCreateDialog,
    showEditDialog,
    submitForm,
    closeDialog
  }
}

export default useProductEditor

