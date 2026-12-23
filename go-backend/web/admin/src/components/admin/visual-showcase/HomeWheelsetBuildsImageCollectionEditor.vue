<template>
  <div class="space-y-4">
    <AdminPageHeader :title="t('homeWheelsetBuildsImageCollectionAdmin.pageTitle')">
      <template #actions>
        <Button size="sm" variant="outline" :disabled="busy" @click="loadCollection">
          <RefreshCw class="size-4" />{{ t('common.refresh') }}
        </Button>
        <Button v-if="canEdit" size="sm" :disabled="!readyToEdit" @click="saveCollection">
          <Save class="size-4" />{{ saving ? t('common.saving') : t('homeWheelsetBuildsImageCollectionAdmin.save') }}
        </Button>
      </template>
    </AdminPageHeader>
    <Card>
      <CardHeader>
        <div class="flex flex-wrap items-center justify-between gap-3">
          <CardTitle>{{ t('homeWheelsetBuildsImageCollectionAdmin.collectionTitle') }}</CardTitle>
          <Button v-if="canEdit" size="sm" :disabled="!readyToEdit || images.length >= maximumImages" @click="selectImageFile(null)">
            <ImagePlus class="size-4" />{{ t('homeWheelsetBuildsImageCollectionAdmin.addImage') }}
          </Button>
        </div>
        <CardDescription>{{ t('homeWheelsetBuildsImageCollectionAdmin.uploadRequirements', {
          dimension: HOME_WHEELSET_BUILDS_SHOWCASE_IMAGE_DIMENSION, maxFileSize: formatBytes(UPLOAD_SPECS[uploadSpec].maxFileSizeBytes),
        }) }}</CardDescription>
        <input ref="filePicker" class="hidden" type="file" :accept="uploadSpecAccept(uploadSpec)" @change="uploadSelectedImage" />
      </CardHeader>
      <CardContent class="space-y-3">
        <p v-if="loading" role="status">{{ t('homeWheelsetBuildsImageCollectionAdmin.loading') }}</p>
        <p v-else-if="loadError" role="alert" class="text-destructive">{{ loadError }}</p>
        <template v-else>
          <p v-if="uploading" role="status">{{ t('homeWheelsetBuildsImageCollectionAdmin.uploading') }}</p>
          <p v-if="!images.length" class="rounded-xl border border-dashed p-8 text-center text-muted-foreground">
            {{ t('homeWheelsetBuildsImageCollectionAdmin.empty') }}
          </p>
          <template v-else>
            <p class="text-sm text-muted-foreground">{{ t('homeWheelsetBuildsImageCollectionAdmin.itemCount', { count: images.length, maximum: maximumImages }) }}</p>
            <div class="grid gap-3 md:grid-cols-2 xl:grid-cols-3">
              <article v-for="(image, index) in images" :key="image.editorKey" class="overflow-hidden rounded-xl border">
                <img :src="image.image_url" :alt="t('homeWheelsetBuildsImageCollectionAdmin.imageAlt', { position: index + 1 })" class="aspect-square w-full bg-muted object-contain" />
                <div class="flex flex-wrap items-center gap-2 p-3">
                  <span class="mr-auto">#{{ index + 1 }}</span>
                  <template v-if="canEdit">
                    <Button size="sm" variant="outline" :disabled="!readyToEdit" @click="selectImageFile(index)">{{ t('homeWheelsetBuildsImageCollectionAdmin.uploadImage') }}</Button>
                    <Button size="icon" variant="ghost" :disabled="!readyToEdit || index === 0" :aria-label="t('homeWheelsetBuildsImageCollectionAdmin.moveUp')" @click="moveImage(index, -1)"><ChevronUp class="size-4" /></Button>
                    <Button size="icon" variant="ghost" :disabled="!readyToEdit || index === images.length - 1" :aria-label="t('homeWheelsetBuildsImageCollectionAdmin.moveDown')" @click="moveImage(index, 1)"><ChevronDown class="size-4" /></Button>
                    <Button size="icon" variant="ghost" :disabled="!readyToEdit" :aria-label="t('homeWheelsetBuildsImageCollectionAdmin.removeImage')" @click="images.splice(index, 1)"><Trash2 class="size-4 text-destructive" /></Button>
                  </template>
                  <label class="flex w-full items-center gap-2 text-sm">
                    <input v-model="image.is_published" type="checkbox" :disabled="!readyToEdit" />{{ t('homeWheelsetBuildsImageCollectionAdmin.publishImage') }}
                  </label>
                </div>
              </article>
            </div>
          </template>
        </template>
      </CardContent>
    </Card>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { toast } from 'vue-sonner'
