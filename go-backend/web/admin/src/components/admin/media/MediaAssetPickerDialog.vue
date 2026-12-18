<template>
  <Dialog :open="open" @update:open="emit('update:open', $event)">
    <DialogContent size="xl" mobile-height="available" class="grid-rows-[auto_minmax(0,1fr)] gap-0 p-0" @open-auto-focus.prevent>
      <DialogHeader class="border-b px-5 py-4 pr-12">
        <DialogTitle>{{ t('mediaAssetPicker.title', { type: dialogMediaTypeLabel }) }}</DialogTitle>
        <DialogDescription>{{ t('mediaAssetPicker.description', { type: dialogMediaTypeLabel }) }}</DialogDescription>
      </DialogHeader>

      <div
        class="relative flex min-h-0 min-w-0 flex-col overflow-y-auto sm:min-h-[min(30rem,50dvh)] sm:max-h-[74dvh]"
        @dragenter.prevent="handlePickerDragEnter"
        @dragover.prevent
        @dragleave.prevent="handlePickerDragLeave"
        @drop.prevent="handlePickerDrop"
      >
        <div class="flex shrink-0 flex-wrap items-center gap-3 border-b px-4 py-3">
          <div class="relative min-w-0 flex-[1_1_10rem]">
            <Search class="pointer-events-none absolute left-3 top-1/2 size-3.5 -translate-y-1/2 text-muted-foreground" />
            <Input v-model="filters.search" class="pl-8" :placeholder="t('mediaAssetPicker.searchPlaceholder')" @keyup.enter="reload" />
          </div>
          <Button v-if="canUpload" variant="outline" size="sm" :disabled="uploading" @click="triggerUpload">
            <LoaderCircle v-if="uploading" class="size-3.5 animate-spin" />
            <UploadCloud v-else class="size-3.5" />
            {{ uploading ? t('mediaAssetPicker.uploading') : t('mediaAssetPicker.localUpload') }}
          </Button>
          <input
            ref="fileInput"
            class="hidden"
            type="file"
            :accept="uploadAccept"
            :disabled="uploading"
            @change="handleLocalUpload"
          />
          <span class="text-[14px] text-muted-foreground">{{ t('mediaAssetPicker.activeAssetsOnly') }}</span>
          <Button variant="outline" size="sm" :disabled="loading" @click="reload">
            <RefreshCw :class="['size-3.5', { 'animate-spin': loading }]" />
            {{ t('common.refresh') }}
          </Button>
        </div>

        <div v-if="loading" class="flex min-h-0 flex-1 items-center justify-center text-[14px] font-bold text-muted-foreground">
          {{ t('mediaAssetPicker.loading') }}
        </div>
        <div v-else-if="loadError" role="alert" class="flex min-h-0 flex-1 items-center justify-center gap-3 text-[14px] text-muted-foreground">
          {{ t('mediaAssetPicker.loadError') }}
          <Button variant="outline" size="sm" @click="reload">{{ t('common.retry') }}</Button>
        </div>
        <div v-else-if="assets.length === 0" class="flex min-h-0 flex-1 flex-col items-center justify-center gap-2 text-muted-foreground">
          <Video v-if="mediaType === 'video'" class="size-8 opacity-50" />
          <ImageOff v-else class="size-8 opacity-50" />
          <span class="text-[14px] font-bold">{{ t('mediaAssetPicker.empty', { type: dialogMediaTypeLabel }) }}</span>
        </div>
        <div v-else class="grid min-h-28 flex-1 auto-rows-min grid-cols-2 gap-3 overflow-y-auto p-4 md:grid-cols-3 xl:grid-cols-5">
          <button
            v-for="asset in assets"
            :key="asset.id"
            type="button"
            class="group min-w-0 overflow-hidden rounded-2xl border bg-background text-left shadow-sm transition hover:-translate-y-0.5 hover:shadow-md focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
            :class="isAssetSelected(asset) ? 'border-[var(--admin-selected)]' : 'border-border'"
            @click="selectAsset(asset)"
          >
            <span class="block aspect-[4/3] overflow-hidden bg-muted">
              <img
                v-if="asset.media_type !== 'video' && assetAccessURL(asset)"
                :src="assetAccessURL(asset)"
                :alt="asset.alt || asset.original_filename || asset.filename || ''"
                class="size-full object-cover transition duration-200 group-hover:scale-[1.03]"
                @load="handleMediaLoad($event, asset)"
              />
              <video
                v-else-if="asset.media_type === 'video' && assetAccessURL(asset)"
                :src="assetAccessURL(asset)"
                class="size-full object-cover"
                muted
                playsinline
                preload="metadata"
                @loadedmetadata="handleMediaLoad($event, asset)"
              />
              <span v-else class="flex size-full items-center justify-center text-muted-foreground">
                <Video v-if="asset.media_type === 'video'" class="size-6 opacity-50" />
                <Images v-else class="size-6 opacity-50" />
              </span>
            </span>
            <span class="block min-w-0 space-y-1 px-3 py-2">
              <span class="block truncate text-[14px] font-black">{{ mediaAssetTitle(asset) }}</span>
              <span class="flex items-center justify-between gap-2 text-[14px] font-bold text-muted-foreground">
                <span>{{ getMediaTypeLabel(asset.media_type) }} · {{ assetDimensionLabel(asset) }}</span>
                <span>{{ formatMediaSize(asset.size) }}</span>
              </span>
              <span class="flex justify-end text-[14px] font-bold text-muted-foreground">
                <span :class="isAssetSelected(asset) ? 'text-[var(--admin-selected)]' : ''">
                  {{ isAssetSelected(asset) ? t('mediaAssetPicker.added') : t('mediaAssetPicker.select') }}
                </span>
              </span>
            </span>
          </button>
        </div>

        <div class="shrink-0 border-t px-4 py-3">
          <AdminPagination
            :page="pagination.page"
            :page-size="pagination.pageSize"
            :total="pagination.total"
            :page-sizes="[20, 40, 80]"
            @update:page="updatePage"
            @update:page-size="updatePageSize"
          />
        </div>
        <div
          v-if="canUpload && !uploading && isDropTargetActive"
          class="pointer-events-none absolute inset-3 z-20 flex items-center justify-center rounded-xl border-2 border-dashed border-primary bg-background/95 px-6 text-center text-sm font-semibold text-primary shadow-lg"
        >
          {{ t('mediaAssetPicker.dropToUpload') }}
        </div>
      </div>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { computed, reactive, ref, toRef } from 'vue'
