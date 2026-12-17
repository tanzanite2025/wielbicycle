<template>
  <Dialog :open="open" @update:open="requestGenericProductEditorOpenChange">
    <DialogContent
      size="full"
      mobile-height="available"
      data-product-editor-dialog
      class="admin-product-editor-dialog flex h-[94dvh] max-h-[calc(100dvh-1rem)] flex-col gap-0 overflow-hidden p-0 data-[size=full]:w-[95dvw]"
      @open-auto-focus="handleGenericProductEditorOpenAutoFocus"
    >
      <form class="flex min-h-0 min-w-0 flex-1 flex-col" @submit.prevent="emit('submit')">
        <DialogHeader class="shrink-0 border-b px-5 py-4 pr-12">
          <DialogTitle>{{ mode === 'create' ? '新建商品' : '编辑商品' }}</DialogTitle>
        </DialogHeader>

        <div class="grid shrink-0 grid-cols-1 gap-3 border-b px-5 py-3 md:grid-cols-3">
          <AdminFormField label="商品分类" inline :error="errors.product_category_id">
            <Select :model-value="productCategorySelectValue" @update:model-value="emit('product-category-select', String($event))">
              <SelectTrigger class="w-full"><SelectValue placeholder="未设置分类" /></SelectTrigger>
              <SelectContent>
                <SelectItem value="__none__">未设置分类</SelectItem>
                <SelectItem
                  v-for="category in productCategories"
                  :key="category.id"
                  :value="String(category.id)"
                  :disabled="category.is_enabled === false && String(form.product_category_id) !== String(category.id)"
                  :style="{ paddingLeft: `${0.75 + Math.max(0, Number(category.depth || 1) - 1) * 1}rem` }"
                >
                  {{ category.name }}{{ category.is_enabled === false ? '（停用）' : '' }}
                </SelectItem>
              </SelectContent>
            </Select>
          </AdminFormField>
          <AdminFormField label="语言" inline required :error="errors.locale">
            <StorefrontLocaleSelect v-model="form.locale" :language-options="languageOptions" :disabled="mode === 'edit'" :locked="mode === 'edit'" locked-title="商品语言已锁定" />
          </AdminFormField>
          <AdminFormField label="主基准币种" inline required :error="errors.currency">
            <Input v-model="form.currency" class="font-mono uppercase" disabled />
          </AdminFormField>
        </div>

        <ProductEditorStepNavigation
          :steps="genericProductEditorSteps"
          :active-step-id="activeStepId"
          :disabled="submitting"
          @select-step="selectProductEditorStep"
        />

        <div
          ref="scrollContainer"
          class="product-editor-dialog__scroll min-h-0 min-w-0 flex-1 space-y-4 overflow-x-hidden overflow-y-auto overscroll-contain px-5 pb-8 pt-4 [scrollbar-gutter:stable]"
          @wheel.stop
          @touchmove.stop
        >
          <div v-if="Object.keys(errors).length" role="alert" class="rounded-lg border border-destructive/40 p-3 text-sm text-destructive">
            <p v-for="(message, key) in errors" :key="key">{{ message }}</p>
          </div>

          <AdminFormSection v-if="activeStepId === 'product-details'" id="generic-product-basic-information" tabindex="-1" title="商品资料">
            <div class="grid gap-4 lg:grid-cols-4">
              <AdminFormField label="商品名称" required :error="errors.name">
                <Input v-model="form.name" placeholder="请输入商品名称" @input="emit('clear-error', 'name')" />
              </AdminFormField>
              <AdminFormField label="商品品牌">
                <Select :model-value="brandSelectValue" @update:model-value="emit('product-brand-select', String($event))">
                  <SelectTrigger class="w-full"><SelectValue placeholder="未设置品牌" /></SelectTrigger>
                  <SelectContent>
                    <SelectItem value="__none__">未设置品牌</SelectItem>
                    <SelectItem v-for="brand in brands" :key="brand.id" :value="String(brand.id)" :disabled="brand.is_enabled === false && String(form.brand_id) !== String(brand.id)">
                      {{ brand.name }}{{ brand.is_enabled === false ? '（停用）' : '' }}
                    </SelectItem>
                  </SelectContent>
                </Select>
              </AdminFormField>
              <AdminFormField label="型号">
                <Input v-model="form.generic_product_schema.model" placeholder="例如 ABC-100" />
              </AdminFormField>
              <AdminFormField label="Slug" required :error="errors.slug">
                <Input v-model="form.slug" placeholder="例如 crystal-bracelet" @input="emit('clear-error', 'slug')" />
              </AdminFormField>
              <AdminFormField label="简短描述" class="lg:col-span-4">
                <Textarea v-model="form.short_description" class="min-h-20" placeholder="用于列表和摘要展示" />
              </AdminFormField>
              <AdminFormField label="详细描述" class="lg:col-span-4" :error="errors.description">
                <ProductDescriptionEditor v-model="form.description" @update:model-value="emit('clear-error', 'description')" />
              </AdminFormField>
            </div>
          </AdminFormSection>

          <AdminFormSection v-if="activeStepId === 'product-specification'" id="generic-product-schema-facts" title="产品结构化信息" description="普通商品可选填写；用于前台 Product Schema。未知字段可以留空，不影响商品创建。">
            <div class="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
              <AdminFormField label="材料" description-on-demand description="对应 Schema.org material"><Input v-model="form.generic_product_schema.material" placeholder="例如 Aluminum" /></AdminFormField>
              <AdminFormField label="颜色" description-on-demand description="对应 Schema.org color"><Input v-model="form.generic_product_schema.color" placeholder="例如 Black" /></AdminFormField>
              <AdminFormField label="尺寸" description-on-demand description="对应 Schema.org size"><Input v-model="form.generic_product_schema.size" placeholder="例如 700C" /></AdminFormField>
              <AdminFormField label="产品重量（克）" description-on-demand description="产品级净重；SKU 重量仍用于履约和运费"><Input v-model.number="form.generic_product_schema.weight_g" type="number" min="0" step="0.01" placeholder="可留空" /></AdminFormField>
            </div>
          </AdminFormSection>

          <ProductCustomsSection
            v-if="activeStepId === 'customs-information'"
            id="generic-product-customs-information"
            tabindex="-1"
            :form="form"
            :errors="errors"
            :customs-classifications="customsClassifications"
            @customs-classification-select="emit('customs-classification-select', $event)"
            @customs-classification-manual-edit="emit('customs-classification-manual-edit', $event)"
            @clear-error="emit('clear-error', $event)"
          />

          <AdminFormSection v-if="activeStepId === 'sales-variants'" id="generic-product-sales-variants" tabindex="-1" title="SKU 与库存" description="每个 SKU 分别维护编码、价格、成本、重量、线路计费模板和库存。">
            <div class="min-w-0 rounded-lg border">
              <ProductVariantEditor
                :variants="form.variants"
                :default-index="defaultVariantIndex"
                :shipping-templates="shippingTemplates"
                :supplier-cost-visible="supplierCostVisible"
                :supplier-cost-can-edit="supplierCostCanEdit"
                :supplier-cost-loading="supplierCostLoading"
                :supplier-cost-saving="supplierCostSaving"
                :supplier-cost-pending="supplierCostPending"
                :supplier-cost-error="supplierCostError"
                :supplier-cost-last-saved-at="supplierCostLastSavedAt"
                :supplier-cost-drafts="supplierCostDrafts"
                :currency="form.currency"
                class="min-w-0 p-3"
                @add="emit('add-variant')"
                @remove="emit('remove-variant', $event)"
                @set-default="emit('set-default-variant', $event)"
                @set-active="(...args) => emit('set-variant-active', ...args)"
                @retry-supplier-cost="emit('retry-supplier-cost')"
              />
            </div>
            <p v-if="errors.variants" class="mt-2 text-[14px] font-medium text-destructive">{{ errors.variants }}</p>
          </AdminFormSection>

          <ProductMediaSection
            v-if="activeStepId === 'media'"
            id="generic-product-media-section"
            tabindex="-1"
            :media-items="form.media"
            :variants="form.variants"
            :uploading="uploadingMedia"
            :error="errors.media"
            @upload="(...args) => emit('upload-media', ...args)"
            @add-url="emit('add-media-url', $event)"
            @clear-error="emit('clear-error', 'media')"
            @set-primary="emit('set-primary-media', $event)"
            @move="(...args) => emit('move-media', ...args)"
            @remove="emit('remove-media', $event)"
          />

          <ProductPublishingSection
            v-if="activeStepId === 'publishing'"
            id-prefix="generic-product"
            :form="form"
            :after-sales-templates="afterSalesTemplates"
            :packaging-templates="packagingTemplates"
            description="控制普通商品的公开状态、售后资料和前台精选展示。"
            @product-information-template-select="(...args) => emit('product-information-template-select', ...args)"
          />
        </div>

        <DialogFooter class="mx-0 mb-0 shrink-0 border-t px-5 py-4">
          <Button type="button" variant="outline" @click="requestGenericProductEditorOpenChange(false)">取消</Button>
          <Button v-if="activeStepIndex > 0" type="button" variant="outline" :disabled="submitting" @click="moveToPreviousProductEditorStep">上一步</Button>
          <Button v-if="activeStepIndex < genericProductEditorSteps.length - 1" type="button" :disabled="submitting" @click="moveToNextProductEditorStep">下一步</Button>
          <Button type="submit" :disabled="submitting || supplierCostPending || uploadingMedia">
            <LoaderCircle v-if="submitting" class="size-4 animate-spin" />
            {{ supplierCostPending ? '请先处理成本资料' : submitting ? '保存中' : mode === 'create' ? '创建商品' : '保存商品' }}
          </Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { nextTick, ref, toRef } from 'vue'
