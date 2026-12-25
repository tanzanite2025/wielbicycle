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
        class="all-bicycle-tire-products-dialog fixed inset-0 z-[14000] flex items-end justify-center p-0 tz-mobile-safe-modal-mask"
        role="presentation"
        @click.self="closeAllBicycleTireProductsDialog"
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
            class="all-bicycle-tire-products-dialog__panel relative flex w-full flex-col overflow-hidden"
            role="dialog"
            aria-modal="true"
            tabindex="-1"
            :aria-labelledby="dialogTitleId"
            @click.stop
          >
            <header class="all-bicycle-tire-products-dialog__header">
              <h2 :id="dialogTitleId" class="all-bicycle-tire-products-dialog__title">
                {{ t('guidesTireRimHelper.findAllTires') }}
              </h2>
              <button
                type="button"
                class="tz-global-close-btn shrink-0"
                :aria-label="t('common.close', 'Close')"
                @click="closeAllBicycleTireProductsDialog"
              >
                <Icon name="lucide:x" aria-hidden="true" />
              </button>
            </header>

            <div class="all-bicycle-tire-products-dialog__body">
              <p
                v-if="isLoading && allBicycleTireProducts.length === 0"
                class="all-bicycle-tire-products-dialog__status"
                role="status"
              >
                <Icon name="lucide:loader-circle" class="h-4 w-4 animate-spin" aria-hidden="true" />
                {{ t('guidesTireRimHelper.allBicycleTireProductsLoading') }}
              </p>
              <div
                v-else-if="loadError && allBicycleTireProducts.length === 0"
                class="all-bicycle-tire-products-dialog__status"
                role="alert"
              >
                <p>{{ t('guidesTireRimHelper.allBicycleTireProductsError') }}</p>
                <button
                  type="button"
                  class="all-bicycle-tire-products-dialog__action"
                  @click="loadNextProductPage(false)"
                >
                  {{ t('common.retry', 'Retry') }}
                </button>
              </div>
              <p
                v-else-if="hasLoadedFirstPage && allBicycleTireProducts.length === 0"
                class="all-bicycle-tire-products-dialog__status"
                role="status"
              >
                {{ t('guidesTireRimHelper.allBicycleTireProductsEmpty') }}
              </p>
              <div v-else class="all-bicycle-tire-products-dialog__content">
                <div class="all-bicycle-tire-products-dialog__grid">
                  <div
                    v-for="product in allBicycleTireProducts"
                    :key="product.productId"
                    class="all-bicycle-tire-products-dialog__product"
                  >
                    <ShopProductDisplayCard
                      :product="product"
                      density="quick-buy"
                      :show-rating="false"
                      :show-share-action="false"
                      :show-wishlist-action="false"
                      :show-view-action="true"
                    />
                    <p class="all-bicycle-tire-products-dialog__etrto">
                      {{ product.bicycleTireSpecification?.etrto }}
                      <span v-if="product.bicycleTireSpecification?.inch_designation">
                        · {{ product.bicycleTireSpecification.inch_designation }}
                      </span>
                    </p>
                  </div>
                </div>

                <div v-if="hasMoreProducts || loadError" class="all-bicycle-tire-products-dialog__pagination">
                  <p v-if="loadError" class="all-bicycle-tire-products-dialog__pagination-error" role="alert">
                    {{ t('guidesTireRimHelper.allBicycleTireProductsError') }}
                  </p>
                  <button
                    type="button"
                    class="all-bicycle-tire-products-dialog__action"
                    :disabled="isLoading"
                    @click="loadNextProductPage(true)"
                  >
                    <Icon
                      v-if="isLoading"
                      name="lucide:loader-circle"
                      class="h-4 w-4 animate-spin"
                      aria-hidden="true"
                    />
                    {{ isLoading
                      ? t('guidesTireRimHelper.allBicycleTireProductsLoadingMore')
                      : loadError
                        ? t('common.retry', 'Retry')
                        : t('guidesTireRimHelper.allBicycleTireProductsLoadMore') }}
                  </button>
                </div>
              </div>
            </div>
          </section>
        </Transition>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { nextTick, onBeforeUnmount, ref, useId, watch } from 'vue'
