<template>
  <div class="grid gap-3 rounded-xl border border-border/80 bg-background p-3 lg:grid-cols-[9rem_minmax(0,1fr)] lg:items-start">
    <div class="min-w-0 space-y-2">
      <div class="aspect-video overflow-hidden rounded-lg bg-muted">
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
      </div>
      <div class="space-y-1.5">
        <Button
          type="button"
          variant="outline"
          size="sm"
          class="w-full justify-center"
          :disabled="!canEdit || busy || uploading"
          :title="t('visualShowcase.card.uploadTitle')"
          @click="fileInput?.click()"
        >
          <LoaderCircle v-if="uploading" class="size-4 animate-spin" />
          <ImagePlus v-else class="size-3.5" />
          {{ uploading ? t('visualShowcase.card.uploading') : t('visualShowcase.card.uploadImage') }}
        </Button>
        <input
          ref="fileInput"
          type="file"
          class="hidden"
          :accept="uploadSpecAccept('visual_showcase_home_hero')"
          :disabled="!canEdit || busy || uploading"
          @change="handleUploadFile"
        />
        <Button
          v-if="canEdit"
          type="button"
          size="sm"
          class="w-full justify-center"
          :disabled="busy || uploading || saving"
          :title="t('visualShowcase.card.saveTitle')"
          @click="emit('save-card-configuration')"
        >
          <LoaderCircle v-if="saving" class="size-3.5 animate-spin" />
          <Save v-else class="size-3.5" />
          {{ saving ? t('common.saving') : t('common.save') }}
        </Button>
      </div>
      <p class="truncate text-[14px] font-black uppercase tracking-widest text-muted-foreground/60">
        {{ item.storage_key || t('visualShowcase.card.noImage') }}
      </p>
    </div>

    <div class="grid min-w-0 gap-3 md:grid-cols-2">
      <AdminFormField
        :label="t('visualShowcase.card.title')"
        :for-id="item.client_id + '-title'"
        :description="t('visualShowcase.card.titleDescription')"
        required
        class="md:col-span-2"
      >
        <Input
          :id="item.client_id + '-title'"
          :model-value="item.title"
          aria-required="true"
          :disabled="!canEdit || busy"
          @update:model-value="updateText('title', $event)"
        />
      </AdminFormField>
      <AdminFormField
        :label="t('visualShowcase.card.caption')"
        :for-id="item.client_id + '-caption'"
        :description="t('visualShowcase.card.captionDescription')"
        class="md:col-span-2"
      >
        <Textarea
          :id="item.client_id + '-caption'"
          :model-value="item.caption"
          class="min-h-16"
          :disabled="!canEdit || busy"
          @update:model-value="updateText('caption', $event)"
        />
      </AdminFormField>
      <AdminFormField
        :label="t('visualShowcase.card.altText')"
        :for-id="item.client_id + '-alt-text'"
        :description="t('visualShowcase.card.altTextDescription')"
        class="md:col-span-2"
      >
        <Input
          :id="item.client_id + '-alt-text'"
          :model-value="item.alt_text"
          :disabled="!canEdit || busy"
          @update:model-value="updateText('alt_text', $event)"
        />
      </AdminFormField>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { toast } from 'vue-sonner'
import { ImagePlus, LoaderCircle, Save } from '@lucide/vue'
import AdminFormField from '@/components/admin/AdminFormField.vue'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { translateAdmin as t } from '@/i18n'
import { formatBytes, UPLOAD_SPECS, uploadSpecAccept, validateUploadFile, type UploadValidationResult } from '@/lib/uploadSpecs'
import {
  HOME_HERO_VISUAL_SHOWCASE_IMAGE_HEIGHT,
  HOME_HERO_VISUAL_SHOWCASE_IMAGE_WIDTH,
} from '@/modules/visual-showcase/visualShowcaseTypes'
import type {
  VisualShowcaseAdministrationItemFormState,
  VisualShowcaseAdministrationUploadRequest,
} from '@/modules/visual-showcase/visualShowcaseTypes'

const props = withDefaults(defineProps<{
  item: VisualShowcaseAdministrationItemFormState
  index: number
  canEdit?: boolean
  uploading?: boolean
  saving?: boolean
  busy?: boolean
}>(), {
  canEdit: false,
  uploading: false,
  saving: false,
  busy: false,
})

const emit = defineEmits<{
  (event: 'update:item', value: VisualShowcaseAdministrationItemFormState): void
  (event: 'upload-image', value: VisualShowcaseAdministrationUploadRequest): void
  (event: 'save-card-configuration'): void
}>()

const fileInput = ref<HTMLInputElement | null>(null)

const patchItem = (patch: Partial<VisualShowcaseAdministrationItemFormState>): void => {
  emit('update:item', { ...props.item, ...patch })
}

const updateText = (
  key: 'title' | 'caption' | 'alt_text',
  value: string | number,
): void => {
  patchItem({ [key]: String(value ?? '') })
}

const visualShowcaseImageValidationMessage = (validation: UploadValidationResult): string => {
  switch (validation.errorCode) {
    case 'format':
      return t('visualShowcase.validation.fileFormat')
    case 'fileSize':
      return t('visualShowcase.validation.fileSize', {
        maxFileSize: formatBytes(UPLOAD_SPECS.visual_showcase_home_hero.maxFileSizeBytes),
      })
    case 'imageRead':
      return t('visualShowcase.validation.imageRead')
    case 'exactDimensions':
      return t('visualShowcase.validation.fileDimensions', {
        width: HOME_HERO_VISUAL_SHOWCASE_IMAGE_WIDTH,
        height: HOME_HERO_VISUAL_SHOWCASE_IMAGE_HEIGHT,
        actualWidth: validation.width ?? '-',
        actualHeight: validation.height ?? '-',
      })
    default:
      return t('visualShowcase.validation.invalidImage')
  }
}

const handleUploadFile = async (event: Event): Promise<void> => {
  const input = event.target instanceof HTMLInputElement ? event.target : null
  const file = input?.files?.[0] || null
  if (input) input.value = ''
  if (!file) return
  const validation = await validateUploadFile(file, 'visual_showcase_home_hero')
  if (!validation.ok) {
    toast.error(visualShowcaseImageValidationMessage(validation))
    return
  }
  emit('upload-image', { index: props.index, file })
}
</script>
