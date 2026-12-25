<template>
  <div class="space-y-4">
    <AdminPageHeader :title="t('shippingSupportContent.title')" :description="t('shippingSupportContent.description')">
      <template #actions>
        <Button :disabled="!canEdit || busy || loadError || activeVersion === undefined" @click="saveActiveShippingSupportTab">
          <LoaderCircle v-if="saving" class="size-4 animate-spin" />
          <Save v-else class="size-4" />
          {{ saving ? t('common.saving') : t('shippingSupportContent.saveTab', { tab: activeTabLabel }) }}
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
    <div v-if="loadError" class="flex items-center justify-between gap-3 rounded-md border border-destructive/40 p-3 text-sm" role="alert">
      <span>{{ t('shippingSupportContent.loadingFailed') }}</span>
      <Button type="button" variant="outline" size="sm" :disabled="busy" @click="retryContentLoad">{{ t('shippingSupportContent.retry') }}</Button>
    </div>

    <template v-if="!loadError">
      <div class="flex gap-2 border-b border-border" role="tablist" :aria-label="t('shippingSupportContent.title')">
        <button v-for="tab in tabs" :key="tab.id" type="button" role="tab" :aria-selected="activeTab === tab.id" :disabled="busy" class="border-b-2 px-4 py-2 text-sm font-medium" :class="activeTab === tab.id ? 'border-primary text-foreground' : 'border-transparent text-muted-foreground'" @click="selectShippingSupportTab(tab.id)">
          {{ t(tab.labelKey) }}
        </button>
      </div>
      <section role="tabpanel" class="space-y-3">
        <p class="text-sm text-muted-foreground">{{ t(activeTab === 'overview' ? 'shippingSupportContent.deliveryHelp' : 'shippingSupportContent.issuesHelp') }}</p>
        <p v-if="activeDraft?.translated" class="text-sm text-muted-foreground">{{ t('shippingSupportContent.translation.draftStatus') }}</p>
        <p v-else-if="activeTabStatus?.fallback" class="text-sm text-muted-foreground">{{ t('shippingSupportContent.fallback') }}</p>
        <Button v-if="canEdit && locale === 'zh_cn' && activeTabStatus && !activeTabStatus.fallback" type="button" variant="outline" size="sm" :disabled="busy || !activeContent.trim()" @click="openShippingSupportTabTranslation">
          <Languages class="size-4" />
          {{ t('shippingSupportContent.translation.start', { tab: activeTabLabel }) }}
        </Button>
        <RefundCancellationPolicyRichTextEditor :key="activeDraftKey" v-model="activeContent" :disabled="!canEdit || busy" :upload-image="shippingSupportContentApi.uploadImage" upload-spec-code="media_library_image" :aria-label="t('shippingSupportContent.editor')" @uploading-change="uploading = $event" />
        <div v-if="saveError" class="flex items-center justify-between gap-3 rounded-md border border-destructive/40 p-3 text-sm" role="alert">
          <span>{{ t(saveError) }}</span>
          <Button v-if="saveError === 'shippingSupportContent.translation.versionChanged'" type="button" variant="outline" size="sm" :disabled="busy" @click="reloadShippingSupportTabAfterConflict">
            {{ t('shippingSupportContent.translation.reloadAfterConflict') }}
          </Button>
        </div>
      </section>
    </template>
    <ShippingSupportTabTranslationReviewDialog
      v-if="translationSource"
      :tab="translationSource.tab"
      :tab-label="activeTabLabel"
      :source-html="translationSource.html"
      :locales-with-tab-drafts="localesWithCurrentShippingTabDrafts"
      @close="translationSource = null"
      @use-draft="loadShippingSupportTranslationDraft"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { isAxiosError } from 'axios'
import { toast } from 'vue-sonner'
import { Languages, LoaderCircle, Save } from '@lucide/vue'
import AdminPageHeader from '@/components/admin/AdminPageHeader.vue'
import AdminStorefrontLanguageDisplayCard from '@/components/admin/AdminStorefrontLanguageDisplayCard.vue'
import RefundCancellationPolicyRichTextEditor from '@/components/admin/settings/RefundCancellationPolicyRichTextEditor.vue'
import ShippingSupportTabTranslationReviewDialog from '@/components/admin/settings/ShippingSupportTabTranslationReviewDialog.vue'
import { Button } from '@/components/ui/button'
import { useAdminI18n } from '@/i18n'
import { STOREFRONT_SUPPORTED_LANGUAGES, buildLocalizedStorefrontLanguageOptions } from '@/lib/languages'
import { useAuthStore } from '@/stores/auth'
import shippingSupportContentApi, { type ShippingSupportContent, type ShippingSupportContentTab, type ShippingSupportContentTabStatus, type ShippingSupportTabTranslationPreview } from '@/api/shippingSupportContent'

