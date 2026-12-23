<template>
  <article class="grid gap-4 rounded-xl border border-border/80 bg-background p-3 lg:grid-cols-[10rem_minmax(0,1fr)] lg:items-start">
    <div class="min-w-0 space-y-2">
      <div
        class="overflow-hidden rounded-lg bg-muted"
        :style="{ aspectRatio: imageAspectRatio }"
      >
        <img
          v-if="item.image_url"
          :src="item.image_url"
          :alt="item.alt_text"
          class="size-full object-contain"
        />
        <div v-else class="flex size-full items-center justify-center text-muted-foreground">
          <ImagePlus class="size-6 opacity-50" />
        </div>
      </div>

      <div class="flex items-center justify-between gap-2">
        <Badge variant="outline">#{{ index + 1 }}</Badge>
        <div class="flex gap-1">
          <Button
            type="button"
            variant="ghost"
            size="icon"
            class="size-8"
            :aria-label="t('visualShowcaseCollectionAdmin.moveUp')"
            :disabled="!canEdit || busy || isFirst"
            @click="emit('move-item', { index, offset: -1 })"
          >
            <ChevronUp class="size-4" />
          </Button>
          <Button
            type="button"
            variant="ghost"
            size="icon"
            class="size-8"
            :aria-label="t('visualShowcaseCollectionAdmin.moveDown')"
            :disabled="!canEdit || busy || isLast"
            @click="emit('move-item', { index, offset: 1 })"
          >
            <ChevronDown class="size-4" />
          </Button>
          <Button
            type="button"
            variant="ghost"
            size="icon"
            class="size-8 text-destructive"
            :aria-label="t('visualShowcaseCollectionAdmin.removeItem')"
            :disabled="!canEdit || busy"
            @click="emit('remove-item', index)"
          >
            <Trash2 class="size-4" />
          </Button>
        </div>
      </div>

      <Button
        type="button"
        variant="outline"
        size="sm"
        class="w-full justify-center"
        :disabled="!canEdit || busy || uploading"
        @click="fileInput?.click()"
      >
        <LoaderCircle v-if="uploading" class="size-4 animate-spin" />
        <ImagePlus v-else class="size-3.5" />
        {{ uploading ? t('visualShowcaseCollectionAdmin.uploading') : t('visualShowcaseCollectionAdmin.uploadImage') }}
      </Button>
      <input
        ref="fileInput"
        type="file"
        class="hidden"
        :accept="uploadSpecAccept(uploadSpecCode)"
        :disabled="!canEdit || busy || uploading"
        @change="handleImageFileSelection"
      />
      <p class="truncate text-xs text-muted-foreground" :title="item.storage_key">
        {{ item.storage_key || t('visualShowcaseCollectionAdmin.noImage') }}
      </p>
    </div>

    <div class="grid min-w-0 gap-3 md:grid-cols-2">
      <AdminFormField :label="t('visualShowcaseCollectionAdmin.title')" required class="md:col-span-2">
        <Input
          :model-value="item.title"
          :disabled="!canEdit || busy"
          @update:model-value="updateTextField('title', $event)"
        />
      </AdminFormField>
      <AdminFormField :label="t('visualShowcaseCollectionAdmin.altText')" required class="md:col-span-2">
        <Input
          :model-value="item.alt_text"
          :disabled="!canEdit || busy"
          @update:model-value="updateTextField('alt_text', $event)"
        />
      </AdminFormField>
      <AdminFormField :label="t('visualShowcaseCollectionAdmin.caption')" class="md:col-span-2">
        <Textarea
          :model-value="item.caption"
          class="min-h-20"
          :disabled="!canEdit || busy"
          @update:model-value="updateTextField('caption', $event)"
        />
      </AdminFormField>
      <label class="flex items-center gap-2 text-sm text-foreground md:col-span-2">
        <input
          type="checkbox"
          class="size-4 rounded border-border"
          :checked="item.is_published"
          :disabled="!canEdit || busy"
          @change="updatePublishedStatus"
        />
        {{ t('visualShowcaseCollectionAdmin.publishItem') }}
      </label>
    </div>
  </article>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { toast } from 'vue-sonner'
import { ChevronDown, ChevronUp, ImagePlus, LoaderCircle, Trash2 } from '@lucide/vue'
import AdminFormField from '@/components/admin/AdminFormField.vue'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { useAdminI18n } from '@/i18n'
import {
  formatBytes,
  UPLOAD_SPECS,
  uploadSpecAccept,
  validateUploadFile,
  type UploadSpecCode,
  type UploadValidationResult,
} from '@/lib/uploadSpecs'
import type { VisualShowcaseAdministrationItemFormState } from '@/modules/visual-showcase/visualShowcaseTypes'

const { t } = useAdminI18n()

const props = withDefaults(defineProps<{
  item: VisualShowcaseAdministrationItemFormState
  index: number
  canEdit?: boolean
  busy?: boolean
  uploading?: boolean
  isFirst?: boolean
  isLast?: boolean
  imageAspectRatio?: string
  uploadSpecCode: UploadSpecCode
}>(), {
  canEdit: false,
  busy: false,
  uploading: false,
  isFirst: false,
  isLast: false,
  imageAspectRatio: '1 / 1',
})

const emit = defineEmits<{
  (event: 'update:item', value: VisualShowcaseAdministrationItemFormState): void
  (event: 'upload-image', value: { index: number; file: File }): void
  (event: 'remove-item', index: number): void
  (event: 'move-item', value: { index: number; offset: -1 | 1 }): void
}>()

const fileInput = ref<HTMLInputElement | null>(null)

const updateItem = (patch: Partial<VisualShowcaseAdministrationItemFormState>): void => {
  emit('update:item', { ...props.item, ...patch })
}

const updateTextField = (
  field: 'title' | 'alt_text' | 'caption',
  value: string | number,
): void => {
  updateItem({ [field]: String(value ?? '') })
}

const updatePublishedStatus = (event: Event): void => {
  const checkbox = event.target instanceof HTMLInputElement ? event.target : null
  if (!checkbox) return
  updateItem({ is_published: checkbox.checked })
}

const uploadValidationErrorMessage = (validation: UploadValidationResult): string => {
  if (validation.errorCode === 'fileSize') {
    return t('visualShowcaseCollectionAdmin.validation.fileSize', {
      maxFileSize: formatBytes(UPLOAD_SPECS[props.uploadSpecCode].maxFileSizeBytes),
    })
  }
  return t('visualShowcaseCollectionAdmin.validation.invalidImage')
}

const handleImageFileSelection = async (event: Event): Promise<void> => {
  const input = event.target instanceof HTMLInputElement ? event.target : null
  const file = input?.files?.[0] || null
  if (input) input.value = ''
  if (!file) return

  const validation = await validateUploadFile(file, props.uploadSpecCode)
  if (!validation.ok) {
    toast.error(uploadValidationErrorMessage(validation))
    return
  }

  emit('upload-image', { index: props.index, file })
}
</script>
