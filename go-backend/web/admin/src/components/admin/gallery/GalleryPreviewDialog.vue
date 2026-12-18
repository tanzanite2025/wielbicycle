<template>
  <Dialog :open="open" @update:open="emit('update:open', $event)">
    <DialogContent size="lg" class="overflow-hidden p-0">
      <DialogHeader class="sr-only">
        <DialogTitle>{{ image.title || t('galleryAdmin.preview.imageTitle') }}</DialogTitle>
        <DialogDescription>{{ t('galleryAdmin.preview.description') }}</DialogDescription>
      </DialogHeader>
      <div class="flex min-h-[min(16rem,50dvh)] items-center justify-center bg-black/95 p-3">
        <img :src="image.url" :alt="image.title" class="max-h-[min(80dvh,calc(100dvh-3.5rem))] max-w-full object-contain" />
      </div>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import type { GalleryPreviewImage } from '@/modules/gallery/galleryTypes'
import { useAdminI18n } from '@/i18n'

const { t } = useAdminI18n()

withDefaults(defineProps<{
  open?: boolean
  image: GalleryPreviewImage
}>(), {
  open: false
})

const emit = defineEmits<{
  (event: 'update:open', value: boolean): void
}>()
</script>

