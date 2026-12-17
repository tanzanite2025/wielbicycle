import { computed, ref } from 'vue'
import schwalbeTireCatalogApi, { type SchwalbeTireCatalogItem } from '@/api/schwalbeTireCatalog'
import { createBicycleTireProductFormValuesFromSchwalbeCatalogItem } from '@/modules/product/bicycleTireDedicatedSpecificationFormValuesAndValidation'
import type { ProductFormRecord } from '@/modules/product/productEditorTypes'

export const useBicycleTireProductEditorCatalog = (
  form: ProductFormRecord,
  clearFieldError: (field: string) => void,
) => {
  const schwalbeTireCatalogItems = ref<SchwalbeTireCatalogItem[]>([])
  const schwalbeTireCatalogLoading = ref(false)
  const schwalbeTireCatalogError = ref('')

  const selectedSchwalbeTireArticleNo = computed(() =>
    String(form.bicycle_tire_specification?.article_no || ''),
  )

  const fetchSchwalbeTireCatalog = async (): Promise<void> => {
    schwalbeTireCatalogLoading.value = true
    schwalbeTireCatalogError.value = ''
    try {
      schwalbeTireCatalogItems.value = await schwalbeTireCatalogApi.list()
    } catch (error) {
      console.error('Failed to load Schwalbe tire catalog:', error)
      schwalbeTireCatalogError.value = '读取 Schwalbe 型号目录失败，请重试。'
    } finally {
      schwalbeTireCatalogLoading.value = false
    }
  }

  const setBicycleTireProductFromSchwalbeCatalog = (articleNo: string): void => {
    if (!articleNo || articleNo === '__none__') return
    const catalogItem = schwalbeTireCatalogItems.value.find(item => item.article_no === articleNo)
    if (!catalogItem) return

    const formValues = createBicycleTireProductFormValuesFromSchwalbeCatalogItem(catalogItem)
    form.bicycle_tire_specification = formValues.bicycle_tire_specification
    form.standard_product_identifier = formValues.standard_product_identifier
    clearFieldError('bicycle_tire_specification')
  }

  return {
    schwalbeTireCatalogItems,
    schwalbeTireCatalogLoading,
    schwalbeTireCatalogError,
    selectedSchwalbeTireArticleNo,
    fetchSchwalbeTireCatalog,
    setBicycleTireProductFromSchwalbeCatalog,
  }
}