import { useI18n } from '#imports'
import { useFocusTrap } from '@vueuse/integrations/useFocusTrap'
import ShopProductDisplayCard from '~/components/shop/ShopProductDisplayCard.vue'
import { useShopProducts, type ShopProduct } from '~/composables/useShopProducts'
import { useVisibleOverlayBackRegistration } from '~/composables/useVisibleOverlayBackRegistration'
import { setSidebarHandlesHidden } from '~/utils/sidebarHandles'

const props = defineProps<{
  modelValue: boolean
}>()

const emit = defineEmits<{
  'update:modelValue': [value: boolean]
}>()

const TIRE_CATEGORY_PRODUCT_PAGE_SIZE = 24
const SIDEBAR_TOKEN = 'all-bicycle-tire-products-dialog'
const { t } = useI18n()
const { fetchPublicShopProducts } = useShopProducts()
const dialogTitleId = `all-bicycle-tire-products-dialog-title-${useId()}`
const dialogElement = ref<HTMLElement | null>(null)
const allBicycleTireProducts = ref<ShopProduct[]>([])
const nextPageToLoad = ref(1)
const isLoading = ref(false)
const hasMoreProducts = ref(false)
const hasLoadedFirstPage = ref(false)
const loadError = ref(false)
const {
  activate: activateAllBicycleTireProductsFocusTrap,
  deactivate: deactivateAllBicycleTireProductsFocusTrap,
} = useFocusTrap(dialogElement, { escapeDeactivates: false, allowOutsideClick: true })

const closeAllBicycleTireProductsDialog = (): void => {
  emit('update:modelValue', false)
}

const loadNextProductPage = async (appendProducts: boolean): Promise<void> => {
  if (isLoading.value) return

  const page = appendProducts ? nextPageToLoad.value : 1
  isLoading.value = true
  loadError.value = false

  try {
    const result = await fetchPublicShopProducts({
      product_category: 'tire',
      page,
      page_size: TIRE_CATEGORY_PRODUCT_PAGE_SIZE,
    })
    const pageProducts = result.items.filter(product => (
      product.productType === 'bicycle_tire'
      && product.productCategorySlug === 'tire'
      && product.bicycleTireSpecification?.schema_version === 1
    ))

    if (appendProducts) {
      const productsById = new Map(allBicycleTireProducts.value.map(product => [product.productId, product]))
      for (const product of pageProducts) productsById.set(product.productId, product)
      allBicycleTireProducts.value = [...productsById.values()]
    } else {
      allBicycleTireProducts.value = pageProducts
    }

    nextPageToLoad.value = page + 1
    hasMoreProducts.value = result.hasMore === true && result.items.length > 0
    hasLoadedFirstPage.value = true
  } catch {
    loadError.value = true
  } finally {
    isLoading.value = false
  }
}

useVisibleOverlayBackRegistration(
  'all-bicycle-tire-products-dialog',
  () => props.modelValue,
  closeAllBicycleTireProductsDialog,
)

watch(
  () => props.modelValue,
  async (open) => {
    setSidebarHandlesHidden(SIDEBAR_TOKEN, open)
    if (!open) {
      deactivateAllBicycleTireProductsFocusTrap()
      return
    }

    await nextTick()
    if (!props.modelValue) return
    activateAllBicycleTireProductsFocusTrap()
    void loadNextProductPage(false)
  },
  { immediate: true, flush: 'post' },
)

const handleAllBicycleTireProductsEscapeKey = (event: KeyboardEvent): void => {
  if (event.key !== 'Escape' || !props.modelValue) return
  event.preventDefault()
  closeAllBicycleTireProductsDialog()
}

if (import.meta.client) {
  window.addEventListener('keydown', handleAllBicycleTireProductsEscapeKey)
}

onBeforeUnmount(() => {
  setSidebarHandlesHidden(SIDEBAR_TOKEN, false)
  deactivateAllBicycleTireProductsFocusTrap()
  if (import.meta.client) {
    window.removeEventListener('keydown', handleAllBicycleTireProductsEscapeKey)
  }
})
</script>

<style scoped>
.all-bicycle-tire-products-dialog {
  width: 100vw;
  background: rgba(15, 23, 42, 0.38);
  -webkit-backdrop-filter: blur(3px);
  backdrop-filter: blur(3px);
}

