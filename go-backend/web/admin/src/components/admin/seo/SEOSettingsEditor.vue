<template>
  <div class="space-y-4">
    <AdminPageHeader :title="title" :description="description">
      <template #actions>
        <Button variant="outline" as-child>
          <a :href="publicPageHref" target="_blank" rel="noreferrer">
            <ExternalLink class="size-4" />
            打开页面
          </a>
        </Button>
        <Button
          variant="outline"
          :disabled="currentDraft?.loading || currentDraft?.saving"
          @click="refreshHomeSEOMetadataForLocale(selectedLocale)"
        >
          <RefreshCw :class="['size-4', { 'animate-spin': currentDraft?.loading }]" />
          刷新
        </Button>
        <Button v-if="canEdit" :disabled="!canSaveCurrentLocale" @click="saveSelectedLanguageSEO">
          <LoaderCircle v-if="currentDraft?.saving" class="size-4 animate-spin" />
          <Save v-else class="size-4" />
          {{ currentDraft?.saving ? '保存中' : '保存当前语言' }}
        </Button>
      </template>
    </AdminPageHeader>

    <section class="space-y-4">
      <div>
        <p class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/60">SEO Defaults</p>
        <h2 class="mt-1 text-sm font-black">{{ sectionTitle }}</h2>
      </div>

      <AdminStorefrontLanguageDisplayCard
        :model-value="selectedLocale"
        :language-options="languageOptions"
        :loading="languagesLoading"
        :disabled="currentDraft?.saving"
        :aria-label="`${title} SEO 内容语言`"
        @update:model-value="selectedLocale = $event"
      />

      <p v-if="currentDraft?.loadFailed" role="alert" class="text-sm text-destructive">
        当前语言的 SEO 设置读取失败，请点击「刷新」重试。
      </p>
      <p v-if="unsavedLocaleCount" role="status" class="text-sm text-muted-foreground">
        {{ unsavedLocaleCount }} 种语言有未保存的修改
      </p>
      <div :key="selectedLocale" class="grid gap-4 rounded-2xl border bg-muted/20 p-4">
        <AdminFormField label="页面路由" description="首页路由固定为根路径，不能修改。">
          <div class="relative">
            <LockKeyhole class="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
            <Input :model-value="pageRoute" class="pl-9 font-mono" disabled />
          </div>
        </AdminFormField>
        <AdminFormField for-id="home-seo-meta-title" label="Meta 标题" description="页面没有单独设置标题时使用。">
          <Input
            id="home-seo-meta-title"
            :model-value="currentSettings.meta_title"
            maxlength="160"
            :disabled="fieldsDisabled"
            @update:model-value="editCurrentLocaleMetadataField('meta_title', String($event))"
          />
        </AdminFormField>
        <AdminFormField for-id="home-seo-meta-description" label="Meta 描述" description="页面没有单独设置描述时使用。">
          <Textarea
            id="home-seo-meta-description"
            :model-value="currentSettings.meta_description"
            maxlength="320"
            class="min-h-28"
            :disabled="fieldsDisabled"
            @update:model-value="editCurrentLocaleMetadataField('meta_description', String($event))"
          />
        </AdminFormField>
        <div v-if="selectedLocale === 'zh_cn' && canEdit">
          <Button :disabled="fieldsDisabled || !hasTranslationSource" @click="openHomeSEOTranslationPreview">
            <Languages class="size-4" />
            翻译为其他 {{ translationTargets.length }} 种语言
          </Button>
        </div>
      </div>
    </section>
    <SEOMetadataTranslationPreviewDialog
      v-if="translationSource"
      title="首页 SEO 翻译预览" draft-label="首页草稿"
      :source="translationSource"
      :target-languages="translationTargets"
      @close="translationSource = null"
      @confirm="fillHomeSEODraftsFromPreview"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { toast } from 'vue-sonner'
import { ExternalLink, Languages, LoaderCircle, LockKeyhole, RefreshCw, Save } from '@lucide/vue'
import SEOMetadataTranslationPreviewDialog from './SEOMetadataTranslationPreviewDialog.vue'
import AdminFormField from '@/components/admin/AdminFormField.vue'
import AdminPageHeader from '@/components/admin/AdminPageHeader.vue'
import AdminStorefrontLanguageDisplayCard from '@/components/admin/AdminStorefrontLanguageDisplayCard.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { useSupportedLanguages } from '@/composables/useSupportedLanguages'
import { storefrontHref } from '@/modules/seo/routes'
import { useAuthStore } from '@/stores/auth'
import type { SEOMetadataTranslationRow, SEOHomeApi, SEOSettings } from '@/modules/seo/types'
import { useHomeSEOMetadataLocaleDrafts } from '@/modules/seo/useHomeSEOMetadataLocaleDrafts'

const props = defineProps<{
  title: string
  description: string
  sectionTitle: string
  pageRoute?: string
  api: SEOHomeApi
}>()

const authStore = useAuthStore()
const canEdit = computed(() => authStore.hasPermission('seo:edit'))
const pageRoute = props.pageRoute || '/'
const publicPageHref = computed(() => storefrontHref(pageRoute))
const { languageOptions, defaultLocale, loading: languagesLoading, fetchLanguages } = useSupportedLanguages()
const selectedLocale = ref(defaultLocale.value)
const {
  currentDraft, currentSettings, unsavedLocaleCount, canSaveCurrentLocale,
  refreshHomeSEOMetadataForLocale, editCurrentLocaleMetadataField, saveCurrentLocaleMetadataChanges, applyConfirmedHomeSEOTranslations,
} = useHomeSEOMetadataLocaleDrafts(props.api, selectedLocale)
const fieldsDisabled = computed(() => !canEdit.value || !currentDraft.value?.saved || currentDraft.value.saving)
const translationSource = ref<SEOSettings | null>(null)
const translationTargets = computed(() => languageOptions.value.filter(language => language.value !== 'zh_cn'))
const hasTranslationSource = computed(() => Boolean(currentSettings.value.meta_title.trim() || currentSettings.value.meta_description.trim()))

function openHomeSEOTranslationPreview() {
  if (!fieldsDisabled.value && hasTranslationSource.value && selectedLocale.value === 'zh_cn') {
    translationSource.value = { ...currentSettings.value }
  }
}

function fillHomeSEODraftsFromPreview(rows: SEOMetadataTranslationRow[]) {
  if (!canEdit.value || !translationSource.value) return
  applyConfirmedHomeSEOTranslations(rows)
  translationSource.value = null
  toast.success(`已回填 ${rows.length} 种语言，可切换语言检查译文`)
}

async function saveSelectedLanguageSEO() {
  if (!canEdit.value) return
  try {
    if (await saveCurrentLocaleMetadataChanges()) toast.success('当前语言的 SEO 设置已保存')
  } catch (error) {
    console.error('Failed to save SEO settings:', error)
    toast.error('保存失败，当前语言的草稿已保留')
  }
}

watch(selectedLocale, refreshHomeSEOMetadataForLocale, { immediate: true })
onMounted(fetchLanguages)
</script>