import { LoaderCircle } from '@lucide/vue'
import AdminFormField from '@/components/admin/AdminFormField.vue'
import AdminFormSection from '@/components/admin/AdminFormSection.vue'
import ProductCustomsSection from '@/components/admin/product/ProductCustomsSection.vue'
import ProductDescriptionEditor from '@/components/admin/product/ProductDescriptionEditor.vue'
import ProductEditorStepNavigation from '@/components/admin/product/ProductEditorStepNavigation.vue'
import ProductMediaSection from '@/components/admin/product/ProductMediaSection.vue'
import ProductPublishingSection from '@/components/admin/product/ProductPublishingSection.vue'
import ProductVariantEditor from '@/components/admin/product/ProductVariantEditor.vue'
import StorefrontLocaleSelect from '@/components/admin/StorefrontLocaleSelect.vue'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Textarea } from '@/components/ui/textarea'
import type { ProductSupplierCostProfitDraft } from '@/composables/product/useProductSupplierCostProfitDraft'
import { useProductEditorStepNavigation } from '@/composables/product/useProductEditorStepNavigation'
import type { ProductFormRecord, ProductMediaType, ShippingTemplateRecord } from '@/modules/product/productEditorTypes'

interface GenericProductEditorBrandRecord {
  id: number | string
  name: string
  is_enabled?: boolean
}

