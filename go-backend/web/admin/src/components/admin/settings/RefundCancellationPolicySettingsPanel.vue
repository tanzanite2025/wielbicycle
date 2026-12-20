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
          <RefundCancellationPolicyRichTextEditor
            v-model="policy.intro"
            :disabled="!canEdit || saving || loading"
            :aria-label="t('refundCancellationPolicy.intro')"
            @uploading-change="setRichTextImageUploading('intro', $event)"
          />
        </AdminFormField>
      </div>

      <div class="space-y-3">
        <div class="flex items-center justify-between gap-3">
          <div>
            <h3 class="text-sm font-black">{{ t('refundCancellationPolicy.sections') }}</h3>
            <p class="mt-1 text-[14px] text-muted-foreground">{{ t('refundCancellationPolicy.sectionContents') }}</p>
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
            <div class="min-w-0 flex-1">
              <span class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">{{ t('refundCancellationPolicy.sectionNumber', { number: index + 1 }) }}</span>
              <AdminFormField class="mt-2" :label="t('refundCancellationPolicy.sectionTitle')" required>
                <Input v-model="section.title" :disabled="!canEdit || saving || loading" />
              </AdminFormField>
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
            <AdminFormField :label="t('refundCancellationPolicy.sectionId')" :description="t('refundCancellationPolicy.sectionIdHelp')">
              <Input v-model="section.id" :disabled="!canEdit || saving || loading" class="font-mono" />
            </AdminFormField>
            <AdminFormField :label="t('refundCancellationPolicy.body')" class="md:col-span-2">
              <RefundCancellationPolicyRichTextEditor
                v-model="section.body"
                :disabled="!canEdit || saving || loading"
                :aria-label="t('refundCancellationPolicy.body')"
                @uploading-change="setRichTextImageUploading(`section-${index}`, $event)"
              />
            </AdminFormField>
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
import {
  ArrowDown,
  ArrowUp,
  LoaderCircle,
  Plus,
  Save,
  Trash2,
} from '@lucide/vue'
import AdminFormField from '@/components/admin/AdminFormField.vue'
import AdminStorefrontLanguageDisplayCard from '@/components/admin/AdminStorefrontLanguageDisplayCard.vue'
import RefundCancellationPolicyRichTextEditor from '@/components/admin/settings/RefundCancellationPolicyRichTextEditor.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { useAdminI18n } from '@/i18n'
import { STOREFRONT_SUPPORTED_LANGUAGES, buildLocalizedStorefrontLanguageOptions } from '@/lib/languages'
import type { RefundCancellationPolicyEditor, RefundCancellationPolicyEditorSection } from '@/api/refundCancellationPolicy'

const props = withDefaults(defineProps<{
  policy: RefundCancellationPolicyEditor
  locale: string
  fallback?: boolean
  loading?: boolean
  saving?: boolean
  canEdit?: boolean
  uploading?: boolean
}>(), {
  fallback: false,
  loading: false,
  saving: false,
  canEdit: false,
  uploading: false,
})

const emit = defineEmits<{
  (event: 'locale-change', value: string): void
  (event: 'save'): void
  (event: 'uploading-change', value: boolean): void
}>()

const { locale: adminLocale, t } = useAdminI18n()
const languageOptions = computed(() => buildLocalizedStorefrontLanguageOptions(STOREFRONT_SUPPORTED_LANGUAGES, adminLocale.value))
const uploadingRichTextImages = ref(new Set<string>())
const operationInProgress = computed(() => props.loading || props.saving || props.uploading || uploadingRichTextImages.value.size > 0)
const formattedUpdatedAt = computed(() => {
  const date = new Date(props.policy.updated_at)
  return Number.isNaN(date.getTime()) ? '-' : date.toLocaleString(adminLocale.value)
})

const createSection = (): RefundCancellationPolicyEditorSection => ({
  id: `section-${props.policy.sections.length + 1}`,
  title: '',
  body: '',
})

const addSection = () => {
  props.policy.sections.push(createSection())
}

const setRichTextImageUploading = (editorKey: string, uploading: boolean): void => {
  const nextEditors = new Set(uploadingRichTextImages.value)
  if (uploading) nextEditors.add(editorKey)
  else nextEditors.delete(editorKey)
  uploadingRichTextImages.value = nextEditors
  emit('uploading-change', nextEditors.size > 0)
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

</script>
