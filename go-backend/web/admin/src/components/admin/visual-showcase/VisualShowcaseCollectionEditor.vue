<template>
  <div class="space-y-4">
    <AdminPageHeader :title="props.title" :description="props.description">
      <template #actions>
        <Button
          variant="outline"
          size="sm"
          :disabled="loading || busy"
          @click="loadItems"
        >
          <LoaderCircle v-if="loading" class="size-3.5 animate-spin" />
          <RefreshCw v-else class="size-3.5" />
          {{ t('common.refresh') }}
        </Button>
        <Button
          v-if="canEdit"
          size="sm"
          :disabled="loading || busy"
          @click="saveItems"
        >
          <LoaderCircle v-if="saving" class="size-3.5 animate-spin" />
          <Save v-else class="size-3.5" />
          {{ saving ? t('common.saving') : t('visualShowcaseCollectionAdmin.saveAll') }}
        </Button>
      </template>
    </AdminPageHeader>

    <div class="grid gap-4 md:grid-cols-[minmax(0,1.4fr)_minmax(0,1fr)] md:items-stretch">
      <AdminStorefrontLanguageDisplayCard
        :model-value="contentLocale"
        :language-options="languageOptions"
        :disabled="loading || busy"
        :loading="loading || busy"
        :aria-label="t('visualShowcaseCollectionAdmin.contentLanguage')"
        @update:model-value="contentLocale = $event"
      />
      <Card>
        <CardContent class="flex h-full items-center">
          <div class="rounded-xl border border-dashed border-emerald-500/30 bg-emerald-500/5 px-3 py-2.5">
            <p class="text-sm font-bold text-emerald-700 dark:text-emerald-300">
              {{ t('visualShowcaseCollectionAdmin.retentionTitle') }}
            </p>
            <p class="mt-1 text-sm leading-relaxed text-muted-foreground">
              {{ t('visualShowcaseCollectionAdmin.retentionDescription') }}
            </p>
          </div>
        </CardContent>
      </Card>
    </div>

    <Card class="overflow-hidden">
      <CardHeader class="border-b">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <div class="space-y-1">
            <CardTitle>{{ t('visualShowcaseCollectionAdmin.collectionTitle') }}</CardTitle>
            <CardDescription>
              {{ t('visualShowcaseCollectionAdmin.itemCount', { count: items.length, maximum: props.maximumItemCount }) }}
            </CardDescription>
          </div>
          <Button
            v-if="canEdit"
            type="button"
            variant="outline"
            size="sm"
            :disabled="loading || busy || items.length >= props.maximumItemCount"
            @click="addItem"
          >
            <Plus class="size-3.5" />
            {{ t('visualShowcaseCollectionAdmin.addItem') }}
          </Button>
        </div>
      </CardHeader>
      <CardContent class="space-y-3 p-3 sm:p-4">
        <div class="rounded-xl border border-dashed border-border bg-muted/30 px-3 py-2">
          <p class="text-sm font-bold text-muted-foreground/80">
            {{ t('visualShowcaseCollectionAdmin.uploadRequirementsTitle') }}
          </p>
          <p class="mt-1 text-sm leading-relaxed text-muted-foreground">
            {{ t('visualShowcaseCollectionAdmin.uploadRequirements', {
              ratio: `${props.imageAspectRatioWidth}:${props.imageAspectRatioHeight}`,
              width: props.recommendedImageWidth,
              height: props.recommendedImageHeight,
              maxFileSize: formatBytes(UPLOAD_SPECS[props.uploadSpecCode].maxFileSizeBytes),
            }) }}
          </p>
        </div>

        <div v-if="loading" class="flex min-h-56 items-center justify-center text-sm font-semibold text-muted-foreground">
          {{ t('visualShowcaseCollectionAdmin.loading') }}
        </div>
        <div v-else-if="!items.length" class="flex min-h-48 flex-col items-center justify-center gap-3 rounded-xl border border-dashed border-border text-center text-sm text-muted-foreground">
          <p>{{ t('visualShowcaseCollectionAdmin.empty') }}</p>
          <Button
            v-if="canEdit"
            type="button"
            variant="outline"
            size="sm"
            @click="addItem"
          >
            <Plus class="size-3.5" />
            {{ t('visualShowcaseCollectionAdmin.addItem') }}
          </Button>
        </div>
        <div v-else class="space-y-3">
          <VisualShowcaseCollectionItemEditorRow
            v-for="(item, index) in items"
            :key="item.client_id"
            :item="item"
            :index="index"
            :can-edit="canEdit"
            :busy="busy"
            :uploading="uploadingIndex === index"
            :is-first="index === 0"
            :is-last="index === items.length - 1"
            :image-aspect-ratio="`${props.imageAspectRatioWidth} / ${props.imageAspectRatioHeight}`"
            :upload-spec-code="props.uploadSpecCode"
            @update:item="updateItem(index, $event)"
            @upload-image="uploadImage"
            @move-item="moveItem"
            @remove-item="removeItem"
          />
        </div>
      </CardContent>
    </Card>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { isAxiosError } from 'axios'
