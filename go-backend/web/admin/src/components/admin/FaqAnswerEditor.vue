<script setup lang="ts">
import { nextTick, onMounted, ref, watch } from 'vue'
import { ImagePlus, Link2, LoaderCircle, Minus, Bold, Italic } from '@lucide/vue'
import { toast } from 'vue-sonner'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import axios from '@/utils/axios'
import { translateAdmin as t } from '@/i18n'
import { formatBytes, UPLOAD_SPECS, uploadSpecAccept, validateUploadFile, type UploadValidationResult } from '@/lib/uploadSpecs'

const props = withDefaults(defineProps<{
  modelValue: string
  imageUrl?: string
  imageAlt?: string
}>(), {
  imageUrl: '',
  imageAlt: '',
})

const emit = defineEmits<{
  'update:modelValue': [value: string]
  'update:imageUrl': [value: string]
  'update:imageAlt': [value: string]
}>()

const editor = ref<HTMLElement | null>(null)
const fileInput = ref<HTMLInputElement | null>(null)
const linkURL = ref('')
const uploading = ref(false)
const faqAnswerImageSpec = UPLOAD_SPECS.faq_answer_image
const faqAnswerImageRequirements = {
  width: faqAnswerImageSpec.exactWidth ?? 800,
  height: faqAnswerImageSpec.exactHeight ?? 800,
  maxFileSize: formatBytes(faqAnswerImageSpec.maxFileSizeBytes),
}
const syncing = ref(false)

const syncEditor = async () => {
  if (!editor.value || editor.value === document.activeElement) return
  syncing.value = true
  await nextTick()
  editor.value.innerHTML = props.modelValue || ''
  syncing.value = false
}

onMounted(syncEditor)
watch(() => props.modelValue, syncEditor)

const emitContent = () => {
  if (!editor.value || syncing.value) return
  emit('update:modelValue', editor.value.innerHTML)
}

const exec = (command: string, value?: string) => {
  editor.value?.focus()
  document.execCommand(command, false, value)
  emitContent()
}

const insertLink = () => {
  const value = linkURL.value.trim()
  if (!value) {
    toast.error(t('faqAdmin.answerEditor.linkRequired'))
    return
  }
  if (!/^(https?:\/\/|mailto:|\/)/i.test(value)) {
    toast.error(t('faqAdmin.answerEditor.linkInvalid'))
    return
  }
  exec('createLink', value)
  linkURL.value = ''
}

const faqImageValidationMessage = (validation: UploadValidationResult): string => {
  switch (validation.errorCode) {
    case 'format':
      return t('faqAdmin.answerEditor.imageFormatInvalid')
    case 'fileSize':
      return t('faqAdmin.answerEditor.imageTooLarge', faqAnswerImageRequirements)
    case 'imageRead':
      return t('faqAdmin.answerEditor.imageReadFailed')
    case 'exactDimensions':
      return t('faqAdmin.answerEditor.imageDimensionsInvalid', {
        ...faqAnswerImageRequirements,
        actualWidth: validation.width ?? '-',
        actualHeight: validation.height ?? '-',
      })
    default:
      return t('faqAdmin.answerEditor.imageRequirements', faqAnswerImageRequirements)
  }
}

const uploadImage = async (event: Event) => {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) return

  uploading.value = true
  try {
    const validation = await validateUploadFile(file, 'faq_answer_image')
    if (!validation.ok) {
      toast.error(faqImageValidationMessage(validation))
      return
    }
    const formData = new FormData()
    formData.append('file', file)
    const response = await axios.post('/api/admin/faqs/answer-image', formData, {
      headers: { 'Content-Type': 'multipart/form-data' },
      suppressGlobalErrorToast: true,
    })
    const image = response.data.image
    emit('update:imageUrl', image.url)
    emit('update:imageAlt', props.imageAlt || file.name.replace(/\.webp$/i, ''))
    toast.success(t('faqAdmin.answerEditor.imageUploaded'))
  } catch (error) {
    console.error('Failed to upload FAQ answer image:', error)
    toast.error(t('faqAdmin.answerEditor.imageUploadFailed'))
  } finally {
    uploading.value = false
  }
}