.all-bicycle-tire-products-dialog__panel {
  width: 100%;
  height: 82vh;
  max-height: 900px;
  border: 1px solid rgba(5, 150, 105, 0.22);
  border-radius: 1.25rem 1.25rem 0 0;
  background: var(--tz-card-surface);
  box-shadow: 0 24px 80px rgba(20, 32, 43, 0.16);
}

.all-bicycle-tire-products-dialog__panel::before {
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

.all-bicycle-tire-products-dialog__header {
  position: relative;
  z-index: 1;
  display: flex;
  flex: 0 0 auto;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  border-bottom: 1px solid var(--tz-border-subtle);
  padding: 1rem 1.25rem;
}

.all-bicycle-tire-products-dialog__title {
  min-width: 0;
  color: var(--tz-text-primary);
  font-size: 1.125rem;
  font-weight: 700;
}

.all-bicycle-tire-products-dialog__body {
  display: flex;
  min-height: 0;
  flex: 1 1 auto;
  overflow: hidden;
  padding: 1rem 1.25rem 1.5rem;
  -webkit-overflow-scrolling: touch;
}

.all-bicycle-tire-products-dialog__content {
  display: flex;
  width: 100%;
  min-width: 0;
  min-height: 0;
  flex: 1 1 auto;
  flex-direction: column;
}

.all-bicycle-tire-products-dialog__grid {
  display: grid;
  width: 100%;
  max-width: 72rem;
  min-height: 0;
  flex: 1 1 auto;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  align-content: start;
  gap: 0.75rem;
  margin-inline: auto;
  overflow-y: auto;
  overscroll-behavior: contain;
  scrollbar-gutter: stable;
  -webkit-overflow-scrolling: touch;
}

.all-bicycle-tire-products-dialog__product {
  display: grid;
  width: 100%;
  min-width: 0;
  align-content: start;
  gap: 0.35rem;
}

.all-bicycle-tire-products-dialog__etrto {
  color: var(--tz-text-secondary);
  font-size: 14px;
  font-weight: 600;
  text-align: center;
}

.all-bicycle-tire-products-dialog__status {
  display: flex;
  min-height: 0;
  flex: 1 1 auto;
  align-items: center;
  justify-content: center;
  flex-direction: column;
  gap: 0.75rem;
  color: var(--tz-text-secondary);
  overflow-y: auto;
  text-align: center;
}

.all-bicycle-tire-products-dialog__pagination {
  display: flex;
  flex: 0 0 auto;
  flex-direction: column;
  align-items: center;
  gap: 0.5rem;
  padding-top: 0.75rem;
}

.all-bicycle-tire-products-dialog__pagination-error {
  color: var(--tz-text-secondary);
  font-size: 14px;
  text-align: center;
}

.all-bicycle-tire-products-dialog__action {
  display: inline-flex;
  min-height: 2.5rem;
  align-items: center;
  justify-content: center;
  gap: 0.5rem;
  border-radius: 9999px;
  background: var(--tz-site-accent);
  padding: 0.5rem 1rem;
  color: #fff;
  font-size: 14px;
  font-weight: 600;
  transition: opacity 0.18s ease;
}

.all-bicycle-tire-products-dialog__action:disabled {
  cursor: wait;
  opacity: 0.65;
}

@media (max-width: 767px) {
  .all-bicycle-tire-products-dialog__panel {
    height: 80vh;
    max-height: 80vh;
    border-radius: 1rem 1rem 0 0;
  }

  .all-bicycle-tire-products-dialog__header {
    padding: 0.875rem 1rem;
  }

  .all-bicycle-tire-products-dialog__body {
    padding: 0.875rem 1rem 1rem;
  }

  .all-bicycle-tire-products-dialog__grid {
    gap: 0.5rem;
  }
}

@supports (height: 100dvh) {
  .all-bicycle-tire-products-dialog__panel {
    height: 82dvh;
  }

  @media (max-width: 767px) {
    .all-bicycle-tire-products-dialog__panel {
      height: 80dvh;
      max-height: 80dvh;
    }
  }
}
</style>
