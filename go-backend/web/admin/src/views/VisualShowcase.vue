<template>
  <div class="space-y-4">
    <AdminPageHeader
      :title="t('nav.image-display-home-visual-showcase')"
      :description="t('visualShowcase.description', { count: HOME_HERO_VISUAL_SHOWCASE_MAXIMUM_ITEM_COUNT })"
    >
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
          :disabled="busy || loading"
          @click="save"
        >
          <LoaderCircle v-if="saving" class="size-3.5 animate-spin" />
          <Save v-else class="size-3.5" />
          {{ saving ? t('common.saving') : t('visualShowcase.saveAll') }}
        </Button>
      </template>
    </AdminPageHeader>

    <div class="grid gap-4 md:grid-cols-[minmax(0,1.6fr)_minmax(0,1fr)] md:items-stretch">
      <AdminStorefrontLanguageDisplayCard
        :model-value="contentLocale"
        :language-options="languageOptions"
        :disabled="loading || busy || uploadingIndex !== null"
        :loading="loading || busy"
        :aria-label="t('visualShowcase.contentLanguage')"
        @update:model-value="contentLocale = $event"
      />
      <Card>
        <CardContent class="flex h-full items-center">
          <div class="rounded-xl border border-dashed border-emerald-500/30 bg-emerald-500/5 px-3 py-2.5">
            <p class="text-[14px] font-black uppercase tracking-wider text-emerald-700 dark:text-emerald-300">
              {{ t('visualShowcase.retentionTitle') }}
            </p>
            <p class="mt-1 text-[14px] leading-relaxed text-muted-foreground">
              {{ t('visualShowcase.retentionDescription') }}
            </p>
          </div>
        </CardContent>
      </Card>
    </div>

    <Card class="overflow-hidden">
      <CardHeader class="border-b">
        <CardTitle>{{ t('visualShowcase.imageCount', { count: HOME_HERO_VISUAL_SHOWCASE_MAXIMUM_ITEM_COUNT }) }}</CardTitle>
        <CardDescription>
          {{ t('visualShowcase.editorDescription') }}
        </CardDescription>
      </CardHeader>
      <CardContent class="space-y-3 p-3 sm:p-4">
        <div class="rounded-xl border border-dashed border-border bg-muted/30 px-3 py-2">
          <p class="text-[14px] font-black uppercase tracking-wider text-muted-foreground/70">
            {{ t('visualShowcase.uploadRequirementsTitle') }}
          </p>
          <p class="mt-1 text-[14px] leading-4 text-muted-foreground">
            {{ t('visualShowcase.uploadRequirements', {
              width: HOME_HERO_VISUAL_SHOWCASE_IMAGE_WIDTH,
              height: HOME_HERO_VISUAL_SHOWCASE_IMAGE_HEIGHT,
              maxFileSize: formatBytes(UPLOAD_SPECS.visual_showcase_home_hero.maxFileSizeBytes),
            }) }}
          </p>
        </div>
        <div v-if="loading" class="flex min-h-64 items-center justify-center text-[14px] font-bold text-muted-foreground">
          {{ t('visualShowcase.loading') }}
        </div>
        <div v-else class="space-y-3">
          <VisualShowcaseItemEditorRow
            v-for="(item, index) in items"
            :key="item.client_id"
            :item="item"
            :index="index"
            :can-edit="canEdit"
            :uploading="uploadingIndex === index"
            :saving="savingIndex === index"
            :busy="busy"
            @update:item="updateItem(index, $event)"
            @upload-image="uploadImage"
            @save-card-configuration="saveSingleVisualShowcaseCardConfiguration(index)"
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
import { LoaderCircle, RefreshCw, Save } from '@lucide/vue'
import AdminPageHeader from '@/components/admin/AdminPageHeader.vue'
import AdminStorefrontLanguageDisplayCard from '@/components/admin/AdminStorefrontLanguageDisplayCard.vue'
import VisualShowcaseItemEditorRow from '@/components/admin/visual-showcase/VisualShowcaseItemEditorRow.vue'
import {
  applyVisualShowcaseUploadToFormState,
  visualShowcaseHomeHeroAdministrationRowsFromApiItems,
  visualShowcaseHomeHeroAdministrationSavePayloadFromFormRow,
  visualShowcaseHomeHeroAdministrationValidationMessage,
} from '@/modules/visual-showcase/visualShowcaseFormState'
import type {
  VisualShowcaseAdministrationItemFormState,
  VisualShowcaseAdministrationUploadRequest,
} from '@/modules/visual-showcase/visualShowcaseTypes'
import {
  HOME_HERO_VISUAL_SHOWCASE_IMAGE_HEIGHT,
  HOME_HERO_VISUAL_SHOWCASE_IMAGE_WIDTH,
  HOME_HERO_VISUAL_SHOWCASE_KEY,
  HOME_HERO_VISUAL_SHOWCASE_MAXIMUM_ITEM_COUNT,
} from '@/modules/visual-showcase/visualShowcaseTypes'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { useAuthStore } from '@/stores/auth'
import { useAdminI18n } from '@/i18n'
import { buildLocalizedStorefrontLanguageOptions, STOREFRONT_SUPPORTED_LANGUAGES } from '@/lib/languages'
import { formatBytes, UPLOAD_SPECS } from '@/lib/uploadSpecs'
import visualShowcaseApi from '@/api/visualShowcase'

