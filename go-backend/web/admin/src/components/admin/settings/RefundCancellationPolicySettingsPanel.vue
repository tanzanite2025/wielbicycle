<template>
  <section class="w-full max-w-none space-y-3">
    <div class="max-w-3xl">
      <h2 class="text-sm font-black uppercase text-foreground">{{ t('refundCancellationPolicy.editorTitle') }}</h2>
      <p class="mt-1 text-[14px] font-black uppercase tracking-widest text-muted-foreground/60">{{ t('refundCancellationPolicy.editorDescription') }}</p>
    </div>
    <div class="space-y-5">
      <div class="space-y-3 border-b border-dashed border-border pb-4">
        <AdminStorefrontLanguageDisplayCard
          :model-value="locale"
          :language-options="languageOptions"
          :disabled="operationInProgress"
          :loading="loading || saving"
          :aria-label="t('refundCancellationPolicy.contentLanguage')"
          @update:model-value="emit('locale-change', $event)"
        />
        <div class="text-[14px] text-muted-foreground">
          <span v-if="loading">{{ t('common.loading') }}</span>
          <span v-else-if="fallback">{{ t('refundCancellationPolicy.englishFallback') }}</span>
          <span v-else-if="policy.title">{{ t('refundCancellationPolicy.localizedContent') }}</span>
        </div>
      </div>

      <div class="grid gap-4 md:grid-cols-2">
        <AdminFormField :label="t('refundCancellationPolicy.pageTitle')" required>
          <Input v-model="policy.title" :disabled="!canEdit || saving || loading" />
        </AdminFormField>
        <AdminFormField :label="t('refundCancellationPolicy.updatedAt')" :description="t('refundCancellationPolicy.updatedAutomatically')">
          <Input :model-value="formattedUpdatedAt" disabled />
        </AdminFormField>
        <AdminFormField :label="t('refundCancellationPolicy.intro')" class="md:col-span-2">
          <Textarea v-model="policy.intro" class="min-h-24" :disabled="!canEdit || saving || loading" />
        </AdminFormField>
      </div>

      <div class="space-y-3">
        <div class="flex items-center justify-between gap-3">
          <div>
            <h3 class="text-sm font-black">{{ t('refundCancellationPolicy.sections') }}</h3>
            <p class="mt-1 text-[14px] text-muted-foreground">{{ t('refundCancellationPolicy.sectionContents') }}</p>
            <p class="mt-1 text-[14px] leading-4 text-muted-foreground">
              {{ t('refundCancellationPolicy.imageRequirements', uploadRequirements) }}
            </p>
          </div>
          <Button v-if="canEdit" type="button" variant="outline" size="sm" :disabled="operationInProgress" @click="addSection">
            <Plus class="size-4" />
            {{ t('refundCancellationPolicy.addSection') }}
          </Button>
        </div>

        <div v-if="policy.sections.length === 0" class="rounded-lg border border-dashed border-border p-6 text-center text-sm text-muted-foreground">
          {{ t('refundCancellationPolicy.emptySections') }}
        </div>

        <article
          v-for="(section, index) in policy.sections"
          :key="section.id"
          class="space-y-4 rounded-lg border border-border bg-card/60 p-4"
        >
          <div class="flex items-start justify-between gap-3">
            <div>
              <span class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">{{ t('refundCancellationPolicy.sectionNumber', { number: index + 1 }) }}</span>
              <h4 class="mt-1 text-sm font-black">{{ section.title || t('refundCancellationPolicy.untitledSection') }}</h4>
            </div>
            <div class="flex items-center gap-1">
              <Button type="button" variant="ghost" size="icon" :disabled="!canEdit || operationInProgress || index === 0" :title="t('refundCancellationPolicy.moveUp')" :aria-label="t('refundCancellationPolicy.moveUp')" @click="moveSection(index, -1)">
                <ArrowUp class="size-4" />
              </Button>
              <Button type="button" variant="ghost" size="icon" :disabled="!canEdit || operationInProgress || index === policy.sections.length - 1" :title="t('refundCancellationPolicy.moveDown')" :aria-label="t('refundCancellationPolicy.moveDown')" @click="moveSection(index, 1)">
                <ArrowDown class="size-4" />
              </Button>
              <Button type="button" variant="ghost" size="icon" :disabled="!canEdit || operationInProgress" :title="t('refundCancellationPolicy.deleteSection')" :aria-label="t('refundCancellationPolicy.deleteSection')" @click="removeSection(index)">
                <Trash2 class="size-4" />
              </Button>
            </div>
          </div>

          <div class="grid gap-4 md:grid-cols-2">
            <AdminFormField :label="t('refundCancellationPolicy.sectionTitle')" required>
              <Input v-model="section.title" :disabled="!canEdit || saving || loading" />
            </AdminFormField>
            <AdminFormField :label="t('refundCancellationPolicy.sectionId')" :description="t('refundCancellationPolicy.sectionIdHelp')">
              <Input v-model="section.id" :disabled="!canEdit || saving || loading" class="font-mono" />
            </AdminFormField>
            <AdminFormField :label="t('refundCancellationPolicy.body')" class="md:col-span-2">
              <Textarea v-model="section.body" class="min-h-24" :disabled="!canEdit || saving || loading" />
            </AdminFormField>
            <AdminFormField :label="t('refundCancellationPolicy.bullets')" :description="t('refundCancellationPolicy.bulletHelp')" class="md:col-span-2">
              <Textarea v-model="section.bulletsText" class="min-h-24" :disabled="!canEdit || saving || loading" />
            </AdminFormField>
          </div>

          <div class="grid gap-4 border-t border-dashed border-border pt-4 md:grid-cols-2 xl:grid-cols-[minmax(0,2.2fr)_minmax(0,170px)_minmax(0,1fr)_minmax(0,1fr)] xl:items-end">
            <AdminFormField :label="t('refundCancellationPolicy.imageUrl')" :description="t('refundCancellationPolicy.imageUrlHelp')" class="min-w-0">
              <Input v-model="section.image.url" type="url" :disabled="!canEdit || saving || loading" placeholder="https://..." />
            </AdminFormField>
            <div class="min-w-0 self-end">
              <Button
                v-if="canEdit"
                type="button"
                variant="outline"
                class="h-9 w-full justify-center"
                :disabled="operationInProgress"
                @click="chooseImage(index)"
              >
                <LoaderCircle v-if="uploadingSection === index" class="size-4 animate-spin" />
                <ImagePlus v-else class="size-4" />
                {{ uploadingSection === index ? t('refundCancellationPolicy.uploadingImage') : t('refundCancellationPolicy.uploadImage') }}
              </Button>
              <input
                :ref="(element) => setImageInputRef(index, element)"
                type="file"
                class="sr-only"
                :accept="uploadSpecAccept('refund_cancellation_image')"
                :disabled="!canEdit || operationInProgress"
                @change="handleImageChange($event, index)"
              />
            </div>
            <AdminFormField :label="t('refundCancellationPolicy.imageAlt')" class="min-w-0">
              <Input v-model="section.image.alt" :disabled="!canEdit || saving || loading" />
            </AdminFormField>
            <AdminFormField :label="t('refundCancellationPolicy.imageCaption')" class="min-w-0">
              <Input v-model="section.image.caption" :disabled="!canEdit || saving || loading" />
            </AdminFormField>
            <div v-if="section.image.url" class="overflow-hidden rounded-lg border border-border bg-muted md:col-span-2 xl:col-span-4">
              <img :src="section.image.url" :alt="section.image.alt || section.title || t('refundCancellationPolicy.imagePreview')" class="max-h-64 w-full object-contain" />
            </div>
          </div>
        </article>
      </div>

      <div class="grid gap-4 border-t border-dashed border-border pt-5 md:grid-cols-2">
        <AdminFormField :label="t('refundCancellationPolicy.contactLabel')">
          <Textarea v-model="policy.contact_label" class="min-h-20" :disabled="!canEdit || saving || loading" />
        </AdminFormField>
        <AdminFormField :label="t('refundCancellationPolicy.contactUrl')">
          <Input v-model="policy.contact_url" :disabled="!canEdit || saving || loading" placeholder="/company/contact" />
        </AdminFormField>
      </div>

      <div class="flex justify-end border-t border-dashed border-border pt-5">
        <Button type="button" :disabled="!canEdit || operationInProgress" @click="emit('save')">
          <LoaderCircle v-if="saving" class="size-4 animate-spin" />
          <Save v-else class="size-4" />
          {{ saving ? t('common.saving') : t('refundCancellationPolicy.savePolicy') }}
        </Button>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import type { ComponentPublicInstance } from 'vue'