import { toast } from 'vue-sonner'
import { LoaderCircle, Plus, RefreshCw, Save } from '@lucide/vue'
import AdminPageHeader from '@/components/admin/AdminPageHeader.vue'
import AdminStorefrontLanguageDisplayCard from '@/components/admin/AdminStorefrontLanguageDisplayCard.vue'
import VisualShowcaseCollectionItemEditorRow from '@/components/admin/visual-showcase/VisualShowcaseCollectionItemEditorRow.vue'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { useAuthStore } from '@/stores/auth'
import { useAdminI18n } from '@/i18n'
import { buildLocalizedStorefrontLanguageOptions, STOREFRONT_SUPPORTED_LANGUAGES } from '@/lib/languages'
import {
  formatBytes,
  UPLOAD_SPECS,
  type UploadSpecCode,
} from '@/lib/uploadSpecs'
import visualShowcaseApi from '@/api/visualShowcase'
import {
  applyVisualShowcaseUploadToFormState,
  visualShowcaseAdministrationSavePayloadFromFormRow,
} from '@/modules/visual-showcase/visualShowcaseFormState'
import type {
  VisualShowcaseAdministrationItemApiRecord,
  VisualShowcaseAdministrationItemFormState,
} from '@/modules/visual-showcase/visualShowcaseTypes'

const props = defineProps<{
  collectionKey: string
  title: string
  description: string
  maximumItemCount: number
  uploadSpecCode: UploadSpecCode
  recommendedImageWidth: number
  recommendedImageHeight: number
  imageAspectRatioWidth: number
  imageAspectRatioHeight: number
}>()

const { locale: adminLocale, t } = useAdminI18n()
const authStore = useAuthStore()
const languageOptions = computed(() => buildLocalizedStorefrontLanguageOptions(STOREFRONT_SUPPORTED_LANGUAGES, adminLocale.value))
const contentLocale = ref('en')
const items = ref<VisualShowcaseAdministrationItemFormState[]>([])
const loading = ref(false)
const saving = ref(false)
const uploadingIndex = ref<number | null>(null)

const canEdit = computed(() => authStore.hasPermission('content:edit'))
const busy = computed(() => saving.value || uploadingIndex.value !== null)

const positiveInteger = (value: unknown, fallback: number): number => {
  const parsed = Number(value)
  return Number.isFinite(parsed) && parsed > 0 ? Math.trunc(parsed) : fallback
}

