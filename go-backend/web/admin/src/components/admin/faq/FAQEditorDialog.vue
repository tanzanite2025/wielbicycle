<template>
  <Dialog v-model:open="openModel">
    <DialogContent size="md" class="max-h-[90dvh] overflow-y-auto" @open-auto-focus.prevent>
      <form class="space-y-5" @submit.prevent="$emit('submit')">
        <DialogHeader>
          <DialogTitle>{{ dialogMode === 'create' ? t('faqAdmin.addFaq') : t('faqAdmin.editFaq') }}</DialogTitle>
          <DialogDescription>{{ t('faqAdmin.editorDescription') }}</DialogDescription>
        </DialogHeader>

        <AdminFormField :label="t('faqAdmin.question')" required :error="formErrors.question">
          <Textarea
            v-model="faqForm.question"
            class="min-h-20"
            :placeholder="t('faqAdmin.questionRequired')"
            @input="$emit('clear-error', 'question')"
          />
        </AdminFormField>

        <AdminFormField :label="t('faqAdmin.answer')" required :error="formErrors.answer">
          <FaqAnswerEditor
            :model-value="faqForm.answer"
            v-model:image-url="faqForm.answer_image_url"
            v-model:image-alt="faqForm.answer_image_alt"
            @update:model-value="$emit('update-answer', $event)"
          />
        </AdminFormField>

        <div class="grid gap-4 sm:grid-cols-2">
          <AdminFormField
            :label="t('faqAdmin.language')"
            required
            :error="formErrors.locale"
            :description="isPlacementReadonly ? t('faqAdmin.languageLocked') : ''"
          >
            <StorefrontLocaleSelect
              v-model="faqForm.locale"
              :language-options="languageOptions"
              :disabled="isPlacementReadonly"
              :locked="isPlacementReadonly"
              :locked-title="t('faqAdmin.languageLocked')"
              :placeholder="t('faqAdmin.languageRequired')"
            />
          </AdminFormField>

          <AdminFormField :label="t('faqAdmin.page')" required :error="formErrors.page_id" :description="placementLocked ? t('faqAdmin.pageLocked') : ''">
            <Select v-model="faqForm.page_id" :disabled="placementLocked">
              <SelectTrigger class="w-full"><SelectValue :placeholder="t('faqAdmin.pageRequired')" /></SelectTrigger>
              <SelectContent>
                <SelectItem v-for="page in faqPageOptions" :key="page.value" :value="page.value">
                  {{ page.label }}
                </SelectItem>
              </SelectContent>
            </Select>
          </AdminFormField>

          <AdminFormField :label="t('faqAdmin.statusLabel')" required>
            <Select v-model="faqForm.status">
              <SelectTrigger class="w-full"><SelectValue /></SelectTrigger>
              <SelectContent>
                <SelectItem value="published">{{ t('faqAdmin.status.published') }}</SelectItem>
                <SelectItem value="draft">{{ t('faqAdmin.status.draft') }}</SelectItem>
              </SelectContent>
            </Select>
          </AdminFormField>

          <AdminFormField :label="t('faqAdmin.sortOrder')">
            <Input v-model.number="faqForm.order" type="number" min="0" max="9999" step="1" />
          </AdminFormField>
        </div>

        <DialogFooter>
          <Button type="button" variant="outline" @click="openModel = false">{{ t('common.cancel') }}</Button>
          <Button type="submit" :disabled="submitting">
            <LoaderCircle v-if="submitting" class="size-4 animate-spin" />
            {{ submitting ? t('common.saving') : t('common.save') }}
          </Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { translateAdmin as t } from '@/i18n'
import { computed } from 'vue'
import { LoaderCircle } from '@lucide/vue'
import type { LanguageOption } from '@/lib/languages'
import AdminFormField from '@/components/admin/AdminFormField.vue'
import FaqAnswerEditor from '@/components/admin/FaqAnswerEditor.vue'
import StorefrontLocaleSelect from '@/components/admin/StorefrontLocaleSelect.vue'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle
} from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Textarea } from '@/components/ui/textarea'
import type { FAQDialogMode, FAQForm, FAQFormErrors } from '@/composables/faq/useFaqEditor'

const props = withDefaults(defineProps<{
  open?: boolean
  dialogMode: FAQDialogMode
  faqForm: FAQForm
  formErrors: FAQFormErrors
  submitting?: boolean
  faqPageOptions: LanguageOption[]
  languageOptions: LanguageOption[]
  placementLocked?: boolean
}>(), {
  open: false,
  submitting: false,
  placementLocked: false
})

const emit = defineEmits<{
  (event: 'update:open', value: boolean): void
  (event: 'submit'): void
  (event: 'clear-error', key: keyof FAQForm): void
  (event: 'update-answer', value: string): void
}>()

const openModel = computed<boolean>({
  get: () => props.open,
  set: (value: boolean) => emit('update:open', value)
})

const isPlacementReadonly = computed(() => props.dialogMode === 'edit' || props.placementLocked)
</script>
