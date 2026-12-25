<template>
  <Teleport to="body">
    <Transition
      enter-active-class="transition-opacity duration-300 ease-out"
      leave-active-class="transition-opacity duration-200 ease-in"
      enter-from-class="opacity-0"
      leave-to-class="opacity-0"
    >
      <div
        v-if="modelValue"
        class="tire-rim-width-matched-tire-products-dialog fixed inset-0 z-[14000] flex items-end justify-center p-0 tz-mobile-safe-modal-mask"
        role="presentation"
        @click.self="closeMatchedTireProductsDialog"
      >
        <Transition
          enter-active-class="transition-all duration-300 ease-out"
          leave-active-class="transition-all duration-200 ease-in"
          enter-from-class="translate-y-full opacity-0"
          enter-to-class="translate-y-0 opacity-100"
          leave-from-class="translate-y-0 opacity-100"
          leave-to-class="translate-y-full opacity-0"
          appear
        >
          <section
            v-if="modelValue"
            ref="dialogElement"
            class="tire-rim-width-matched-tire-products-dialog__panel relative flex w-full flex-col overflow-hidden"
            role="dialog"
            aria-modal="true"
            tabindex="-1"
            :aria-labelledby="dialogTitleId"
            @click.stop
          >
            <header class="tire-rim-width-matched-tire-products-dialog__header">
              <div class="min-w-0">
                <h2 :id="dialogTitleId" class="tire-rim-width-matched-tire-products-dialog__title">
                  {{ t('guidesTireRimHelper.matchedTireProductsTitle') }}
                </h2>
                <p
                  v-if="showExactTireWidthCriteriaLabel"
                  class="tire-rim-width-matched-tire-products-dialog__criteria"
                >
                  {{ exactTireWidthCriteriaText }}
                </p>
                <p
                  v-else-if="showMatchingTireWidthRangeLabel"
                  class="tire-rim-width-matched-tire-products-dialog__criteria"
                >
                  {{ matchingTireWidthRangeCriteriaText }}
                </p>
              </div>
              <button
                type="button"
                class="tz-global-close-btn shrink-0"
                :aria-label="t('common.close', 'Close')"
                @click="closeMatchedTireProductsDialog"
              >
                <Icon name="lucide:x" class="h-3.5 w-3.5" aria-hidden="true" />
              </button>
            </header>

            <div class="tire-rim-width-matched-tire-products-dialog__body">
              <section class="tire-rim-width-matched-tire-products-dialog__matched-row">
                <p v-if="isLoading" class="tire-rim-width-matched-tire-products-dialog__status" role="status">
                  <Icon name="lucide:loader-circle" class="h-4 w-4 animate-spin" aria-hidden="true" />
                  {{ t('guidesTireRimHelper.matchedTireProductsLoading') }}
                </p>
                <div v-else-if="loadError" class="tire-rim-width-matched-tire-products-dialog__status" role="alert">
                  <p>{{ t('guidesTireRimHelper.matchedTireProductsError') }}</p>
                  <button
                    type="button"
                    class="tire-rim-width-matched-tire-products-dialog__retry"
                    @click="loadMatchedTireProducts"
                  >
                    {{ t('common.retry', 'Retry') }}
                  </button>
                </div>
                <p v-else-if="matchedTireProducts.length === 0" class="tire-rim-width-matched-tire-products-dialog__status" role="status">
                  {{ t('guidesTireRimHelper.matchedTireProductsEmpty') }}
                </p>
                <div v-else class="tire-rim-width-matched-tire-products-dialog__matched-grid">
                  <div
                    v-for="product in matchedTireProducts"
                    :key="product.productId"
                    class="tire-rim-width-matched-tire-products-dialog__product"
                  >
                    <ShopProductDisplayCard
                      :product="product"
                      density="quick-buy"
                      :show-rating="false"
                      :show-share-action="false"
                      :show-wishlist-action="false"
                      :show-view-action="true"
                    />
                    <p class="tire-rim-width-matched-tire-products-dialog__etrto">
                      {{ product.bicycleTireSpecification?.etrto }}
                      <span v-if="product.bicycleTireSpecification?.inch_designation">
                        · {{ product.bicycleTireSpecification.inch_designation }}
                      </span>
                    </p>
                  </div>
                </div>
              </section>

              <section class="tire-rim-width-matched-tire-products-dialog__recommendations-row">
                <ProductRecommendations
                  surface="tire_rim_width_matched_dialog"
                  density="compact"
                  :force-horizontal-carousel="true"
                  :limit="6"
                  :exclude-product-ids="matchedTireProducts.map(product => product.productId)"
                />
              </section>
            </div>
          </section>
        </Transition>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, useId, watch } from 'vue'