interface GenericProductEditorCategoryRecord {
  id: number | string
  slug: string
  name: string
  depth?: number
  is_enabled?: boolean
}

interface GenericProductEditorInformationTemplateRecord {
  id: number | string
  name: string
  locale?: string
  is_enabled?: boolean
}

interface GenericProductEditorCustomsClassificationRecord {
  id: number
  name: string
  hs_code: string
  cn_code?: string
  country_of_origin?: string
  customs_description?: string
  verified_at?: string | null
  review_due_at?: string | null
  status?: string
}

interface GenericProductEditorLanguageOption {
  value: string
  label: string
}

const genericProductEditorSteps = [
  { id: 'product-details', label: '商品资料', errorKeys: ['name', 'slug', 'product_category_id', 'locale', 'currency', 'description'] },
  { id: 'product-specification', label: '产品信息', errorKeys: ['generic_product_schema'] },
  { id: 'customs-information', label: '清关资料', errorKeys: ['hs_code', 'cn_code', 'country_of_origin', 'customs_description', 'customs_classification_profile_id', 'merchant_product_identifier', 'manufacturer_product_identifier', 'standard_product_identifier'] },
  { id: 'sales-variants', label: 'SKU 与库存', errorKeys: ['variants'] },
  { id: 'media', label: '商品媒体', errorKeys: ['media'] },
  { id: 'publishing', label: '发布设置', errorKeys: ['status', 'after_sales_template_id', 'packaging_template_id', 'featured'] },
]