import { ImageOff, Images, LoaderCircle, RefreshCw, Search, UploadCloud, Video } from '@lucide/vue'
import AdminPagination from '@/components/admin/AdminPagination.vue'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { useMediaAssetPicker } from '@/composables/media/useMediaAssetPicker'
import { assetAccessURL, formatMediaSize } from '@/lib/mediaPresentation'
import type { MediaAsset } from '@/api/media'
import { useAdminI18n } from '@/i18n'

interface MediaAssetSelection {
  url: string
  image: MediaAsset
  asset: MediaAsset
}

const props = withDefaults(defineProps<{
  open?: boolean
  selectedUrls?: string[]
  mediaType?: 'image' | 'video' | 'all'
  canUpload?: boolean
  uploading?: boolean
  uploadAccept?: string
}>(), {
  open: false,
  selectedUrls: () => [],
  mediaType: 'image',
  canUpload: false,
  uploading: false,
  uploadAccept: '',
})

const emit = defineEmits<{
  (event: 'update:open', value: boolean): void
  (event: 'select', selection: MediaAssetSelection): void
  (event: 'upload-file', file: File): void
}>()

const mediaType = toRef(props, 'mediaType')
const { locale, t } = useAdminI18n()
const dialogMediaTypeLabel = computed(() => {
  if (mediaType.value === 'video') return t('mediaAssetPicker.types.video')
  if (mediaType.value === 'all') return t('mediaAssetPicker.types.all')
  return t('mediaAssetPicker.types.image')
})
const {
  loading,
  loadError,
  assets,
  filters,
  pagination,
  reload,
  updatePage,
  updatePageSize,
} = useMediaAssetPicker(toRef(props, 'open'), mediaType)