import {
  ArrowDown,
  ArrowUp,
  ImagePlus,
  LoaderCircle,
  Plus,
  Save,
  Trash2,
} from '@lucide/vue'
import AdminFormField from '@/components/admin/AdminFormField.vue'
import AdminStorefrontLanguageDisplayCard from '@/components/admin/AdminStorefrontLanguageDisplayCard.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { useAdminI18n } from '@/i18n'
import { STOREFRONT_SUPPORTED_LANGUAGES, buildLocalizedStorefrontLanguageOptions } from '@/lib/languages'
import { formatBytes, UPLOAD_SPECS, uploadSpecAccept } from '@/lib/uploadSpecs'
import type { RefundCancellationPolicyEditor, RefundCancellationPolicyEditorSection } from '@/api/refundCancellationPolicy'

const props = withDefaults(defineProps<{
  policy: RefundCancellationPolicyEditor
  locale: string
  fallback?: boolean
  loading?: boolean
  saving?: boolean
  canEdit?: boolean
  uploadingSection?: number | null
}>(), {
  fallback: false,
  loading: false,
  saving: false,
  canEdit: false,
  uploadingSection: null,
})

const emit = defineEmits<{
  (event: 'locale-change', value: string): void
  (event: 'save'): void
  (event: 'upload-image', payload: { index: number; file: File }): void
}>()

