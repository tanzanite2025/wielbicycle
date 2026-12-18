<template>
  <Dialog :open="open" @update:open="emit('update:open', $event)">
    <DialogContent size="md" class="max-h-[90dvh] overflow-y-auto" @open-auto-focus.prevent>
      <form class="space-y-5" @submit.prevent="emit('submit')">
        <DialogHeader>
          <DialogTitle>{{ mode === 'create' ? t('galleryAdmin.imageEditor.addTitle') : t('galleryAdmin.imageEditor.editTitle') }}</DialogTitle>
          <DialogDescription>{{ t('galleryAdmin.imageEditor.description') }}</DialogDescription>
        </DialogHeader>

        <GalleryImageFields
          :form="form"
          :errors="errors"
          @pick-media="emit('pick-media')"
          @clear-error="emit('clear-error', $event)"
        />

        <DialogFooter>
          <Button type="button" variant="outline" @click="emit('update:open', false)">{{ t('common.cancel') }}</Button>
          <Button type="submit" :disabled="submitting">
            <LoaderCircle v-if="submitting" class="size-4 animate-spin" />
            {{ submitting ? t('common.saving') : t('galleryAdmin.imageEditor.saveImage') }}
          </Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { LoaderCircle } from '@lucide/vue'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import GalleryImageFields from './GalleryImageFields.vue'
import type { GalleryDialogMode, GalleryFormErrors, GalleryImageForm } from '@/modules/gallery/galleryTypes'
import { useAdminI18n } from '@/i18n'

const { t } = useAdminI18n()

withDefaults(defineProps<{
  open?: boolean
  mode?: GalleryDialogMode
  form: GalleryImageForm
  errors?: GalleryFormErrors
  submitting?: boolean
}>(), {
  open: false,
  mode: 'create',
  errors: () => ({}),
  submitting: false
})

const emit = defineEmits<{
  (event: 'update:open', value: boolean): void
  (event: 'submit'): void
  (event: 'clear-error', key: string): void
  (event: 'pick-media'): void
}>()
</script>

