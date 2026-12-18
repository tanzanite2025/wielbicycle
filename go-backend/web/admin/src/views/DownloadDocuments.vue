<template>
  <div class="space-y-6">
    <AdminPageHeader :title="t('downloadDocuments.title')" :description="t('downloadDocuments.description')">
      <template #actions>
        <Button variant="outline" :disabled="loading" @click="loadDocuments">{{ t('downloadDocuments.refresh') }}</Button>
        <Button :disabled="saving" @click="openCreateForm">{{ t('downloadDocuments.addDocument') }}</Button>
      </template>
    </AdminPageHeader>

    <div class="grid gap-4 md:grid-cols-[1fr_180px_180px_auto]">
      <Input v-model="filters.search" :placeholder="t('downloadDocuments.searchPlaceholder')" @keyup.enter="loadDocuments" />
      <AdminFilterSelect v-model="filters.locale" :label="t('downloadDocuments.language')" :options="localeFilterOptions" />
      <AdminFilterSelect v-model="filters.status" :label="t('downloadDocuments.status')" :options="statusFilterOptions" />
      <Button variant="outline" @click="loadDocuments">{{ t('downloadDocuments.filter') }}</Button>
    </div>

    <div v-if="errorMessage" class="rounded-lg border border-destructive/30 bg-destructive/5 p-4 text-sm text-destructive">
      {{ errorMessage }}
    </div>

    <div class="overflow-x-auto rounded-xl border bg-card">
      <table class="w-full min-w-[920px] text-sm">
        <thead class="border-b bg-muted/40 text-left">
          <tr>
            <th class="px-4 py-3">{{ t('downloadDocuments.document') }}</th>
            <th class="px-4 py-3">{{ t('downloadDocuments.languageAndCategory') }}</th>
            <th class="px-4 py-3">{{ t('downloadDocuments.file') }}</th>
            <th class="px-4 py-3">{{ t('downloadDocuments.status') }}</th>
            <th class="px-4 py-3 text-right">{{ t('downloadDocuments.actions') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="document in documents" :key="document.id" class="border-b last:border-0">
            <td class="px-4 py-3">
              <div class="font-semibold">{{ document.title }}</div>
              <div class="mt-1 max-w-[28rem] truncate text-xs text-muted-foreground">{{ document.summary || t('downloadDocuments.noSummary') }}</div>
            </td>
            <td class="px-4 py-3">
              <div>{{ localeName(document.locale) }}</div>
              <div class="text-xs text-muted-foreground">{{ document.category }}</div>
            </td>
            <td class="px-4 py-3 font-mono text-xs">#{{ document.file_asset_id }}</td>
            <td class="px-4 py-3">
              <Badge :variant="document.status === 'published' ? 'default' : 'secondary'">{{ statusLabel(document.status) }}</Badge>
            </td>
            <td class="px-4 py-3 text-right">
              <div class="flex justify-end gap-2">
                <Button size="sm" variant="outline" @click="openEditForm(document)">{{ t('downloadDocuments.edit') }}</Button>
                <Button size="sm" variant="outline" @click="togglePublishedStatus(document)">
                  {{ document.status === 'published' ? t('downloadDocuments.archive') : t('downloadDocuments.publish') }}
                </Button>
                <Button size="sm" variant="ghost" class="text-destructive" @click="removeDocument(document)">{{ t('downloadDocuments.delete') }}</Button>
              </div>
            </td>
          </tr>
          <tr v-if="!loading && documents.length === 0">
            <td colspan="5" class="px-4 py-12 text-center text-muted-foreground">{{ t('downloadDocuments.empty') }}</td>
          </tr>
        </tbody>
      </table>
    </div>

    <Dialog :open="formOpen" @update:open="formOpen = $event">
      <DialogContent class="max-w-2xl">
        <DialogHeader>
          <DialogTitle>{{ editingDocument ? t('downloadDocuments.editTitle') : t('downloadDocuments.addDocument') }}</DialogTitle>
          <DialogDescription>{{ t('downloadDocuments.dialogDescription') }}</DialogDescription>
        </DialogHeader>
        <div class="grid gap-4 py-2">
          <div class="grid gap-2">
            <Label for="download-document-title">{{ t('downloadDocuments.titleField') }}</Label>
            <Input id="download-document-title" v-model="form.title" />
          </div>
          <div class="grid gap-2">
            <Label for="download-document-summary">{{ t('downloadDocuments.summary') }}</Label>
            <Textarea id="download-document-summary" v-model="form.summary" rows="3" />
          </div>
          <div class="grid gap-4 md:grid-cols-3">
            <div class="grid gap-2">
              <Label for="download-document-category">{{ t('downloadDocuments.category') }}</Label>
              <Input id="download-document-category" v-model="form.category" :placeholder="t('downloadDocuments.categoryExample')" />
            </div>
            <div class="grid gap-2">
              <Label for="download-document-locale">{{ t('downloadDocuments.language') }}</Label>
              <StorefrontLocaleSelect id="download-document-locale" v-model="form.locale" :language-options="languageOptions" :placeholder="t('downloadDocuments.selectLanguage')" />
            </div>
            <div class="grid gap-2">
              <Label for="download-document-version">{{ t('downloadDocuments.version') }}</Label>
              <Input id="download-document-version" v-model="form.version" placeholder="2026.1" />
            </div>
          </div>
          <div class="grid gap-2">
            <Label for="download-document-scope">{{ t('downloadDocuments.applicableScope') }}</Label>
            <Input id="download-document-scope" v-model="form.applicable_scope" :placeholder="t('downloadDocuments.scopeExample')" />
          </div>
          <div class="grid gap-2">
            <Label for="download-document-file">{{ t('downloadDocuments.pdfFile') }}</Label>
            <Input id="download-document-file" type="file" accept="application/pdf,.pdf" @change="handleFileChange" />
            <p class="text-xs text-muted-foreground">{{ form.file_asset_id ? t('downloadDocuments.currentFile', { mediaId: form.file_asset_id }) : t('downloadDocuments.pdfFileHelp') }}</p>
          </div>
          <div class="grid gap-2 md:max-w-[180px]">
            <Label for="download-document-sort-order">{{ t('downloadDocuments.sortOrder') }}</Label>
            <Input id="download-document-sort-order" v-model.number="form.sort_order" type="number" min="0" />
          </div>
        </div>
        <DialogFooter>
          <Button variant="outline" @click="formOpen = false">{{ t('common.cancel') }}</Button>
          <Button :disabled="saving" @click="saveDocument">{{ saving ? t('common.saving') : t('common.save') }}</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import AdminPageHeader from '@/components/admin/AdminPageHeader.vue'
import AdminFilterSelect from '@/components/admin/AdminFilterSelect.vue'
import StorefrontLocaleSelect from '@/components/admin/StorefrontLocaleSelect.vue'
import axios from '@/utils/axios'
import downloadDocumentsApi, { type DownloadDocumentRecord } from '@/api/downloadDocuments'
import { useSupportedLanguages } from '@/composables/useSupportedLanguages'
import { useAdminI18n } from '@/i18n'

const documents = ref<DownloadDocumentRecord[]>([])
const loading = ref(false)
const saving = ref(false)
const errorMessage = ref('')
const formOpen = ref(false)
const editingDocument = ref<DownloadDocumentRecord | null>(null)
const selectedFile = ref<File | null>(null)
const filters = reactive({ search: '', locale: 'all', status: 'all' })
const form = reactive({
  title: '', summary: '', category: '', locale: 'en', version: '', applicable_scope: '', file_asset_id: 0, sort_order: 0,
})
const supportedLanguages = useSupportedLanguages()
const { locale, t } = useAdminI18n()
const languageOptions = computed(() => supportedLanguages.enabledLanguages.value.map((language) => ({
  label: locale.value === 'en-US'
    ? language.name || language.code
    : language.native_name || language.name || language.code,
  value: language.code,
})))
const localeFilterOptions = computed(() => [
  { label: t('downloadDocuments.allLanguages'), value: 'all' },
  ...languageOptions.value,
])
const statusFilterOptions = computed(() => [
  { label: t('downloadDocuments.allStatuses'), value: 'all' },
  { label: t('downloadDocuments.draft'), value: 'draft' },
  { label: t('downloadDocuments.published'), value: 'published' },
  { label: t('downloadDocuments.archived'), value: 'archived' },
])

const localeName = (code: string): string => {
  const language = supportedLanguages.enabledLanguages.value.find((item) => item.code === code)
  if (!language) return code
  return locale.value === 'en-US'
    ? language.name || language.code
    : language.native_name || language.name || language.code
}

const statusLabel = (status: DownloadDocumentRecord['status']): string => ({
  draft: t('downloadDocuments.draft'),
  published: t('downloadDocuments.published'),
  archived: t('downloadDocuments.archived'),
})[status]

const resetForm = () => {
  Object.assign(form, { title: '', summary: '', category: '', locale: 'en', version: '', applicable_scope: '', file_asset_id: 0, sort_order: 0 })
  selectedFile.value = null
  editingDocument.value = null
}

const loadDocuments = async () => {
  loading.value = true
  errorMessage.value = ''
  try {
    const response = await downloadDocumentsApi.list({ ...filters, page: 1, page_size: 100 })
    documents.value = response.documents || []
  } catch {
    errorMessage.value = t('downloadDocuments.loadFailed')
  } finally {
    loading.value = false
  }
}

const openCreateForm = () => { resetForm(); formOpen.value = true }

const openEditForm = (document: DownloadDocumentRecord) => {
  editingDocument.value = document
  Object.assign(form, {
    title: document.title, summary: document.summary, category: document.category, locale: document.locale,
    version: document.version, applicable_scope: document.applicable_scope, file_asset_id: document.file_asset_id, sort_order: document.sort_order,
  })
  selectedFile.value = null
  formOpen.value = true
}

const handleFileChange = (event: Event) => {
  selectedFile.value = (event.target as HTMLInputElement).files?.[0] || null
}

const uploadSelectedPDFDocument = async (): Promise<number> => {
  if (!selectedFile.value) return form.file_asset_id
  const payload = new FormData()
  payload.append('file', selectedFile.value)
  payload.append('media_type', 'document')
  const response = await axios.post('/api/admin/media/uploads/content', payload)
  return Number(response.data?.data?.asset?.id || response.data?.asset?.id || 0)
}

const saveDocument = async () => {
  if (!form.title.trim() || !form.category.trim()) {
    errorMessage.value = t('downloadDocuments.titleAndCategoryRequired')
    return
  }
  saving.value = true
  errorMessage.value = ''
  try {
    const fileAssetID = await uploadSelectedPDFDocument()
    if (!fileAssetID) {
      errorMessage.value = t('downloadDocuments.selectPdfFirst')
      return
    }
    const payload = { ...form, file_asset_id: fileAssetID }
    if (editingDocument.value) await downloadDocumentsApi.update(editingDocument.value.id, payload)
    else await downloadDocumentsApi.create(payload)
    formOpen.value = false
    await loadDocuments()
  } catch {
    errorMessage.value = t('downloadDocuments.saveFailed')
  } finally {
    saving.value = false
  }
}

const togglePublishedStatus = async (document: DownloadDocumentRecord) => {
  try {
    await downloadDocumentsApi.updateStatus(document.id, document.status === 'published' ? 'archived' : 'published')
    await loadDocuments()
  } catch {
    errorMessage.value = t('downloadDocuments.statusUpdateFailed')
  }
}

const removeDocument = async (document: DownloadDocumentRecord) => {
  if (!window.confirm(t('downloadDocuments.confirmDelete', { title: document.title }))) return
  try {
    await downloadDocumentsApi.remove(document.id)
    await loadDocuments()
  } catch {
    errorMessage.value = t('downloadDocuments.deleteFailed')
  }
}

onMounted(() => { void loadDocuments() })
</script>