const { locale: adminLocale, t } = useAdminI18n()
const authStore = useAuthStore()
const languageOptions = computed(() => buildLocalizedStorefrontLanguageOptions(STOREFRONT_SUPPORTED_LANGUAGES, adminLocale.value))
const contentLocale = ref('en')
const items = ref<VisualShowcaseAdministrationItemFormState[]>(
  visualShowcaseHomeHeroAdministrationRowsFromApiItems([], contentLocale.value),
)
const loading = ref(false)
const saving = ref(false)
const savingIndex = ref<number | null>(null)
const uploadingIndex = ref<number | null>(null)

const canEdit = computed(() => authStore.hasPermission('content:edit'))
const busy = computed(() => saving.value || savingIndex.value !== null)

const visualShowcaseRequestErrorMessage = (error: unknown, fallback: string): string => {
  const response = isAxiosError<{ error?: string }>(error) ? error.response : undefined
  if (response?.status === 403) return t('visualShowcase.errors.forbidden')
  if (response?.status === 503) return t('visualShowcase.errors.serviceUnavailable')
  if (response?.data?.error === 'visual showcase item image is not a visual showcase upload') {
    return t('visualShowcase.errors.imageUnavailable')
  }
  return fallback
}

const updateItem = (index: number, item: VisualShowcaseAdministrationItemFormState): void => {
  items.value = items.value.map((current, itemIndex) => itemIndex === index ? item : current)
}

const loadItems = async (): Promise<void> => {
  const requestedLocale = contentLocale.value
  loading.value = true
  try {
    const response = await visualShowcaseApi.getItems(HOME_HERO_VISUAL_SHOWCASE_KEY, requestedLocale)
    items.value = visualShowcaseHomeHeroAdministrationRowsFromApiItems(response.items, requestedLocale)
  } catch (error) {
    console.error('Failed to load visual showcase:', error)
    toast.error(visualShowcaseRequestErrorMessage(error, t('visualShowcase.errors.loadFailed')))
    items.value = visualShowcaseHomeHeroAdministrationRowsFromApiItems([], requestedLocale)
  } finally {
    loading.value = false
  }
}

const uploadImage = async ({ index, file }: VisualShowcaseAdministrationUploadRequest): Promise<void> => {
  if (!canEdit.value || busy.value || uploadingIndex.value !== null) return

  const requestedLocale = contentLocale.value
  uploadingIndex.value = index
  try {
    const upload = await visualShowcaseApi.uploadImage(HOME_HERO_VISUAL_SHOWCASE_KEY, requestedLocale, file)
    const current = items.value[index]
    if (current && contentLocale.value === requestedLocale) {
      updateItem(index, applyVisualShowcaseUploadToFormState(current, upload, requestedLocale))
      toast.success(t('visualShowcase.uploaded', { position: index + 1 }))
    }
  } catch (error) {
    console.error('Failed to upload visual showcase image:', error)
    toast.error(visualShowcaseRequestErrorMessage(error, t('visualShowcase.errors.uploadFailed')))
  } finally {
    uploadingIndex.value = null
  }
}

const save = async (): Promise<void> => {
  if (!canEdit.value || busy.value) return

  const validationMessage = visualShowcaseHomeHeroAdministrationValidationMessage(items.value)
  if (validationMessage) {
    toast.error(validationMessage)
    return
  }

  saving.value = true
  try {
    const response = await visualShowcaseApi.replaceItems(
      HOME_HERO_VISUAL_SHOWCASE_KEY,
      contentLocale.value,
      items.value
        .filter((item) => item.image_url.trim() || item.storage_key.trim())
        .map((item) => visualShowcaseHomeHeroAdministrationSavePayloadFromFormRow(item, item.desktop_order - 1)),
    )
    const savedItems = visualShowcaseHomeHeroAdministrationRowsFromApiItems(response.items, contentLocale.value)
    items.value = savedItems
    toast.success(t('visualShowcase.saved'))
  } catch (error) {
    console.error('Failed to save visual showcase:', error)
    toast.error(visualShowcaseRequestErrorMessage(error, t('visualShowcase.errors.saveFailed')))
  } finally {
    saving.value = false
  }
}

const saveSingleVisualShowcaseCardConfiguration = async (index: number): Promise<void> => {
  if (!canEdit.value || saving.value || savingIndex.value !== null) return

  const item = items.value[index]
  if (!item) return

  if (!item.image_url.trim() || !item.storage_key.trim()) {
    toast.error(t('visualShowcase.validation.imageRequired', { position: index + 1 }))
    return
  }

  const validationMessage = visualShowcaseHomeHeroAdministrationValidationMessage([item])
  if (validationMessage) {
    toast.error(validationMessage)
    return
  }

  savingIndex.value = index
  try {
    const response = await visualShowcaseApi.saveSingleVisualShowcaseItem(
      HOME_HERO_VISUAL_SHOWCASE_KEY,
      contentLocale.value,
      index + 1,
      visualShowcaseHomeHeroAdministrationSavePayloadFromFormRow(item, index),
    )
    const savedItems = visualShowcaseHomeHeroAdministrationRowsFromApiItems(response.items, contentLocale.value)
    items.value = items.value.map((currentItem, itemIndex) => (
      itemIndex === index ? savedItems[itemIndex] || currentItem : currentItem
    ))
    toast.success(t('visualShowcase.cardSaved', { position: index + 1 }))
  } catch (error) {
    console.error('Failed to save visual showcase item:', error)
    toast.error(visualShowcaseRequestErrorMessage(error, t('visualShowcase.errors.cardSaveFailed', { position: index + 1 })))
  } finally {
    savingIndex.value = null
  }
}

watch(contentLocale, () => {
  if (!loading.value && !busy.value) void loadItems()
})

onMounted(() => {
  void loadItems()
})
</script>