import { useI18n } from '#imports'
import { useFocusTrap } from '@vueuse/integrations/useFocusTrap'
import ShopProductDisplayCard from '~/components/shop/ShopProductDisplayCard.vue'
import ProductRecommendations from '~/components/shop/ProductRecommendations.vue'
import { useShopProducts, type ShopProduct } from '~/composables/useShopProducts'
import type { TireRimWidthRange } from '~/data/tireguides/tireRimWidthReferencePresentation'
import { useVisibleOverlayBackRegistration } from '~/composables/useVisibleOverlayBackRegistration'
import { setSidebarHandlesHidden } from '~/utils/sidebarHandles'

const props = defineProps<{
  modelValue: boolean
  exactTireWidthMm: number | null
  matchingTireWidthRange: TireRimWidthRange | null
}>()

const emit = defineEmits<{
  'update:modelValue': [value: boolean]
}>()

const TIRE_CATEGORY_PRODUCT_PAGE_SIZE = 24
const SIDEBAR_TOKEN = 'tire-rim-width-matched-tire-products-dialog'
const { t } = useI18n()
const { fetchPublicShopProducts } = useShopProducts()
const dialogTitleId = `tire-rim-width-matched-tire-products-dialog-title-${useId()}`
const dialogElement = ref<HTMLElement | null>(null)
const allBicycleTireProducts = ref<ShopProduct[]>([])
const isLoading = ref(false)
const hasLoadedProducts = ref(false)
const loadError = ref(false)
const {
  activate: activateMatchedTireProductsFocusTrap,
  deactivate: deactivateMatchedTireProductsFocusTrap,
} = useFocusTrap(dialogElement, { escapeDeactivates: false, allowOutsideClick: true })

const parseBicycleTireNominalWidthMillimeters = (etrto: unknown): number | null => {
  const match = String(etrto || '').trim().match(/^([1-9]\d{0,2})-\d{3}$/)
  if (!match?.[1]) return null

  const widthMm = Number(match[1])
  return Number.isSafeInteger(widthMm) ? widthMm : null
}

const exactWidthProducts = computed(() => {
  const exactTireWidthMm = props.exactTireWidthMm
  if (!Number.isSafeInteger(exactTireWidthMm) || Number(exactTireWidthMm) <= 0) return []

  return allBicycleTireProducts.value.filter((product) => (
    parseBicycleTireNominalWidthMillimeters(product.bicycleTireSpecification?.etrto) === exactTireWidthMm
  ))
})

const matchingRangeProducts = computed(() => {
  const range = props.matchingTireWidthRange
  if (!range || !Number.isFinite(range.min) || !Number.isFinite(range.max)) return []

  return allBicycleTireProducts.value.filter((product) => {
    const widthMm = parseBicycleTireNominalWidthMillimeters(product.bicycleTireSpecification?.etrto)
    return widthMm !== null && widthMm >= range.min && widthMm <= range.max
  })
})

const showExactTireWidthLabel = computed(() => Number.isSafeInteger(props.exactTireWidthMm) && Number(props.exactTireWidthMm) > 0)
const showExactTireWidthCriteriaLabel = computed(() => (
  showExactTireWidthLabel.value
  && (!hasLoadedProducts.value || exactWidthProducts.value.length > 0 || !props.matchingTireWidthRange)
))
const showMatchingTireWidthRangeLabel = computed(() => (
  Boolean(props.matchingTireWidthRange) && !showExactTireWidthCriteriaLabel.value
))
const exactTireWidthCriteriaText = computed(() => (
  showExactTireWidthLabel.value
    ? t('guidesTireRimHelper.matchedTireProductsExactWidth', { width: props.exactTireWidthMm })
    : ''
))
const matchingTireWidthRangeCriteriaText = computed(() => {
  const range = props.matchingTireWidthRange
  if (!range) return ''

  return t('guidesTireRimHelper.matchedTireProductsWidthRange', {
    range: `${range.min}–${range.max}`,
  })
})

const matchedTireProducts = computed(() => {
  const products = exactWidthProducts.value.length > 0
    ? exactWidthProducts.value
    : matchingRangeProducts.value

  return [...products].sort((left, right) => (
    (parseBicycleTireNominalWidthMillimeters(left.bicycleTireSpecification?.etrto) || 0)
      - (parseBicycleTireNominalWidthMillimeters(right.bicycleTireSpecification?.etrto) || 0)
    || left.title.localeCompare(right.title)
  ))
})

const closeMatchedTireProductsDialog = (): void => {
  emit('update:modelValue', false)
}

