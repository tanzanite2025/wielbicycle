<template>
  <Dialog v-model:open="openModel">
    <DialogContent size="xl" mobile-height="available" class="flex h-[min(90dvh,56rem)] flex-col gap-0 overflow-hidden p-0" @open-auto-focus.prevent>
      <form class="flex min-h-0 min-w-0 flex-1 flex-col" @submit.prevent="$emit('submit')">
        <DialogHeader class="shrink-0 border-b px-5 py-4 pr-14">
          <DialogTitle>{{ dialogMode === 'create' ? t('faqAdmin.addFaq') : t('faqAdmin.editFaq') }}</DialogTitle>
          <DialogDescription>{{ t('faqAdmin.editorDescription') }}</DialogDescription>
        </DialogHeader>

        <div class="min-h-0 min-w-0 flex-1 space-y-5 overflow-y-auto px-5 py-4">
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

          <div class="grid min-w-0 gap-4 sm:grid-cols-2">
            <AdminFormField
              :label="t('faqAdmin.language')"
              required
              :error="formErrors.locale"
              :description="isLanguageReadonly ? t('faqAdmin.languageLocked') : ''"
            >
              <StorefrontLocaleSelect
                v-model="faqForm.locale"
                :language-options="languageOptions"
                :disabled="isLanguageReadonly"
                :locked="isLanguageReadonly"
                :locked-title="t('faqAdmin.languageLocked')"
                :placeholder="t('faqAdmin.languageRequired')"
              />
            </AdminFormField>

            <AdminFormField class="min-w-0" :label="t('faqAdmin.page')" :required="!placementLocked" :error="formErrors.page_id">
              <p v-if="placementLocked" class="flex min-w-0 items-start gap-2 rounded-lg border bg-muted/30 px-3 py-2 text-sm">
                <LockKeyhole class="mt-0.5 size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
                <span class="min-w-0 [overflow-wrap:anywhere]">{{ boundPageLabel }}</span>
              </p>
              <Select v-else v-model="faqForm.page_id">
                <SelectTrigger :aria-label="t('faqAdmin.page')" class="min-h-10 whitespace-normal text-left data-[size=default]:h-auto [&>svg]:shrink-0">
                  <SelectValue class="min-w-0 [overflow-wrap:anywhere]" :placeholder="t('faqAdmin.pageRequired')" />
                </SelectTrigger>
                <SelectContent position="popper" align="start" class="w-(--reka-select-trigger-width)">
                  <SelectItem v-for="page in faqPageOptions" :key="page.value" :value="page.value" class="whitespace-normal [overflow-wrap:anywhere]">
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

        </div>

        <DialogFooter class="mx-0 mb-0 shrink-0 flex-row justify-end">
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
import { LoaderCircle, LockKeyhole } from '@lucide/vue'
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

const isLanguageReadonly = computed(() => props.dialogMode === 'edit' || props.placementLocked)
const boundPageLabel = computed(() => props.faqPageOptions.find(page => page.value === props.faqForm.page_id)?.label || props.faqForm.page_id)
</script>