const tabs: { id: ShippingSupportContentTab; labelKey: string }[] = [
  { id: 'overview', labelKey: 'shippingSupportContent.deliveryTab' },
  { id: 'delivery_issues', labelKey: 'shippingSupportContent.issuesTab' },
]
const authStore = useAuthStore()
const { locale: adminLocale, t } = useAdminI18n()
const languageOptions = computed(() => buildLocalizedStorefrontLanguageOptions(STOREFRONT_SUPPORTED_LANGUAGES, adminLocale.value))
const canEdit = computed(() => authStore.hasPermission('content:edit'))
const locale = ref('en')
const activeTab = ref<ShippingSupportContentTab>('overview')
const loading = ref(false)
const saving = ref(false)
const uploading = ref(false)
const loadError = ref(false)
const saveError = ref('')
const localeToRetry = ref('en')
const content = reactive<ShippingSupportContent>({ overview: '', delivery_issues: '', updated_at: '' })
const tabStatuses = ref<Partial<Record<ShippingSupportContentTab, ShippingSupportContentTabStatus>>>({})
const translationSource = ref<{ tab: ShippingSupportContentTab; html: string } | null>(null)
const tabDrafts = reactive(new Map<string, { html: string; version: string; translated: boolean }>())
const activeTabLabel = computed(() => t(tabs.find(tab => tab.id === activeTab.value)?.labelKey ?? 'shippingSupportContent.title'))
const activeTabStatus = computed(() => tabStatuses.value[activeTab.value])
const getShippingSupportTabDraftKey = (targetLocale: string, tab: ShippingSupportContentTab) => `${targetLocale}:${tab}`
const activeDraftKey = computed(() => getShippingSupportTabDraftKey(locale.value, activeTab.value))
const activeDraft = computed(() => tabDrafts.get(activeDraftKey.value))
const activeVersion = computed(() => activeDraft.value?.version ?? activeTabStatus.value?.version)
const localesWithCurrentShippingTabDrafts = computed(() => languageOptions.value
  .filter(language => tabDrafts.has(getShippingSupportTabDraftKey(language.value, activeTab.value)))
  .map(language => language.value))
const busy = computed(() => loading.value || saving.value || uploading.value)
const activeContent = computed({
  get: () => activeDraft.value?.html ?? content[activeTab.value],
  set: (html: string) => {
    const version = activeVersion.value
    if (version !== undefined) tabDrafts.set(activeDraftKey.value, { html, version, translated: activeDraft.value?.translated ?? false })
  },
})

const fetchContent = async (requestedLocale: string): Promise<void> => {
  loading.value = true
  loadError.value = false
  saveError.value = ''
  localeToRetry.value = requestedLocale
  try {
    const response = await shippingSupportContentApi.get(requestedLocale)
    Object.assign(content, response.content)
    tabStatuses.value = response.tabs ?? {}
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

function selectShippingSupportTab(tab: ShippingSupportContentTab) {
  activeTab.value = tab
  saveError.value = ''
}

function openShippingSupportTabTranslation() {
  if (!canEdit.value || locale.value !== 'zh_cn' || busy.value || !activeContent.value.trim() || activeTabStatus.value?.fallback) return
  translationSource.value = { tab: activeTab.value, html: activeContent.value }
}

async function loadShippingSupportTranslationDraft(preview: ShippingSupportTabTranslationPreview) {
  if (!canEdit.value || translationSource.value?.tab !== preview.tab) return
  const draftKey = getShippingSupportTabDraftKey(preview.target_locale, preview.tab)
  if (tabDrafts.has(draftKey)) return
  tabDrafts.set(draftKey, { html: preview.html, version: preview.expected_version, translated: true })
  translationSource.value = null
  await fetchContent(preview.target_locale)
}

async function reloadShippingSupportTabAfterConflict() {
  const draftKey = activeDraftKey.value
  await fetchContent(locale.value)
  if (!loadError.value) tabDrafts.delete(draftKey)
}

const saveActiveShippingSupportTab = async (): Promise<void> => {
  const version = activeVersion.value
  if (!canEdit.value || busy.value || version === undefined) return
  const tab = activeTab.value
  saving.value = true
  saveError.value = ''
  try {
    const saved = await shippingSupportContentApi.updateTab(locale.value, tab, activeContent.value, version)
    content[tab] = saved.html
    content.updated_at = saved.updated_at
    tabStatuses.value[tab] = { locale: saved.locale, fallback: false, version: saved.version }
    tabDrafts.delete(getShippingSupportTabDraftKey(saved.locale, tab))
    toast.success(t('shippingSupportContent.saved'))
  } catch (error) {
    saveError.value = isAxiosError(error) && error.response?.status === 409
      ? 'shippingSupportContent.translation.versionChanged'
      : 'shippingSupportContent.savingFailed'
  } finally {
    saving.value = false
  }
}

void fetchContent(locale.value)
</script>