const { locale: adminLocale, t } = useAdminI18n()
const languageOptions = computed(() => buildLocalizedStorefrontLanguageOptions(STOREFRONT_SUPPORTED_LANGUAGES, adminLocale.value))
const operationInProgress = computed(() => props.loading || props.saving || props.uploadingSection !== null)
const formattedUpdatedAt = computed(() => {
  const date = new Date(props.policy.updated_at)
  return Number.isNaN(date.getTime()) ? '-' : date.toLocaleString(adminLocale.value)
})

const policyImageSpec = UPLOAD_SPECS.refund_cancellation_image
const uploadRequirements = computed(() => ({
  longEdge: policyImageSpec.recommendedLongEdge ?? '-',
  maxWidth: policyImageSpec.maxWidth ?? '-',
  maxHeight: policyImageSpec.maxHeight ?? '-',
  maxPixels: policyImageSpec.maxPixels?.toLocaleString(adminLocale.value) ?? '-',
  maxFileSize: formatBytes(policyImageSpec.maxFileSizeBytes),
}))
const imageInputs = ref<Record<number, HTMLInputElement | null>>({})

const createSection = (): RefundCancellationPolicyEditorSection => ({
  id: `section-${props.policy.sections.length + 1}`,
  title: '',
  body: '',
  bullets: [],
  bulletsText: '',
  image: { url: '', alt: '', caption: '' },
})

const addSection = () => {
  props.policy.sections.push(createSection())
}

const removeSection = (index: number) => {
  props.policy.sections.splice(index, 1)
}

const moveSection = (index: number, direction: -1 | 1) => {
  const target = index + direction
  if (target < 0 || target >= props.policy.sections.length) return
  const [section] = props.policy.sections.splice(index, 1)
  props.policy.sections.splice(target, 0, section)
}

const chooseImage = (index: number) => {
  imageInputs.value[index]?.click()
}

const setImageInputRef = (index: number, element: Element | ComponentPublicInstance | null) => {
  imageInputs.value[index] = element instanceof HTMLInputElement ? element : null
}

const handleImageChange = (event: Event, index: number) => {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (file) emit('upload-image', { index, file })
}
</script>
