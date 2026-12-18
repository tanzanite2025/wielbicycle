<template>
  <Dialog v-model:open="openModel">
    <DialogContent size="md" class="max-h-[90dvh] overflow-y-auto" @open-auto-focus.prevent>
      <form class="space-y-5" @submit.prevent="$emit('submit')">
        <DialogHeader>
          <DialogTitle>{{ t('faqAdmin.pageEditTitle') }}</DialogTitle>
          <DialogDescription>{{ t('faqAdmin.pageEditorDescription') }}</DialogDescription>
        </DialogHeader>

        <div class="grid gap-4 sm:grid-cols-2">
          <AdminFormField :label="t('faqAdmin.pageId')" required>
            <Input v-model="pageForm.page_id" disabled class="font-mono" />
          </AdminFormField>
          <AdminFormField :label="t('faqAdmin.language')" required>
            <Input :model-value="localeName(pageForm.locale)" disabled />
          </AdminFormField>
          <AdminFormField :label="t('faqAdmin.pageTitle')" required>
            <Input v-model="pageForm.title" :placeholder="t('faqAdmin.pageTitleExample')" />
          </AdminFormField>
          <AdminFormField :label="t('faqAdmin.routePath')">
            <Input
              :model-value="pageForm.route_path"
              readonly
              aria-readonly="true"
              class="cursor-default font-mono text-muted-foreground"
              placeholder="/support/payment"
            />
          </AdminFormField>
          <AdminFormField :label="t('faqAdmin.domainLabel')">
            <Input v-model="pageForm.domain" placeholder="support / products / guides / company" />
          </AdminFormField>
          <AdminFormField :label="t('faqAdmin.sortOrder')">
            <Input v-model.number="pageForm.sort_order" type="number" min="0" step="1" />
          </AdminFormField>
          <AdminFormField :label="t('faqAdmin.statusLabel')" required>
            <Select v-model="pageForm.status">
              <SelectTrigger class="w-full"><SelectValue /></SelectTrigger>
              <SelectContent>
                <SelectItem value="active">{{ t('faqAdmin.status.active') }}</SelectItem>
                <SelectItem value="hidden">{{ t('faqAdmin.status.hidden') }}</SelectItem>
              </SelectContent>
            </Select>
          </AdminFormField>
        </div>

        <AdminFormField :label="t('faqAdmin.subtitle')">
          <Textarea v-model="pageForm.subtitle" class="min-h-20" :placeholder="t('faqAdmin.subtitleExample')" />
        </AdminFormField>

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
import AdminFormField from '@/components/admin/AdminFormField.vue'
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
import type { FAQPageForm } from '@/composables/faq/useFaqStructure'

const props = withDefaults(defineProps<{
  open?: boolean
  pageForm: FAQPageForm
  submitting?: boolean
  localeName: (locale?: string | null) => string
}>(), {
  open: false,
  submitting: false
})

const emit = defineEmits<{
  (event: 'update:open', value: boolean): void
  (event: 'submit'): void
}>()

const openModel = computed<boolean>({
  get: () => props.open,
  set: (value: boolean) => emit('update:open', value)
})
</script>
