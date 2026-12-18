<template>
  <Dialog :open="open" @update:open="emit('update:open', $event)">
    <DialogContent size="xl" mobile-height="available" class="max-h-[calc(100dvh-1.5rem)]" @open-auto-focus.prevent>
      <form class="space-y-3" @submit.prevent="emit('submit')">
        <DialogHeader>
          <DialogTitle>{{ mode === 'create' ? t('galleryAdmin.editor.createTitle') : t('galleryAdmin.editor.editTitle') }}</DialogTitle>
          <DialogDescription>{{ t('galleryAdmin.editor.description') }}</DialogDescription>
        </DialogHeader>

        <div class="grid gap-3 lg:grid-cols-2">
          <AdminFormField :label="t('galleryAdmin.fields.title')" required :error="errors.title">
            <Input v-model="form.title" :placeholder="t('galleryAdmin.editor.galleryTitlePlaceholder')" @input="emit('clear-error', 'title')" />
          </AdminFormField>
          <AdminFormField :label="t('galleryAdmin.fields.slug')" required :error="errors.slug">
            <Input v-model="form.slug" :placeholder="t('galleryAdmin.editor.slugPlaceholder')" @input="emit('clear-error', 'slug')" />
          </AdminFormField>
          <AdminFormField :label="t('galleryAdmin.fields.description')" class="lg:col-span-2">
            <Textarea v-model="form.description" class="min-h-16" :placeholder="t('galleryAdmin.editor.galleryDescriptionPlaceholder')" />
          </AdminFormField>
        </div>
        <div class="space-y-2 rounded-xl bg-muted/30 p-3">
          <div class="flex items-center justify-between gap-2">
            <div class="min-w-0">
              <p class="text-[14px] font-black text-foreground">{{ t('galleryAdmin.editor.linkedProducts') }}</p>
              <p class="mt-0.5 text-[14px] text-muted-foreground">{{ t('galleryAdmin.editor.linkedProductsDescription') }}</p>
            </div>
            <Button type="button" variant="outline" size="sm" @click="emit('open-product-picker')">
              <Plus class="size-3.5" />
              {{ t('galleryAdmin.editor.selectProducts') }}
            </Button>
          </div>
          <div v-if="form.product_links.length" class="flex flex-wrap gap-2">
            <span
              v-for="product in form.product_links"
              :key="String(product.product_id)"
              class="inline-flex max-w-full items-center gap-1.5 rounded-full bg-background px-2.5 py-1 text-[14px] font-bold text-foreground"
            >
              <span class="max-w-48 truncate">{{ product.name || product.slug || product.product_id }}</span>
              <button
                type="button"
                class="rounded-full text-muted-foreground hover:text-destructive focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                :aria-label="t('galleryAdmin.editor.removeProduct', { name: product.name || product.product_id })"
                @click="emit('remove-product', product.product_id)"
              >
                <X class="size-3" />
              </button>
            </span>
          </div>
          <p v-else class="text-[14px] text-muted-foreground">{{ t('galleryAdmin.editor.noLinkedProducts') }}</p>
        </div>

        <section class="space-y-3 rounded-xl bg-muted/30 p-3">
          <div class="flex items-center justify-between gap-2">
            <div class="min-w-0">
              <p class="text-[14px] font-black text-foreground">{{ t('galleryAdmin.editor.galleryImages') }}</p>
              <p class="mt-0.5 text-[14px] text-muted-foreground">{{ t('galleryAdmin.editor.galleryImagesDescription') }}</p>
            </div>
            <Button type="button" variant="outline" size="sm" @click="emit('add-image')">
              <Plus class="size-3.5" />
              {{ t('galleryAdmin.editor.addImage') }}
            </Button>
          </div>

          <div v-if="form.images.length" class="grid gap-3 xl:grid-cols-2">
            <div
              v-for="(image, index) in form.images"
              :key="image.id === null ? `new-${index}` : String(image.id)"
              class="min-w-0 space-y-2"
            >
              <p class="text-[14px] font-black uppercase tracking-wide text-muted-foreground">
                {{ t('galleryAdmin.editor.imageNumber', { number: index + 1 }) }}
              </p>
              <GalleryImageFields
                :form="image"
                :errors="imageErrors[index]"
                :show-remove="form.images.length > 1 || mode === 'edit'"
                @pick-media="emit('pick-image', index)"
                @clear-error="emit('clear-image-error', index, $event)"
                @remove="emit('remove-image', index)"
              />
            </div>
          </div>
          <p v-else class="text-[14px] text-muted-foreground">{{ t('galleryAdmin.editor.noImages') }}</p>
        </section>

        <DialogFooter>
          <Button type="button" variant="outline" @click="emit('update:open', false)">{{ t('common.cancel') }}</Button>
          <Button type="submit" :disabled="submitting">
            <LoaderCircle v-if="submitting" class="size-4 animate-spin" />
            {{ submitting ? t('common.saving') : t('galleryAdmin.editor.saveGallery') }}
          </Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { LoaderCircle, Plus, X } from '@lucide/vue'
import AdminFormField from '@/components/admin/AdminFormField.vue'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import GalleryImageFields from './GalleryImageFields.vue'
import type { GalleryDialogMode, GalleryForm, GalleryFormErrors } from '@/modules/gallery/galleryTypes'
import { useAdminI18n } from '@/i18n'

const { t } = useAdminI18n()

withDefaults(defineProps<{
  open?: boolean
  mode?: GalleryDialogMode
  form: GalleryForm
  errors?: GalleryFormErrors
  imageErrors?: GalleryFormErrors[]
  submitting?: boolean
}>(), {
  open: false,
  mode: 'create',
  errors: () => ({}),
  imageErrors: () => [],
  submitting: false
})

const emit = defineEmits<{
  (event: 'update:open', value: boolean): void
  (event: 'submit'): void
  (event: 'clear-error', key: string): void
  (event: 'open-product-picker'): void
  (event: 'remove-product', productId: string | number): void
  (event: 'add-image'): void
  (event: 'pick-image', index: number): void
  (event: 'clear-image-error', index: number, key: string): void
  (event: 'remove-image', index: number): void
}>()
</script>