const chooseImage = () => {
  fileInput.value?.click()
}

const removeImage = () => {
  emit('update:imageUrl', '')
  emit('update:imageAlt', '')
}
</script>

<template>
  <div class="space-y-3">
    <div class="rounded-2xl border bg-muted/20 p-2">
      <div class="mb-2 flex flex-wrap items-center gap-1 border-b pb-2">
        <Button type="button" variant="ghost" size="icon-sm" :title="t('faqAdmin.answerEditor.bold')" :aria-label="t('faqAdmin.answerEditor.bold')" @click="exec('bold')">
          <Bold class="size-4" />
        </Button>
        <Button type="button" variant="ghost" size="icon-sm" :title="t('faqAdmin.answerEditor.italic')" :aria-label="t('faqAdmin.answerEditor.italic')" @click="exec('italic')">
          <Italic class="size-4" />
        </Button>
        <div class="flex min-w-[16rem] flex-1 items-center gap-1">
          <Input v-model="linkURL" class="h-8 text-[14px]" :placeholder="t('faqAdmin.answerEditor.linkPlaceholder')" @keydown.enter.prevent="insertLink" />
          <Button type="button" variant="outline" size="sm" class="h-8 px-2 text-[14px]" @click="insertLink">
            <Link2 class="size-3.5" />
            {{ t('faqAdmin.answerEditor.insertLink') }}
          </Button>
        </div>
      </div>
      <div
        ref="editor"
        contenteditable="true"
        role="textbox"
        aria-multiline="true"
        class="min-h-32 rounded-xl bg-background px-3 py-2 text-sm leading-6 outline-none focus:ring-2 focus:ring-ring"
        :data-placeholder="t('faqAdmin.answerEditor.answerPlaceholder')" :aria-label="t('faqAdmin.answer')"
        @input="emitContent"
      />
    </div>
    <p class="text-[14px] text-muted-foreground">
      {{ t('faqAdmin.answerEditor.formattingHelp') }}
    </p>

    <div class="rounded-2xl border border-dashed bg-muted/15 p-3">
      <div class="flex flex-wrap items-center justify-between gap-2">
        <div>
          <p class="text-[14px] font-black">{{ t('faqAdmin.answerEditor.imageTitle') }}</p>
          <p class="mt-1 text-[14px] text-muted-foreground">{{ t('faqAdmin.answerEditor.imageRequirements', faqAnswerImageRequirements) }}</p>
        </div>
        <Button type="button" variant="outline" size="sm" class="h-8 px-3" :disabled="uploading" @click="chooseImage">
          <LoaderCircle v-if="uploading" class="size-3.5 animate-spin" />
          <ImagePlus v-else class="size-3.5" />
          {{ uploading ? t('faqAdmin.answerEditor.uploading') : imageUrl ? t('faqAdmin.answerEditor.replaceImage') : t('faqAdmin.answerEditor.uploadImage') }}
        </Button>
        <input ref="fileInput" type="file" class="sr-only" :accept="uploadSpecAccept('faq_answer_image')" :disabled="uploading" @change="uploadImage" />
      </div>

      <div v-if="imageUrl" class="mt-3 grid gap-3 sm:grid-cols-[7rem_minmax(0,1fr)_auto] sm:items-center">
        <img :src="imageUrl" :alt="imageAlt || t('faqAdmin.answerEditor.imagePreview')" class="aspect-square w-28 rounded-xl border object-cover" />
        <Input
          :model-value="imageAlt"
          class="h-9"
          :placeholder="t('faqAdmin.answerEditor.imageAlt')"
          @update:model-value="emit('update:imageAlt', String($event))"
        />
        <Button type="button" variant="ghost" size="icon" class="text-destructive" :title="t('faqAdmin.answerEditor.removeImage')" :aria-label="t('faqAdmin.answerEditor.removeImage')" @click="removeImage">
          <Minus class="size-4" />
        </Button>
      </div>
    </div>
  </div>
</template>

<style scoped>
[contenteditable='true']:empty::before {
  color: hsl(var(--muted-foreground));
  content: attr(data-placeholder);
  pointer-events: none;
}
</style>