const loadMatchedTireProducts = async (): Promise<void> => {
  if (isLoading.value || hasLoadedProducts.value) return

  isLoading.value = true
  loadError.value = false

  try {
    const loadedProducts: ShopProduct[] = []
    let currentPage = 1
    let hasMorePages = true

    while (hasMorePages) {
      const result = await fetchPublicShopProducts({
        product_category: 'tire',
        page: currentPage,
        page_size: TIRE_CATEGORY_PRODUCT_PAGE_SIZE,
      })
      loadedProducts.push(...result.items)
      hasMorePages = result.hasMore === true && result.items.length > 0
      currentPage += 1
    }

    allBicycleTireProducts.value = loadedProducts.filter((product) => (
      product.productType === 'bicycle_tire'
      && product.productCategorySlug === 'tire'
      && product.bicycleTireSpecification?.schema_version === 1
    ))
    hasLoadedProducts.value = true
  } catch {
    loadError.value = true
  } finally {
    isLoading.value = false
  }
}

useVisibleOverlayBackRegistration(
  'tire-rim-width-matched-tire-products-dialog',
  () => props.modelValue,
  closeMatchedTireProductsDialog,
)

watch(
  () => props.modelValue,
  async (open) => {
    setSidebarHandlesHidden(SIDEBAR_TOKEN, open)
    if (!open) {
      deactivateMatchedTireProductsFocusTrap()
      return
    }

    await nextTick()
    if (!props.modelValue) return
    activateMatchedTireProductsFocusTrap()
    void loadMatchedTireProducts()
  },
  { immediate: true, flush: 'post' },
)

const handleMatchedTireProductsEscapeKey = (event: KeyboardEvent): void => {
  if (event.key !== 'Escape' || !props.modelValue) return
  event.preventDefault()
  closeMatchedTireProductsDialog()
}

if (import.meta.client) {
  window.addEventListener('keydown', handleMatchedTireProductsEscapeKey)
}

onBeforeUnmount(() => {
  setSidebarHandlesHidden(SIDEBAR_TOKEN, false)
  deactivateMatchedTireProductsFocusTrap()
  if (import.meta.client) {
    window.removeEventListener('keydown', handleMatchedTireProductsEscapeKey)
  }
})
</script>

<style scoped>
.tire-rim-width-matched-tire-products-dialog {
  width: 100vw;
  background: rgba(15, 23, 42, 0.38);
  -webkit-backdrop-filter: blur(3px);
  backdrop-filter: blur(3px);
}

.tire-rim-width-matched-tire-products-dialog__panel {
  width: 100%;
  height: 90vh;
  max-height: 900px;
  max-width: none;
  border: 1px solid rgba(5, 150, 105, 0.22);
  border-radius: 1.25rem 1.25rem 0 0;
  background: var(--tz-card-surface);
  box-shadow: 0 24px 80px rgba(20, 32, 43, 0.16);
}

.tire-rim-width-matched-tire-products-dialog__panel::before {
  position: absolute;
  top: 0;
  right: 0;
  left: 0;
  z-index: 2;
  height: 1px;
  content: '';
  background: #059669;
  opacity: 0.62;
}

.tire-rim-width-matched-tire-products-dialog__header {
  position: relative;
  z-index: 1;
  display: flex;
  flex: 0 0 auto;
  align-items: flex-start;
  justify-content: space-between;
  gap: 1rem;
  border-bottom: 1px solid var(--tz-border-subtle);
  padding: 1rem 1.25rem;
}

.tire-rim-width-matched-tire-products-dialog__title {
  color: var(--tz-text-primary);
  font-size: 1.125rem;
  font-weight: 700;
}

.tire-rim-width-matched-tire-products-dialog__criteria {
  margin-top: 0.25rem;
  color: var(--tz-text-secondary);
  font-size: 14px;
}

.tire-rim-width-matched-tire-products-dialog__body {
  display: grid;
  min-height: 0;
  flex: 1 1 auto;
  grid-template-rows: minmax(0, 1fr) minmax(0, 1fr);
  gap: 0.75rem;
  overflow: hidden;
  padding: 1rem 1.25rem 1.5rem;
  -webkit-overflow-scrolling: touch;
}

.tire-rim-width-matched-tire-products-dialog__matched-row {
  display: flex;
  flex: 1 1 auto;
  flex-direction: column;
  min-width: 0;
  min-height: 0;
  overflow: hidden;
  border: 1px solid var(--tz-border-subtle);
  border-radius: 0.85rem;
  background: var(--tz-form-panel-surface);
  padding: 0.75rem;
}

.tire-rim-width-matched-tire-products-dialog__recommendations-row {
  min-width: 0;
  min-height: 0;
  overflow: hidden;
  border: 1px solid var(--tz-border-subtle);
  border-radius: 0.85rem;
  background: var(--tz-form-panel-surface);
  padding: 0.75rem;
}

