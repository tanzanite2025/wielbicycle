<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { toast } from 'vue-sonner'
import {
  AlignCenter,
  AlignLeft,
  AlignRight,
  Bold,
  Heading2,
  Heading3,
  ImagePlus,
  Images,
  Italic,
  Link2,
  List,
  ListOrdered,
  Pilcrow,
  Quote,
  Redo2,
  Undo2,
} from '@lucide/vue'
import refundCancellationPolicyApi from '@/api/refundCancellationPolicy'
import type { MediaAsset } from '@/api/media'
import MediaAssetPickerDialog from '@/components/admin/media/MediaAssetPickerDialog.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { useAdminI18n } from '@/i18n'
import { assetAccessURL } from '@/lib/mediaPresentation'
import { UPLOAD_SPECS, formatBytes, uploadSpecAccept, validateUploadFile, type UploadSpecCode } from '@/lib/uploadSpecs'

const props = withDefaults(defineProps<{
  modelValue: string
  disabled?: boolean
  placeholder?: string
  ariaLabel?: string
  sectionAnchorPrefix?: string
  uploadImage?: (formData: FormData) => Promise<MediaAsset>
  uploadSpecCode?: UploadSpecCode
}>(), {
  modelValue: '',
  disabled: false,
  placeholder: '',
  ariaLabel: '',
})

const emit = defineEmits<{
  'update:modelValue': [value: string]
  'uploading-change': [uploading: boolean]
}>()

const { t } = useAdminI18n()
const editor = ref<HTMLElement | null>(null)
const imageInput = ref<HTMLInputElement | null>(null)
const imagePickerOpen = ref(false)
const linkURL = ref('')
const uploadingImage = ref(false)
const syncing = ref(false)
let lastEmittedModelValue: string | null = null
let savedRange: Range | null = null

const allowedRichTextTags = new Set([
  'a', 'b', 'blockquote', 'br', 'code', 'del', 'div', 'em', 'figcaption', 'figure',
  'h2', 'h3', 'hr', 'i', 'img', 'li', 'mark', 'ol', 'p', 'pre', 's', 'small',
  'span', 'strong', 'sub', 'sup', 'table', 'tbody', 'td', 'th', 'thead', 'tr', 'u', 'ul',
])
const discardedRichTextTags = new Set(['embed', 'iframe', 'object', 'script', 'style', 'svg', 'template'])

const safeRichTextURL = (value: string, image = false): string | null => {
  const candidate = value.trim()
  if (!candidate || /[\u0000-\u001F\u007F]/.test(candidate)) return null
  if (candidate.startsWith('/') && !candidate.startsWith('//')) return candidate

  try {
    const url = new URL(candidate)
    const allowedProtocols = image ? ['http:', 'https:'] : ['http:', 'https:', 'mailto:', 'tel:']
    if (!allowedProtocols.includes(url.protocol) || url.username || url.password) return null
    return url.href
  } catch {
    return null
  }
}

