<template>
  <Dialog :open="open" @update:open="emit('update:open', $event)">
    <DialogContent size="xl" mobile-height="available" class="max-h-[92dvh] overflow-y-auto p-0" @open-auto-focus.prevent>
      <form @submit.prevent="emit('submit')">
        <DialogHeader class="border-b px-5 py-4 pr-12">
          <DialogTitle>{{ mode === 'create' ? t('contentManagement.editor.addTitle') : t('contentManagement.editor.editTitle') }}</DialogTitle>
          <DialogDescription>{{ t('contentManagement.editor.description') }}</DialogDescription>
        </DialogHeader>

        <div class="space-y-7 px-5 py-5">
          <section class="grid gap-4 border-t border-dashed pt-6 first:border-t-0 first:pt-0 lg:grid-cols-[170px_minmax(0,1fr)]">
            <div>
              <h3 class="text-sm font-black tracking-tighter uppercase text-foreground">{{ t('contentManagement.editor.contentSection') }}</h3>
              <p class="mt-1 text-[14px] font-black uppercase tracking-widest text-muted-foreground/60">
                {{ t('contentManagement.editor.contentSectionDescription') }}
              </p>
            </div>
            <div class="min-w-0">
              <div class="grid gap-4 md:grid-cols-[minmax(0,2fr)_minmax(150px,0.7fr)]">
                <AdminFormField :label="t('contentManagement.table.title')" required :error="errors.title">
                  <Input v-model="form.title" :placeholder="t('contentManagement.editor.titlePlaceholder')" @input="emit('clear-error', 'title')" />
                </AdminFormField>
                <AdminFormField
                  :label="t('contentManagement.filters.language')"
                  required
                  :error="errors.locale"
                  :description="mode === 'edit' ? t('contentManagement.editor.languageLockedDescription') : ''"
                >
                  <StorefrontLocaleSelect
                    v-model="form.locale"
                    :language-options="languageOptions"
                    :disabled="mode === 'edit'"
                    :locked="mode === 'edit'"
                    :locked-title="t('contentManagement.editor.languageLocked')"
                  />
                </AdminFormField>
                <AdminFormField :label="t('contentManagement.editor.slug')" required :error="errors.slug" class="md:col-span-2">
                  <Input v-model="form.slug" :placeholder="t('contentManagement.editor.slugPlaceholder')" @input="emit('clear-error', 'slug')" />
                </AdminFormField>
                <AdminFormField :label="t('contentManagement.editor.excerpt')" class="md:col-span-2">
                  <Textarea v-model="form.excerpt" class="min-h-24" :placeholder="t('contentManagement.editor.excerptPlaceholder')" />
                </AdminFormField>
                <AdminFormField :label="t('contentManagement.editor.markdownContent')" class="md:col-span-2">
                  <Textarea
                    v-model="form.content"
                    class="min-h-80 resize-y font-mono text-[14px] leading-6"
                    :placeholder="t('contentManagement.editor.contentPlaceholder')"
                  />
                </AdminFormField>
              </div>
            </div>
          </section>

          <section class="grid gap-4 border-t border-dashed pt-6 first:border-t-0 first:pt-0 lg:grid-cols-[170px_minmax(0,1fr)]">
            <div>
              <h3 class="text-sm font-black tracking-tighter uppercase text-foreground">{{ t('contentManagement.editor.publishingSection') }}</h3>
              <p class="mt-1 text-[14px] font-black uppercase tracking-widest text-muted-foreground/60">
                {{ t('contentManagement.editor.publishingSectionDescription') }}
              </p>
            </div>
            <div class="min-w-0">
              <div class="grid gap-4 md:grid-cols-2">
                <AdminFormField :label="t('contentManagement.filters.status')" required>
                  <Select v-model="form.status">
                    <SelectTrigger class="w-full"><SelectValue /></SelectTrigger>
                    <SelectContent>
                      <SelectItem value="draft">{{ t('contentManagement.status.draft') }}</SelectItem>
                      <SelectItem value="published">{{ t('contentManagement.status.published') }}</SelectItem>
                      <SelectItem value="archived">{{ t('contentManagement.status.archived') }}</SelectItem>
                    </SelectContent>
                  </Select>
                </AdminFormField>
                <AdminFormField :label="t('contentManagement.editor.featuredImage')">
                  <div class="relative">
                    <ImageIcon class="pointer-events-none absolute left-2.5 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
                    <Input v-model="form.featured_image" class="pl-9" :placeholder="t('contentManagement.editor.imageUrlPlaceholder')" />
                  </div>
                </AdminFormField>
                <AdminFormField :label="t('contentManagement.editor.tags')" class="md:col-span-2">
                  <Input v-model="form.tags" :placeholder="t('contentManagement.editor.tagsPlaceholder')" />
                </AdminFormField>
                <AdminFormField :label="t('contentManagement.editor.categories')" class="md:col-span-2">
                  <div v-if="categories.length" class="grid gap-2 sm:grid-cols-2">
                    <label
                      v-for="category in categories"
                      :key="category.id"
                      class="flex items-center gap-2 rounded-md border px-3 py-2 text-sm"
                    >
                      <Checkbox
                        :model-value="form.category_ids.includes(category.id)"
                        @update:model-value="toggleCategory(category.id, $event)"
                      />
                      <span>{{ category.name }}</span>
                      <span class="ml-auto text-[14px] text-muted-foreground">{{ category.slug }}</span>
                    </label>
                  </div>
                  <p v-else class="text-sm text-muted-foreground">{{ t('contentManagement.editor.noCategories') }}</p>
                </AdminFormField>
              </div>
            </div>
          </section>

        </div>

        <DialogFooter class="sticky bottom-0 mx-0 mb-0 rounded-b-lg border-t bg-background px-5 py-4">
          <Button type="button" variant="outline" @click="emit('update:open', false)">{{ t('common.cancel') }}</Button>
          <Button type="submit" :disabled="submitting">
            <LoaderCircle v-if="submitting" class="size-4 animate-spin" />
            {{ submitting ? t('common.saving') : t('contentManagement.editor.saveArticle') }}
          </Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { Image as ImageIcon, LoaderCircle } from '@lucide/vue'
import type { LanguageOption } from '@/lib/languages'
import AdminFormField from '@/components/admin/AdminFormField.vue'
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
import { Checkbox } from '@/components/ui/checkbox'
import type { BlogCategory, ContentDialogMode, ContentFormErrors, ContentPostForm } from '@/modules/content/contentTypes'
import { useAdminI18n } from '@/i18n'

const props = withDefaults(defineProps<{
  open?: boolean
  mode?: ContentDialogMode
  form: ContentPostForm
  errors?: ContentFormErrors
  submitting?: boolean
  languageOptions?: LanguageOption[]
  categories?: BlogCategory[]
}>(), {
  open: false,
  mode: 'create',
  errors: () => ({}),
  submitting: false,
  languageOptions: () => [],
  categories: () => []
})

const { t } = useAdminI18n()

const emit = defineEmits<{
  (event: 'update:open', value: boolean): void
  (event: 'submit'): void
  (event: 'clear-error', key: string): void
}>()

const toggleCategory = (categoryID: number, checked: boolean | 'indeterminate'): void => {
  if (checked === true && !props.form.category_ids.includes(categoryID)) {
    props.form.category_ids.push(categoryID)
    return
  }
  if (checked !== true) {
    props.form.category_ids = props.form.category_ids.filter((id) => id !== categoryID)
  }
}
</script>

