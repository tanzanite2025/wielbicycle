<template>
  <section aria-labelledby="category-detail-heading" class="min-w-0 rounded-2xl border bg-card">
    <div class="flex flex-wrap items-start justify-between gap-4 border-b p-4 sm:p-5">
      <div class="min-w-0 space-y-1">
        <h2 id="category-detail-heading" class="break-words text-lg font-bold">{{ category.title }}</h2>
        <p class="break-words text-sm text-muted-foreground">{{ languageLabel }} · ID {{ category.id }}<template v-if="hierarchyLabel"> · {{ hierarchyLabel }}</template></p>
        <a v-if="category.href" :href="category.href" target="_blank" rel="noreferrer" class="inline-flex max-w-full items-center gap-1 text-sm text-primary hover:underline">
          <span class="break-all">{{ category.routePath }}</span><ExternalLink class="size-3.5 shrink-0" />
        </a>
      </div>
      <div class="flex items-center gap-2">
        <span v-if="unsavedLocaleCount && !saving" role="status" class="text-sm text-muted-foreground">{{ unsavedLocaleCount }} 种语言未保存</span>
        <Button v-if="canEdit" type="button" :disabled="!unsavedLocaleCount || saving" @click="emit('save')">
          <LoaderCircle v-if="saving" class="size-4 animate-spin" /><Save v-else class="size-4" />
          {{ saving ? '保存中' : '保存当前分类的全部语言' }}
        </Button>
        <span v-else class="text-sm text-muted-foreground">只读</span>
      </div>
    </div>
    <fieldset :disabled="!canEdit || saving" class="min-w-0 space-y-4 p-4 sm:p-5">
      <AdminFormField label="Meta 标题" for-id="category-seo-title">
        <Input id="category-seo-title" :model-value="fields.meta_title" maxlength="160" placeholder="搜索结果标题" @update:model-value="emit('edit', 'meta_title', String($event))" />
      </AdminFormField>
      <AdminFormField label="Meta 描述" for-id="category-seo-description">
        <Textarea id="category-seo-description" :model-value="fields.meta_description" maxlength="320" class="min-h-24" placeholder="搜索结果摘要" @update:model-value="emit('edit', 'meta_description', String($event))" />
      </AdminFormField>
      <AdminFormField label="分类导语">
        <ProductDescriptionEditor :model-value="fields.intro" placeholder="请输入分类导语" :disabled="!canEdit || saving" @update:model-value="emit('edit', 'intro', $event)" />
      </AdminFormField>
      <Button v-if="category.locale === 'zh_cn' && canEdit" type="button" variant="outline"
        :disabled="saving || !(fields.meta_title.trim() || fields.meta_description.trim())" @click="emit('previewTranslations')">
        <Languages class="size-4" />翻译为其他 {{ translationTargetCount }} 种语言
      </Button>
    </fieldset>
  </section>
</template>

<script setup lang="ts">
import { ExternalLink, Languages, LoaderCircle, Save } from '@lucide/vue'
import AdminFormField from '@/components/admin/AdminFormField.vue'
import ProductDescriptionEditor from '@/components/admin/product/ProductDescriptionEditor.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import type { CategorySEOChanges, SEOResourceItem } from '@/modules/seo/types'

defineProps<{
  category: SEOResourceItem
  languageLabel: string
  hierarchyLabel: string
  fields: Required<CategorySEOChanges>
  unsavedLocaleCount: number
  translationTargetCount: number
  saving: boolean
  canEdit: boolean
}>()
const emit = defineEmits<{
  edit: [field: keyof CategorySEOChanges, value: string]
  save: []
  previewTranslations: []
}>()
</script>