const loadedDimensions = reactive<Record<string, { width: number; height: number }>>({})
const fileInput = ref<HTMLInputElement | null>(null)
const isDropTargetActive = ref(false)
let pickerDragDepth = 0

const assetURL = (asset: MediaAsset): string => String(asset.url || asset.access_url || '').trim()
const mediaAssetTitle = (asset: MediaAsset): string => (
  asset.alt || asset.original_filename || asset.filename || t('mediaAssetPicker.unnamedAsset', { id: asset.id || '-' })
)
const getMediaTypeLabel = (type?: string | null): string => (
  type === 'video' ? t('mediaAssetPicker.types.video') : t('mediaAssetPicker.types.image')
)
const isAssetSelected = (asset: MediaAsset): boolean => {
  const urls = [String(asset.url || '').trim(), String(asset.access_url || '').trim(), String(assetAccessURL(asset) || '').trim()]
    .filter(Boolean)
  return urls.some((url) => props.selectedUrls.includes(url))
}

const assetDimensionLabel = (asset: MediaAsset): string => {
  const storedWidth = Number(asset.width || 0)
  const storedHeight = Number(asset.height || 0)
  if (storedWidth > 0 && storedHeight > 0) return formatDimensions(storedWidth, storedHeight)

  const loaded = loadedDimensions[String(asset.id)]
  return loaded
    ? formatDimensions(loaded.width, loaded.height)
    : t('mediaAssetPicker.readingDimensions')
}

const formatDimensions = (width: number, height: number): string => {
  if (width <= 0 || height <= 0) return t('mediaAssetPicker.unknownDimensions')
  return `${width.toLocaleString(locale.value)} × ${height.toLocaleString(locale.value)} px`
}

const handleMediaLoad = (event: Event, asset: MediaAsset): void => {
  const media = event.currentTarget as HTMLImageElement | HTMLVideoElement | null
  if (!media) return

  const width = 'naturalWidth' in media ? media.naturalWidth : media.videoWidth
  const height = 'naturalHeight' in media ? media.naturalHeight : media.videoHeight
  if (width <= 0 || height <= 0) return

  loadedDimensions[String(asset.id)] = {
    width,
    height,
  }
}

const selectAsset = (asset: MediaAsset): void => {
  const url = assetURL(asset)
  if (!url) return
  emit('select', { url, image: asset, asset })
}

const triggerUpload = (): void => fileInput.value?.click()

const handleLocalUpload = (event: Event): void => {
  const input = event.target instanceof HTMLInputElement ? event.target : null
  const file = input?.files?.[0] || null
  if (input) input.value = ''
  if (file && props.canUpload && !props.uploading) emit('upload-file', file)
}

const draggedFiles = (event: DragEvent): boolean => (
  Array.from(event.dataTransfer?.types || []).includes('Files')
)

const handlePickerDragEnter = (event: DragEvent): void => {
  if (!props.canUpload || props.uploading || !draggedFiles(event)) return
  pickerDragDepth += 1
  isDropTargetActive.value = true
}

const handlePickerDragLeave = (event: DragEvent): void => {
  if (!props.canUpload || !draggedFiles(event)) return
  pickerDragDepth = Math.max(pickerDragDepth - 1, 0)
  if (pickerDragDepth === 0) isDropTargetActive.value = false
}

const handlePickerDrop = (event: DragEvent): void => {
  pickerDragDepth = 0
  isDropTargetActive.value = false
  if (!props.canUpload || props.uploading) return
  const file = event.dataTransfer?.files?.[0]
  if (file) emit('upload-file', file)
}

</script>