const props = withDefaults(defineProps<{
  open?: boolean
  mode?: 'create' | 'edit'
  submitting?: boolean
  form: ProductFormRecord
  errors?: Record<string, string>
  brands?: GenericProductEditorBrandRecord[]
  productCategories?: GenericProductEditorCategoryRecord[]
  defaultVariantIndex?: number
  productCategorySelectValue?: string
  brandSelectValue?: string
  shippingTemplates?: ShippingTemplateRecord[]
  afterSalesTemplates?: GenericProductEditorInformationTemplateRecord[]
  packagingTemplates?: GenericProductEditorInformationTemplateRecord[]
  customsClassifications?: GenericProductEditorCustomsClassificationRecord[]
  uploadingMedia?: boolean
  supplierCostVisible?: boolean
  supplierCostCanEdit?: boolean
  supplierCostLoading?: boolean
  supplierCostSaving?: boolean
  supplierCostPending?: boolean
  supplierCostError?: string
  supplierCostLastSavedAt?: string
  supplierCostDrafts?: ProductSupplierCostProfitDraft[]
  languageOptions?: GenericProductEditorLanguageOption[]
}>(), {
  open: false,
  mode: 'create',
  submitting: false,
  errors: () => ({}),
  brands: () => [],
  productCategories: () => [],
  defaultVariantIndex: 0,
  productCategorySelectValue: '__none__',
  brandSelectValue: '__none__',
  shippingTemplates: () => [],
  afterSalesTemplates: () => [],
  packagingTemplates: () => [],
  customsClassifications: () => [],
  uploadingMedia: false,
  supplierCostVisible: false,
  supplierCostCanEdit: false,
  supplierCostLoading: false,
  supplierCostSaving: false,
  supplierCostPending: false,
  supplierCostError: '',
  supplierCostLastSavedAt: '',
  supplierCostDrafts: () => [],
  languageOptions: () => [],
})

const emit = defineEmits<{
  (event: 'update:open', value: boolean): void
  (event: 'submit'): void
  (event: 'clear-error', field: string): void
  (event: 'product-category-select', value: string): void
  (event: 'product-brand-select', value: string): void
  (event: 'product-information-template-select', field: 'after_sales_template_id' | 'packaging_template_id', value: unknown): void
  (event: 'customs-classification-select', value: unknown): void
  (event: 'customs-classification-manual-edit', field: string): void
  (event: 'add-variant'): void
  (event: 'remove-variant', index: number): void
  (event: 'set-default-variant', index: number): void
  (event: 'set-variant-active', index: number, active: boolean): void
  (event: 'upload-media', value: Event, mediaType: ProductMediaType): void
  (event: 'add-media-url', mediaType: ProductMediaType): void
  (event: 'set-primary-media', index: number): void
  (event: 'move-media', index: number, direction: -1 | 1): void
  (event: 'remove-media', index: number): void
  (event: 'retry-supplier-cost'): void
}>()

const scrollContainer = ref<HTMLElement | null>(null)
const {
  activeStepId,
  activeStepIndex,
  selectProductEditorStep,
  moveToPreviousProductEditorStep,
  moveToNextProductEditorStep,
} = useProductEditorStepNavigation({
  steps: genericProductEditorSteps,
  open: toRef(props, 'open'),
  errors: toRef(props, 'errors'),
  scrollContainer,
})

const handleGenericProductEditorOpenAutoFocus = (event: Event): void => {
  event.preventDefault()
  void nextTick(() => requestAnimationFrame(() => scrollContainer.value?.scrollTo({ top: 0, behavior: 'auto' })))
}

const requestGenericProductEditorOpenChange = (open: boolean): void => {
  if (!open && (props.submitting || props.uploadingMedia)) return
  emit('update:open', open)
}
</script>

<style scoped>
.product-editor-dialog__scroll { max-height: 100%; }
</style>