const itemFormStateFromApiRecord = (
  source: VisualShowcaseAdministrationItemApiRecord,
  index: number,
): VisualShowcaseAdministrationItemFormState => {
  const imageURL = String(source.image_url || source.thumbnail_url || '').trim()
  return {
    client_id: source.id ? `visual-showcase-collection-item-${source.id}` : `visual-showcase-collection-item-${index + 1}`,
    id: positiveInteger(source.id, 0) || undefined,
    image_url: imageURL,
    thumbnail_url: String(source.thumbnail_url || source.image_url || '').trim(),
    storage_key: String(source.storage_key || '').trim(),
    title: String(source.title || '').trim(),
    caption: String(source.caption || '').trim(),
    alt_text: String(source.alt_text || '').trim(),
    desktop_order: positiveInteger(source.desktop_order, index + 1),
    mobile_pair_index: index,
    target_url: '',
    target_label: '',
    layout_variant: 'standard',
    is_published: source.is_published !== false,
    width: positiveInteger(source.width, props.recommendedImageWidth),
    height: positiveInteger(source.height, props.recommendedImageHeight),
  }
}

const createEmptyItemFormState = (index: number): VisualShowcaseAdministrationItemFormState => ({
  client_id: `new-visual-showcase-collection-item-${Date.now()}-${index + 1}`,
  image_url: '',
  thumbnail_url: '',
  storage_key: '',
  title: '',
  caption: '',
  alt_text: '',
  desktop_order: index + 1,
  mobile_pair_index: index,
  target_url: '',
  target_label: '',
  layout_variant: 'standard',
  is_published: true,
  width: props.recommendedImageWidth,
  height: props.recommendedImageHeight,
})

const visualShowcaseRequestErrorMessage = (error: unknown, fallback: string): string => {
  const response = isAxiosError<{ error?: string }>(error) ? error.response : undefined
  if (response?.status === 403) return t('visualShowcaseCollectionAdmin.errors.forbidden')
  if (response?.status === 404) return t('visualShowcaseCollectionAdmin.errors.collectionUnavailable')
  if (response?.status === 503) return t('visualShowcaseCollectionAdmin.errors.serviceUnavailable')
  if (response?.data?.error === 'visual showcase item image is not a visual showcase upload') {
    return t('visualShowcaseCollectionAdmin.errors.imageUnavailable')
  }
  return fallback
}

const loadItems = async (): Promise<void> => {
  const requestedLocale = contentLocale.value
  loading.value = true
  try {
    const response = await visualShowcaseApi.getItems(props.collectionKey, requestedLocale)
    if (response.showcase_key !== props.collectionKey || response.locale !== requestedLocale) {
      throw new Error('Visual showcase response does not match the requested collection and language')
    }
    items.value = response.items
      .map((item, index) => itemFormStateFromApiRecord(item, index))
      .sort((left, right) => left.desktop_order - right.desktop_order)
  } catch (error) {
    console.error('Failed to load visual showcase collection:', error)
    toast.error(visualShowcaseRequestErrorMessage(error, t('visualShowcaseCollectionAdmin.errors.loadFailed')))
    items.value = []
  } finally {
    loading.value = false
  }
}

const updateItem = (index: number, item: VisualShowcaseAdministrationItemFormState): void => {
  items.value = items.value.map((current, currentIndex) => currentIndex === index ? item : current)
}

const moveItem = ({ index, offset }: { index: number; offset: -1 | 1 }): void => {
  const targetIndex = index + offset
  if (index < 0 || targetIndex < 0 || targetIndex >= items.value.length) return
  const reorderedItems = [...items.value]
  const [item] = reorderedItems.splice(index, 1)
  reorderedItems.splice(targetIndex, 0, item)
  items.value = reorderedItems.map((current, currentIndex) => ({
    ...current,
    desktop_order: currentIndex + 1,
    mobile_pair_index: currentIndex,
  }))
}

const removeItem = (index: number): void => {
  items.value = items.value
    .filter((_, currentIndex) => currentIndex !== index)
    .map((item, currentIndex) => ({
      ...item,
      desktop_order: currentIndex + 1,
      mobile_pair_index: currentIndex,
    }))
}

const addItem = (): void => {
  if (!canEdit.value || busy.value || items.value.length >= props.maximumItemCount) return
  items.value = [...items.value, createEmptyItemFormState(items.value.length)]
}