const safeTextColor = (value: string): string | null => {
  const color = value.trim()
  if (/^#(?:[\da-f]{3}|[\da-f]{4}|[\da-f]{6}|[\da-f]{8})$/i.test(color)) return color.toLowerCase()

  const rgbMatch = color.match(/^rgba?\(\s*(\d{1,3})\s*,\s*(\d{1,3})\s*,\s*(\d{1,3})(?:\s*,\s*(0|1|0?\.\d+))?\s*\)$/i)
  if (!rgbMatch) return null

  const red = Number(rgbMatch[1])
  const green = Number(rgbMatch[2])
  const blue = Number(rgbMatch[3])
  const alpha = rgbMatch[4] ? Number(rgbMatch[4]) : null
  if ([red, green, blue].some(channel => channel > 255) || (alpha !== null && (alpha < 0 || alpha > 1))) return null
  return alpha === null ? `rgb(${red}, ${green}, ${blue})` : `rgba(${red}, ${green}, ${blue}, ${alpha})`
}

const sanitizeRichTextStyle = (value: string): string => {
  const safeDeclarations: string[] = []
  for (const declaration of value.split(';')) {
    const separatorIndex = declaration.indexOf(':')
    if (separatorIndex < 0) continue

    const property = declaration.slice(0, separatorIndex).trim().toLowerCase()
    const styleValue = declaration.slice(separatorIndex + 1).trim()
    if (property === 'color') {
      const color = safeTextColor(styleValue)
      if (color) safeDeclarations.push(`color: ${color}`)
    } else if (property === 'text-align' && ['left', 'center', 'right', 'justify'].includes(styleValue.toLowerCase())) {
      safeDeclarations.push(`text-align: ${styleValue.toLowerCase()}`)
    }
  }
  return safeDeclarations.join('; ')
}

const sanitizeRichTextHTML = (html: string): string => {
  const parsedDocument = new DOMParser().parseFromString(html, 'text/html')
  const cleanNode = (node: Node): Node[] => {
    if (node.nodeType === Node.TEXT_NODE) return [document.createTextNode(node.textContent || '')]
    if (!(node instanceof HTMLElement)) return []

    const tagName = node.tagName.toLowerCase()
    if (discardedRichTextTags.has(tagName)) return []
    const children = Array.from(node.childNodes).flatMap(cleanNode)
    if (!allowedRichTextTags.has(tagName)) return children

    const cleanElement = document.createElement(tagName)
    const sectionAnchor = node.getAttribute('id') || ''
    if (props.sectionAnchorPrefix && tagName === 'div' && sectionAnchor.startsWith(props.sectionAnchorPrefix) && /^[a-z0-9_-]+$/.test(sectionAnchor)) {
      cleanElement.id = sectionAnchor
    }
    for (const attribute of ['dir', 'lang', 'title']) {
      const value = node.getAttribute(attribute)
      if (value) cleanElement.setAttribute(attribute, value.slice(0, 500))
    }
    const className = node.getAttribute('class')
    if (className) {
      const safeClassNames = className.split(/\s+/).filter(name => /^[A-Za-z0-9_-]{1,64}$/.test(name))
      if (safeClassNames.length) cleanElement.className = safeClassNames.join(' ')
    }
    const style = sanitizeRichTextStyle(node.getAttribute('style') || '')
    if (style) cleanElement.setAttribute('style', style)

    if (tagName === 'a') {
      const href = safeRichTextURL(node.getAttribute('href') || '')
      if (href) cleanElement.setAttribute('href', href)
      if (node.getAttribute('target') === '_blank') {
        cleanElement.setAttribute('target', '_blank')
        cleanElement.setAttribute('rel', 'noopener noreferrer')
      }
    }
    if (tagName === 'img') {
      const src = safeRichTextURL(node.getAttribute('src') || '', true)
      if (!src) return []
      cleanElement.setAttribute('src', src)
      cleanElement.setAttribute('alt', node.getAttribute('alt') || '')
      cleanElement.setAttribute('loading', 'lazy')
    }

    cleanElement.append(...children)
    return [cleanElement]
  }

  const cleanBody = document.createElement('div')
  cleanBody.append(...Array.from(parsedDocument.body.childNodes).flatMap(cleanNode))
  return cleanBody.innerHTML
}

const imageUploadSpecCode = computed(() => props.uploadSpecCode || 'refund_cancellation_image')
const imageUploadSpec = computed(() => UPLOAD_SPECS[imageUploadSpecCode.value])
const imageUploadLimits = computed(() => ({
  longEdge: imageUploadSpec.value.recommendedLongEdge ?? '-',
  maxWidth: imageUploadSpec.value.maxWidth ?? '-',
  maxHeight: imageUploadSpec.value.maxHeight ?? '-',
  maxPixels: imageUploadSpec.value.maxPixels?.toLocaleString() ?? '-',
  maxFileSize: formatBytes(imageUploadSpec.value.maxFileSizeBytes),
}))
const imageUploadErrorKeys = {
  invalid_type: 'refundCancellationPolicy.errors.imageFormat',
  invalid_dimensions: 'refundCancellationPolicy.errors.imageDimensions',
  file_too_large: 'refundCancellationPolicy.errors.imageFileSize',
  request_too_large: 'refundCancellationPolicy.errors.imageFileSize',
} as const

const saveSelection = (): void => {
  if (!editor.value) return
  const selection = window.getSelection()
  if (!selection || selection.rangeCount === 0 || !editor.value.contains(selection.anchorNode)) return
  savedRange = selection.getRangeAt(0).cloneRange()
}

const restoreSelection = (): void => {
  editor.value?.focus()
  if (!savedRange) return
  const selection = window.getSelection()
  selection?.removeAllRanges()
  selection?.addRange(savedRange)
}

const syncEditor = async (): Promise<void> => {
  if (!editor.value || (editor.value === document.activeElement && props.modelValue === lastEmittedModelValue)) return
  syncing.value = true
  await nextTick()
  const safeHTML = sanitizeRichTextHTML(props.modelValue || '')
  if (editor.value) editor.value.innerHTML = safeHTML
  lastEmittedModelValue = safeHTML
  syncing.value = false
}

onMounted(syncEditor)
watch(() => props.modelValue, syncEditor)

const emitContent = (): void => {
  if (!editor.value || syncing.value || props.disabled) return
  const value = sanitizeRichTextHTML(editor.value.innerHTML)
  if (editor.value.innerHTML !== value) editor.value.innerHTML = value
  lastEmittedModelValue = value
  emit('update:modelValue', value)
  saveSelection()
}

const pasteRichText = (event: ClipboardEvent): void => {
  event.preventDefault()
  const clipboard = event.clipboardData
  if (!clipboard) return

  const html = clipboard.getData('text/html')
  const plainText = clipboard.getData('text/plain')
  const content = html
    ? sanitizeRichTextHTML(html)
    : plainText.split(/\r?\n/).map(line => escapeAttribute(line)).join('<br>')
  restoreSelection()
  document.execCommand('insertHTML', false, content)
  emitContent()
}

const exec = (command: string, value?: string): void => {
  restoreSelection()
  const usesInlineStyles = command.startsWith('justify')
  if (usesInlineStyles) document.execCommand('styleWithCSS', false, 'true')
  document.execCommand(command, false, value)
  if (usesInlineStyles) document.execCommand('styleWithCSS', false, 'false')
  emitContent()
}

const setBlock = (tag: 'P' | 'H2' | 'H3' | 'BLOCKQUOTE'): void => {
  exec('formatBlock', tag)
}

const escapeAttribute = (value: string): string => value
  .replace(/&/g, '&amp;')
  .replace(/"/g, '&quot;')
  .replace(/</g, '&lt;')
  .replace(/>/g, '&gt;')

const insertImage = (url: string): void => {
  const safeURL = escapeAttribute(url)
  restoreSelection()
  document.execCommand('insertHTML', false, `<figure><img src="${safeURL}" alt="" loading="lazy"></figure><p><br></p>`)
  emitContent()
}

const selectMediaImage = (selection: { url: string; asset: MediaAsset }): void => {
  const imageURL = String(selection.url || assetAccessURL(selection.asset) || '').trim()
  if (!imageURL || selection.asset.media_type !== 'image') return
  insertImage(imageURL)
  imagePickerOpen.value = false
}

const chooseLocalImage = (): void => imageInput.value?.click()

const uploadLocalImage = async (event: Event): Promise<void> => {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file || uploadingImage.value) return

  uploadingImage.value = true
  emit('uploading-change', true)
  try {
    const validation = await validateUploadFile(file, imageUploadSpecCode.value)
    if (!validation.ok) {
      const messageKey = validation.errorCode === 'format'
        ? 'refundCancellationPolicy.errors.imageFormat'
        : validation.errorCode === 'fileSize'
          ? 'refundCancellationPolicy.errors.imageFileSize'
          : validation.errorCode === 'imageRead'
            ? 'refundCancellationPolicy.errors.imageRead'
            : validation.errorCode === 'maximumDimensions'
              ? 'refundCancellationPolicy.errors.imageDimensions'
              : 'refundCancellationPolicy.errors.invalidImage'
      toast.error(t(messageKey, imageUploadLimits.value))
      return
    }
    if (validation.warning) toast.warning(t('refundCancellationPolicy.smallImageWarning', imageUploadLimits.value))

    const formData = new FormData()
    formData.append('file', file)
    const asset = await (props.uploadImage || refundCancellationPolicyApi.uploadImage)(formData)
    const imageURL = String(assetAccessURL(asset) || asset.url || '').trim()
    if (!imageURL) {
      toast.error(t('refundCancellationPolicy.errors.missingImageUrl'))
      return
    }

    insertImage(imageURL)
    toast.success(t(props.uploadImage ? 'shippingSupportContent.imageInserted' : 'refundCancellationPolicy.imageUploaded'))
  } catch (error) {
    console.error('Failed to upload rich text image:', error)
    const response = (error as { response?: { status?: number; data?: { code?: string } } }).response
    const code = response?.data?.code as keyof typeof imageUploadErrorKeys | undefined
    const messageKey = code && imageUploadErrorKeys[code]
      ? imageUploadErrorKeys[code]
      : 'refundCancellationPolicy.errors.uploadFailed'
    toast.error(t(response?.status === 403 ? 'refundCancellationPolicy.errors.forbidden' : messageKey, imageUploadLimits.value))
  } finally {
    uploadingImage.value = false
    emit('uploading-change', false)
  }
}

const insertLink = (): void => {
  const value = linkURL.value.trim()
  if (!value || !/^(https?:\/\/|mailto:|\/(?!\/))/i.test(value)) return

  restoreSelection()
  const selection = window.getSelection()
  if (selection && selection.rangeCount > 0 && !selection.getRangeAt(0).collapsed) {
    document.execCommand('createLink', false, value)
  } else {
    const safeURL = escapeAttribute(value)
    document.execCommand('insertHTML', false, `<a href="${safeURL}">${safeURL}</a>`)
  }
  linkURL.value = ''
  emitContent()
}

const setTextColor = (event: Event): void => {
  const color = (event.target as HTMLInputElement).value
  restoreSelection()
  document.execCommand('styleWithCSS', false, 'true')
  document.execCommand('foreColor', false, color)
  document.execCommand('styleWithCSS', false, 'false')
  emitContent()
}
</script>

<template>
  <div class="flex flex-col rounded-lg border bg-muted/15 p-2" :class="{ 'pointer-events-none opacity-60': disabled }">
    <div class="flex shrink-0 flex-wrap items-center gap-1 border-b pb-2">
      <Button type="button" variant="ghost" size="icon-sm" :title="t('refundCancellationPolicy.richText.undo')" @click="exec('undo')">
        <Undo2 class="size-4" />
      </Button>
      <Button type="button" variant="ghost" size="icon-sm" :title="t('refundCancellationPolicy.richText.redo')" @click="exec('redo')">
        <Redo2 class="size-4" />
      </Button>
      <span class="mx-1 h-5 w-px bg-border" aria-hidden="true" />
      <Button type="button" variant="ghost" size="icon-sm" :title="t('refundCancellationPolicy.richText.paragraph')" @click="setBlock('P')">
        <Pilcrow class="size-4" />
      </Button>
      <Button type="button" variant="ghost" size="icon-sm" :title="t('refundCancellationPolicy.richText.headingTwo')" @click="setBlock('H2')">
        <Heading2 class="size-4" />
      </Button>
      <Button type="button" variant="ghost" size="icon-sm" :title="t('refundCancellationPolicy.richText.headingThree')" @click="setBlock('H3')">
        <Heading3 class="size-4" />
      </Button>
      <Button type="button" variant="ghost" size="icon-sm" :title="t('refundCancellationPolicy.richText.quote')" @click="setBlock('BLOCKQUOTE')">
        <Quote class="size-4" />
      </Button>
      <Button type="button" variant="ghost" size="icon-sm" :title="t('refundCancellationPolicy.richText.bold')" @click="exec('bold')">
        <Bold class="size-4" />
      </Button>
      <Button type="button" variant="ghost" size="icon-sm" :title="t('refundCancellationPolicy.richText.italic')" @click="exec('italic')">
        <Italic class="size-4" />
      </Button>
      <label class="flex h-8 items-center gap-1 rounded-md px-1 text-xs text-muted-foreground" :title="t('refundCancellationPolicy.richText.textColor')">
        <span>{{ t('refundCancellationPolicy.richText.textColor') }}</span>
        <input
          type="color"
          class="size-6 cursor-pointer rounded border-0 bg-transparent p-0"
          :aria-label="t('refundCancellationPolicy.richText.textColor')"
          value="#b42318"
          @input="setTextColor"
        />
      </label>
      <span class="mx-1 h-5 w-px bg-border" aria-hidden="true" />
      <Button type="button" variant="ghost" size="icon-sm" :title="t('refundCancellationPolicy.richText.alignLeft')" :aria-label="t('refundCancellationPolicy.richText.alignLeft')" @click="exec('justifyLeft')">
        <AlignLeft class="size-4" />
      </Button>
      <Button type="button" variant="ghost" size="icon-sm" :title="t('refundCancellationPolicy.richText.alignCenter')" :aria-label="t('refundCancellationPolicy.richText.alignCenter')" @click="exec('justifyCenter')">
        <AlignCenter class="size-4" />
      </Button>
      <Button type="button" variant="ghost" size="icon-sm" :title="t('refundCancellationPolicy.richText.alignRight')" :aria-label="t('refundCancellationPolicy.richText.alignRight')" @click="exec('justifyRight')">
        <AlignRight class="size-4" />
      </Button>
      <Button type="button" variant="ghost" size="icon-sm" :title="t('refundCancellationPolicy.richText.bulletedList')" @click="exec('insertUnorderedList')">
        <List class="size-4" />
      </Button>
      <Button type="button" variant="ghost" size="icon-sm" :title="t('refundCancellationPolicy.richText.numberedList')" @click="exec('insertOrderedList')">
        <ListOrdered class="size-4" />
      </Button>
      <div class="flex min-w-[12rem] flex-1 items-center gap-1">
        <Input v-model="linkURL" class="h-7 min-w-0 text-[14px]" :placeholder="t('refundCancellationPolicy.richText.linkPlaceholder')" @keydown.enter.prevent="insertLink" />
        <Button type="button" variant="outline" size="icon-sm" :title="t('refundCancellationPolicy.richText.insertLink')" @click="insertLink">
          <Link2 class="size-4" />
        </Button>
      </div>
      <Button type="button" variant="outline" size="sm" :disabled="disabled || uploadingImage" @click="imagePickerOpen = true">
        <Images class="size-4" />
        {{ t('refundCancellationPolicy.selectMediaImage') }}
      </Button>
      <Button type="button" variant="outline" size="sm" :disabled="disabled || uploadingImage" @click="chooseLocalImage">
        <ImagePlus class="size-4" />
        {{ uploadingImage ? t('refundCancellationPolicy.uploadingImage') : t('refundCancellationPolicy.uploadImage') }}
      </Button>
      <input ref="imageInput" type="file" class="sr-only" :accept="uploadSpecAccept(imageUploadSpecCode)" :disabled="disabled || uploadingImage" @change="uploadLocalImage" />
    </div>

    <p class="px-2 pt-2 text-xs text-muted-foreground">
      {{ t('refundCancellationPolicy.imageRequirements', imageUploadLimits) }}
    </p>
    <div
      ref="editor"
      :contenteditable="disabled ? 'false' : 'true'"
      role="textbox"
      aria-multiline="true"
      :aria-label="ariaLabel || undefined"
      class="refund-cancellation-policy-rich-text-editor__canvas mt-2 min-h-48 flex-1 overflow-y-auto rounded-md bg-background px-4 py-3 text-sm leading-6 outline-none focus:ring-2 focus:ring-ring"
      :data-placeholder="placeholder || t('refundCancellationPolicy.richText.placeholder')"
      @focus="saveSelection"
      @keyup="saveSelection"
      @mouseup="saveSelection"
      @input="emitContent"
      @blur="emitContent"
      @paste="pasteRichText"
      @drop.prevent
    />

    <MediaAssetPickerDialog v-model:open="imagePickerOpen" media-type="image" @select="selectMediaImage" />
  </div>
</template>

<style scoped>
.refund-cancellation-policy-rich-text-editor__canvas:empty::before {
  color: hsl(var(--muted-foreground));
  content: attr(data-placeholder);
  pointer-events: none;
}

.refund-cancellation-policy-rich-text-editor__canvas :deep(h2),
.refund-cancellation-policy-rich-text-editor__canvas :deep(h3) {
  margin: 0.85rem 0 0.45rem;
  font-weight: 800;
}

.refund-cancellation-policy-rich-text-editor__canvas :deep(p),
.refund-cancellation-policy-rich-text-editor__canvas :deep(ul),
.refund-cancellation-policy-rich-text-editor__canvas :deep(ol),
.refund-cancellation-policy-rich-text-editor__canvas :deep(blockquote),
.refund-cancellation-policy-rich-text-editor__canvas :deep(figure) {
  margin: 0 0 0.75rem;
}

.refund-cancellation-policy-rich-text-editor__canvas :deep(ul),
.refund-cancellation-policy-rich-text-editor__canvas :deep(ol) {
  padding-inline-start: 1.3rem;
  list-style-position: outside;
}

.refund-cancellation-policy-rich-text-editor__canvas :deep(ul) {
  list-style-type: disc;
}

.refund-cancellation-policy-rich-text-editor__canvas :deep(ol) {
  list-style-type: decimal;
}

.refund-cancellation-policy-rich-text-editor__canvas :deep(blockquote) {
  border-inline-start: 3px solid hsl(var(--primary));
  color: hsl(var(--muted-foreground));
  padding-inline-start: 0.85rem;
}

.refund-cancellation-policy-rich-text-editor__canvas :deep(a) {
  color: hsl(var(--primary));
  text-decoration: underline;
}

.refund-cancellation-policy-rich-text-editor__canvas :deep(img) {
  display: block;
  max-width: 100%;
  height: auto;
  border-radius: 0.5rem;
}
</style>