.tire-rim-width-matched-tire-products-dialog__recommendations-row :deep(.product-recommendations) {
  --recommendation-card-width: clamp(10rem, 20vw, 17rem);
  height: 100%;
  min-height: 0;
  grid-template-rows: auto minmax(0, 1fr);
  gap: 0.5rem;
  overflow: hidden;
}

.tire-rim-width-matched-tire-products-dialog__recommendations-row :deep(.product-recommendations__viewport) {
  min-height: 0;
}

.tire-rim-width-matched-tire-products-dialog__recommendations-row :deep(.product-recommendations__card .tz-product-card) {
  --tz-product-card-width: 100%;
  --tz-product-card-media-size: 4rem;
  --tz-product-card-content-height: auto;
}

.tire-rim-width-matched-tire-products-dialog__recommendations-row :deep(.product-recommendations__card .tz-product-card__image) {
  height: var(--tz-product-card-media-size) !important;
  aspect-ratio: 2.5 / 1;
}

.tire-rim-width-matched-tire-products-dialog__recommendations-row :deep(.product-recommendations__card .shop-product-display-card__actions) {
  padding: 0 0.5rem 0.5rem;
}

.tire-rim-width-matched-tire-products-dialog__recommendations-row :deep(.product-recommendations__card .shop-product-display-card__rating) {
  display: none;
}

.tire-rim-width-matched-tire-products-dialog__matched-grid {
  display: grid;
  width: 100%;
  max-width: 45rem;
  min-height: 0;
  flex: 1 1 auto;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  align-content: start;
  justify-content: center;
  gap: 0.75rem;
  margin-inline: auto;
  overflow-y: auto;
  overscroll-behavior: contain;
  scrollbar-gutter: stable;
  -webkit-overflow-scrolling: touch;
}

.tire-rim-width-matched-tire-products-dialog__product {
  display: grid;
  width: 100%;
  max-width: 18rem;
  min-width: 0;
  align-content: start;
  gap: 0.25rem;
  justify-self: center;
}

.tire-rim-width-matched-tire-products-dialog__product:only-child {
  grid-column: 1 / -1;
}

.tire-rim-width-matched-tire-products-dialog__product :deep(.shop-product-display-card--quick-buy .shop-product-display-card__image) {
  aspect-ratio: 2.8 / 1;
}

.tire-rim-width-matched-tire-products-dialog__product :deep(.shop-product-display-card__actions) {
  padding: 0 0.5rem 0.5rem;
}

.tire-rim-width-matched-tire-products-dialog__etrto {
  color: var(--tz-text-secondary);
  font-size: 14px;
  font-weight: 600;
  text-align: center;
}

.tire-rim-width-matched-tire-products-dialog__status {
  display: flex;
  min-height: 0;
  flex: 1 1 auto;
  align-items: center;
  justify-content: center;
  gap: 0.5rem;
  color: var(--tz-text-secondary);
  overflow-y: auto;
  text-align: center;
}

.tire-rim-width-matched-tire-products-dialog__retry {
  border-radius: 0.5rem;
  padding: 0.4rem 0.75rem;
  color: var(--tz-text-primary);
  background: var(--tz-form-control-surface);
  font-size: 14px;
  font-weight: 600;
}

@media (max-width: 767px) {
  .tire-rim-width-matched-tire-products-dialog__panel {
    height: 80vh;
    max-height: 80vh;
    border-radius: 1rem 1rem 0 0;
  }

  .tire-rim-width-matched-tire-products-dialog__header {
    padding: 0.875rem 1rem;
  }

  .tire-rim-width-matched-tire-products-dialog__body {
    padding: 0.875rem 1rem 1rem;
  }

  .tire-rim-width-matched-tire-products-dialog__matched-row {
    padding: 0.5rem;
  }

  .tire-rim-width-matched-tire-products-dialog__recommendations-row {
    padding: 0.5rem;
  }

  .tire-rim-width-matched-tire-products-dialog__recommendations-row :deep(.product-recommendations) {
    --recommendation-card-width: calc((100vw - 2.25rem) / 2);
  }

  .tire-rim-width-matched-tire-products-dialog__matched-grid {
    gap: 0.5rem;
  }
}

@supports (height: 100dvh) {
  .tire-rim-width-matched-tire-products-dialog__panel {
    height: 90dvh;
  }

  @media (max-width: 767px) {
    .tire-rim-width-matched-tire-products-dialog__panel {
      height: 80dvh;
      max-height: 80dvh;
    }
  }
}
</style>
