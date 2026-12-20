<template>
  <div class="space-y-4">
    <AdminPageHeader :title="t('shippingSupportContent.title')" :description="t('shippingSupportContent.description')">
      <template #actions>
        <Button :disabled="!canEdit || busy || loadError" @click="saveContent">
          <LoaderCircle v-if="saving" class="size-4 animate-spin" />
          <Save v-else class="size-4" />
          {{ saving ? t('common.saving') : t('common.save') }}
        </Button>
      </template>
    </AdminPageHeader>

    <AdminStorefrontLanguageDisplayCard
      :model-value="locale"
      :language-options="languageOptions"
      :disabled="busy"
      :loading="loading || saving"
      :aria-label="t('shippingSupportContent.language')"
      @update:model-value="changeLocale"
    />
    <p v-if="fallback" class="text-sm text-muted-foreground">{{ t('shippingSupportContent.fallback') }}</p>
    <div v-if="loadError" class="flex items-center justify-between gap-3 rounded-md border border-destructive/40 p-3 text-sm" role="alert">
      <span>{{ t('shippingSupportContent.loadingFailed') }}</span>
      <Button type="button" variant="outline" size="sm" :disabled="busy" @click="retryContentLoad">{{ t('shippingSupportContent.retry') }}</Button>
    </div>

    <template v-if="!loadError">
      <div class="flex gap-2 border-b border-border" role="tablist" :aria-label="t('shippingSupportContent.title')">
        <button v-for="tab in tabs" :key="tab.id" type="button" role="tab" :aria-selected="activeTab === tab.id" :disabled="busy" class="border-b-2 px-4 py-2 text-sm font-medium" :class="activeTab === tab.id ? 'border-primary text-foreground' : 'border-transparent text-muted-foreground'" @click="activeTab = tab.id">
          {{ t(tab.labelKey) }}
        </button>
      </div>
      <section role="tabpanel" class="space-y-3">
        <p class="text-sm text-muted-foreground">{{ t(activeTab === 'overview' ? 'shippingSupportContent.deliveryHelp' : 'shippingSupportContent.issuesHelp') }}</p>
        <RefundCancellationPolicyRichTextEditor v-model="activeContent" :disabled="!canEdit || busy" :upload-image="shippingSupportContentApi.uploadImage" upload-spec-code="media_library_image" :aria-label="t('shippingSupportContent.editor')" @uploading-change="uploading = $event" />
        <div v-if="saveError" class="flex items-center justify-between gap-3 rounded-md border border-destructive/40 p-3 text-sm" role="alert">
          <span>{{ t('shippingSupportContent.savingFailed') }}</span>
        </div>
      </section>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { toast } from 'vue-sonner'
import { LoaderCircle, Save } from '@lucide/vue'
import AdminPageHeader from '@/components/admin/AdminPageHeader.vue'
import AdminStorefrontLanguageDisplayCard from '@/components/admin/AdminStorefrontLanguageDisplayCard.vue'
import RefundCancellationPolicyRichTextEditor from '@/components/admin/settings/RefundCancellationPolicyRichTextEditor.vue'
import { Button } from '@/components/ui/button'
import { useAdminI18n } from '@/i18n'
import { STOREFRONT_SUPPORTED_LANGUAGES, buildLocalizedStorefrontLanguageOptions } from '@/lib/languages'
import { useAuthStore } from '@/stores/auth'
import shippingSupportContentApi, { type ShippingSupportContent } from '@/api/shippingSupportContent'

type ShippingSupportTab = 'overview' | 'delivery_issues'
const tabs: { id: ShippingSupportTab; labelKey: string }[] = [
  { id: 'overview', labelKey: 'shippingSupportContent.deliveryTab' },
  { id: 'delivery_issues', labelKey: 'shippingSupportContent.issuesTab' },
]
const authStore = useAuthStore()
const { locale: adminLocale, t } = useAdminI18n()
const languageOptions = computed(() => buildLocalizedStorefrontLanguageOptions(STOREFRONT_SUPPORTED_LANGUAGES, adminLocale.value))
const canEdit = computed(() => authStore.hasPermission('content:edit'))
const locale = ref('en')
const activeTab = ref<ShippingSupportTab>('overview')
const loading = ref(false)
const saving = ref(false)
const uploading = ref(false)
const fallback = ref(false)
const loadError = ref(false)
const saveError = ref(false)
const localeToRetry = ref('en')
const content = reactive<ShippingSupportContent>({ overview: '', delivery_issues: '', updated_at: '' })
const busy = computed(() => loading.value || saving.value || uploading.value)
const activeContent = computed({
  get: () => content[activeTab.value],
  set: (value: string) => { content[activeTab.value] = value },
})

const fetchContent = async (requestedLocale: string): Promise<void> => {
  loading.value = true
  loadError.value = false
  localeToRetry.value = requestedLocale
  try {
    const response = await shippingSupportContentApi.get(requestedLocale)
    Object.assign(content, response.content)
    fallback.value = response.fallback
    locale.value = requestedLocale
    localeToRetry.value = requestedLocale
  } catch {
    loadError.value = true
  } finally {
    loading.value = false
  }
}

const retryContentLoad = async (): Promise<void> => {
  if (!busy.value) await fetchContent(localeToRetry.value)
}

const changeLocale = async (nextLocale: string): Promise<void> => {
  if (nextLocale !== locale.value && !busy.value) await fetchContent(nextLocale)
}

const saveContent = async (): Promise<void> => {
  if (!canEdit.value || busy.value) return
  saving.value = true
  saveError.value = false
  try {
    const response = await shippingSupportContentApi.update(locale.value, content)
    Object.assign(content, response.content)
    fallback.value = false
    toast.success(t('shippingSupportContent.saved'))
  } catch {
    saveError.value = true
  } finally {
    saving.value = false
  }
}

void fetchContent(locale.value)
</script>