const uploadImage = async ({ index, file }: { index: number; file: File }): Promise<void> => {
  if (!canEdit.value || busy.value || uploadingIndex.value !== null || !items.value[index]) return

  const requestedLocale = contentLocale.value
  const requestedClientId = items.value[index].client_id
  uploadingIndex.value = index
  try {
    const upload = await visualShowcaseApi.uploadImage(props.collectionKey, requestedLocale, file)
    const currentItem = items.value[index]
    if (currentItem?.client_id === requestedClientId && contentLocale.value === requestedLocale) {
      updateItem(index, applyVisualShowcaseUploadToFormState(currentItem, upload, requestedLocale))
      toast.success(t('visualShowcaseCollectionAdmin.uploaded', { position: index + 1 }))
    }
  } catch (error) {
    console.error('Failed to upload visual showcase collection image:', error)
    toast.error(visualShowcaseRequestErrorMessage(error, t('visualShowcaseCollectionAdmin.errors.uploadFailed')))
  } finally {
    uploadingIndex.value = null
  }
}

const itemValidationMessage = (item: VisualShowcaseAdministrationItemFormState, index: number): string => {
  const position = index + 1
  if (!item.image_url.trim() || !item.storage_key.trim()) {
    return t('visualShowcaseCollectionAdmin.validation.imageRequired', { position })
  }
  if (!item.title.trim()) return t('visualShowcaseCollectionAdmin.validation.titleRequired', { position })
  if (!item.alt_text.trim()) return t('visualShowcaseCollectionAdmin.validation.altTextRequired', { position })
  if (
    item.width <= 0
    || item.height <= 0
    || item.width * props.imageAspectRatioHeight !== item.height * props.imageAspectRatioWidth
  ) {
    return t('visualShowcaseCollectionAdmin.validation.imageAspectRatio', {
      position,
      ratio: `${props.imageAspectRatioWidth}:${props.imageAspectRatioHeight}`,
    })
  }
  return ''
}

const saveItems = async (): Promise<void> => {
  if (!canEdit.value || busy.value) return

  const configuredItems = items.value.filter((item) => (
    item.image_url.trim()
    || item.storage_key.trim()
    || item.title.trim()
    || item.caption.trim()
    || item.alt_text.trim()
  ))
  if (configuredItems.length > props.maximumItemCount) {
    toast.error(t('visualShowcaseCollectionAdmin.validation.itemLimit', { count: props.maximumItemCount }))
    return
  }

  for (const [index, item] of configuredItems.entries()) {
    const validationMessage = itemValidationMessage(item, index)
    if (validationMessage) {
      toast.error(validationMessage)
      return
    }
  }

  saving.value = true
  try {
    const response = await visualShowcaseApi.replaceItems(
      props.collectionKey,
      contentLocale.value,
      configuredItems.map((item, index) => ({
        ...visualShowcaseAdministrationSavePayloadFromFormRow(
          { ...item, desktop_order: index + 1 },
          index,
          props.recommendedImageWidth,
          props.recommendedImageHeight,
        ),
        desktop_order: index + 1,
        mobile_pair_index: index,
        target_url: '',
        target_label: '',
        layout_variant: 'standard',
      })),
    )
    if (response.showcase_key !== props.collectionKey || response.locale !== contentLocale.value) {
      throw new Error('Visual showcase save response does not match the requested collection and language')
    }
    items.value = response.items
      .map((item, index) => itemFormStateFromApiRecord(item, index))
      .sort((left, right) => left.desktop_order - right.desktop_order)
    toast.success(t('visualShowcaseCollectionAdmin.saved'))
  } catch (error) {
    console.error('Failed to save visual showcase collection:', error)
    toast.error(visualShowcaseRequestErrorMessage(error, t('visualShowcaseCollectionAdmin.errors.saveFailed')))
  } finally {
    saving.value = false
  }
}

watch(contentLocale, () => {
  if (!loading.value && !busy.value) void loadItems()
})

onMounted(() => {
  void loadItems()
})
</script>