import { ChevronDown, ChevronUp, ImagePlus, RefreshCw, Save, Trash2 } from '@lucide/vue'
import AdminPageHeader from '@/components/admin/AdminPageHeader.vue'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { useAdminI18n } from '@/i18n'
import { useAuthStore } from '@/stores/auth'
import { formatBytes, UPLOAD_SPECS, uploadSpecAccept, validateUploadFile } from '@/lib/uploadSpecs'
import visualShowcaseApi from '@/api/visualShowcase'
import type { VisualShowcaseAdministrationResponse, VisualShowcaseImagePlacement } from '@/modules/visual-showcase/visualShowcaseTypes'
import {
  HOME_WHEELSET_BUILDS_SHOWCASE_COLLECTION_KEY as collectionKey,
  HOME_WHEELSET_BUILDS_SHOWCASE_IMAGE_DIMENSION,
  HOME_WHEELSET_BUILDS_SHOWCASE_MAXIMUM_ITEM_COUNT as maximumImages,
  HOME_WHEELSET_BUILDS_SHOWCASE_UPLOAD_SPEC_CODE as uploadSpec,
  HOME_WHEELSET_BUILDS_SHOWCASE_STORAGE_LOCALE as storageLocale,
} from '@/modules/visual-showcase/homeWheelsetBuildsShowcaseDefinition'

interface EditableWheelsetBuildImage extends Omit<VisualShowcaseImagePlacement, 'desktop_order'> {
  editorKey: number
}

const { t } = useAdminI18n()
const authStore = useAuthStore()
const images = ref<EditableWheelsetBuildImage[]>([])
const filePicker = ref<HTMLInputElement | null>(null)
const selectedImageIndex = ref<number | null>(null)
const loadError = ref('')
const loading = ref(true)
const uploading = ref(false)
const saving = ref(false)
const busy = computed(() => loading.value || uploading.value || saving.value)
const canEdit = computed(() => authStore.hasPermission('content:edit'))
const readyToEdit = computed(() => canEdit.value && !loadError.value && !busy.value)
let nextEditorKey = 0

function applySavedCollection(response: VisualShowcaseAdministrationResponse) {
  if (response.showcase_key !== collectionKey || response.locale !== storageLocale) throw new Error('Unexpected wheelset build collection')
  images.value = [...response.items].sort((a, b) => Number(a.desktop_order) - Number(b.desktop_order)).map(item => ({
    editorKey: ++nextEditorKey,
    image_url: item.image_url || '', thumbnail_url: item.thumbnail_url || item.image_url || '', storage_key: item.storage_key || '',
    width: Number(item.width), height: Number(item.height), is_published: item.is_published !== false,
  }))
}

async function loadCollection() {
  loading.value = true
  loadError.value = ''
  try {
    applySavedCollection(await visualShowcaseApi.getItems(collectionKey, storageLocale))
  } catch {
    loadError.value = t('homeWheelsetBuildsImageCollectionAdmin.errors.loadFailed')
  } finally {
    loading.value = false
  }
}

function moveImage(index: number, offset: -1 | 1) {
  const [image] = images.value.splice(index, 1)
  images.value.splice(index + offset, 0, image)
}

function selectImageFile(index: number | null) {
  selectedImageIndex.value = index
  filePicker.value?.click()
}

async function uploadSelectedImage() {
  const input = filePicker.value
  const file = input?.files?.[0]
  if (!file || !input || !readyToEdit.value) return
  input.value = ''
  const index = selectedImageIndex.value
  if (index === null && images.value.length >= maximumImages) return
  uploading.value = true
  try {
    const validation = await validateUploadFile(file, uploadSpec)
    if (!validation.ok) {
      toast.error(t('homeWheelsetBuildsImageCollectionAdmin.validation.invalidImage'))
      return
    }
    const upload = await visualShowcaseApi.uploadImage(collectionKey, storageLocale, file)
    const image: EditableWheelsetBuildImage = {
      editorKey: ++nextEditorKey, image_url: upload.image_url, thumbnail_url: upload.thumbnail_url || upload.image_url,
      storage_key: upload.storage_key, width: upload.width, height: upload.height,
      is_published: index === null || images.value[index].is_published,
    }
    const position = index ?? images.value.length
    images.value.splice(position, index === null ? 0 : 1, image)
    toast.success(t('homeWheelsetBuildsImageCollectionAdmin.uploaded', { position: position + 1 }))
  } catch {
    toast.error(t('homeWheelsetBuildsImageCollectionAdmin.errors.uploadFailed'))
  } finally {
    uploading.value = false
  }
}

async function saveCollection() {
  if (!readyToEdit.value) return
  saving.value = true
  try {
    const placements = images.value.map(({ editorKey, ...image }, index) => ({ ...image, desktop_order: index + 1 }))
    applySavedCollection(await visualShowcaseApi.replaceWheelsetBuildImages(placements))
    toast.success(t('homeWheelsetBuildsImageCollectionAdmin.saved'))
  } catch {
    toast.error(t('homeWheelsetBuildsImageCollectionAdmin.errors.saveFailed'))
  } finally {
    saving.value = false
  }
}

onMounted(loadCollection)
</script>
