<template>
  <div class="flex h-full min-h-0 flex-col gap-3 overflow-hidden">
    <AdminPageHeader class="shrink-0" :title="t('nav.content-faqs')" :description="t('faqAdmin.description')">
      <template #actions>
        <Button variant="outline" :disabled="structureLoading || loading" @click="refreshFAQs()">
          {{ t('faqAdmin.retryRefresh') }}
        </Button>
        <Button v-if="hasPermission('faq:edit')" variant="outline" :disabled="structureLoading" @click="syncStorefrontRoutes">
          <RefreshCw class="size-4" :class="{ 'animate-spin': structureLoading }" />
          {{ t('faqAdmin.syncRoutes') }}
        </Button>
        <Button v-if="hasPermission('faq:create')" @click="showCreateDialog">
          <Plus class="size-4" />
          {{ t('faqAdmin.addFaq') }}
        </Button>
      </template>
    </AdminPageHeader>

    <div v-if="frontendPageDirectoryUnavailable || faqRefreshIncomplete" role="alert" class="flex shrink-0 items-center justify-between gap-3 rounded-lg border px-4 py-2 text-sm">
      {{ t(frontendPageDirectoryUnavailable ? 'faqAdmin.frontendDirectoryUnavailable' : 'faqAdmin.refreshIncomplete') }}
    </div>

    <details v-if="frontendMaintainedPages.length" class="shrink-0 rounded-lg border bg-card">
      <summary class="cursor-pointer px-4 py-2 text-sm font-semibold">
        {{ t('faqAdmin.frontendMaintainedPages', { count: frontendMaintainedPages.length }) }}
      </summary>
      <div class="max-h-[30vh] overflow-y-auto border-t px-4 py-2 text-sm">
        <p class="mb-2 text-muted-foreground">{{ t('faqAdmin.frontendContentLocation') }}</p>
        <ul class="divide-y">
          <li v-for="page in frontendMaintainedPages" :key="page.route_path" class="grid gap-1 py-2 md:grid-cols-2">
            <div>
              <strong>{{ page.title[adminLocale] }}</strong>
              <code class="block break-all text-muted-foreground">{{ page.route_path }}</code>
            </div>
            <code class="self-center break-all">{{ page.content_source }}</code>
          </li>
        </ul>
      </div>
    </details>

    <div class="shrink-0">
      <FAQFilterPanel
        :filters="filters"
        :page-filter-options="pageFilterOptions"
        :status-filter-options="statusFilterOptions"
        @apply="applyFilters"
        @reset="resetFilters"
      />
    </div>

    <AdminStorefrontLanguageDisplayCard
      :model-value="activeStructureLocale"
      :language-options="structureLocales"
      :disabled="loading || structureLoading"
      :loading="loading || structureLoading"
      class="shrink-0"
      @update:model-value="switchStructureLocale"
    />

    <FAQAccordionList
      class="min-h-0 flex-1"
      :loading="loading"
      :structure-loading="structureLoading"
      :faq-groups="faqGroups"
      :selected-faqs="selectedFAQs"
      :pagination="pagination"
      :has-permission="hasPermission"
      :is-selected="isSelected"
      :plain-text="plainTextFromHTML"
      :status-tone="statusTone"
      :status-name="statusName"
      :visibility-name="visibilityName"
      :visibility-tone="visibilityTone"
      :route-status-name="routeStatusName"
      :route-status-tone="routeStatusTone"
      :domain-name="domainName"
      @toggle-faq="toggleFAQ"
      @edit="showEditDialog"
      @delete="requestDelete"
      @batch-delete="requestBatchDelete"
      @edit-page="showPageDialog"
      @create-faq="openCreateFAQDialog"
    />

    <FAQEditorDialog
      v-model:open="dialogVisible"
      :dialog-mode="dialogMode"
      :faq-form="faqForm"
      :form-errors="formErrors"
      :submitting="submitting"
      :faq-page-options="faqPageOptions"
      :language-options="languageOptions"
      :placement-locked="placementLocked"
      @submit="submitForm"
      @clear-error="clearFieldError"
      @update-answer="updateFAQAnswer"
    />

    <FAQPageEditorDialog
      v-model:open="pageDialogVisible"
      :page-form="pageForm"
      :submitting="pageSubmitting"
      :locale-name="localeName"
      @submit="submitPageForm"
    />

    <AdminConfirmDialog
      v-model:open="confirmation.open"
      :title="confirmation.title"
      :description="confirmation.description"
      :confirm-label="confirmation.confirmLabel"
      :cancel-label="t('common.cancel')"
      destructive
      @confirm="executeConfirmedAction"
    />
  </div>
</template>

<script setup lang="ts">
import { translateAdmin as t } from '@/i18n'
import { Plus, RefreshCw } from '@lucide/vue'
import type { FAQStructurePage } from '@/lib/faqAdminPresentation'
import AdminConfirmDialog from '@/components/admin/AdminConfirmDialog.vue'
import AdminPageHeader from '@/components/admin/AdminPageHeader.vue'
import AdminStorefrontLanguageDisplayCard from '@/components/admin/AdminStorefrontLanguageDisplayCard.vue'
import FAQAccordionList from '@/components/admin/faq/FAQAccordionList.vue'
import FAQEditorDialog from '@/components/admin/faq/FAQEditorDialog.vue'
import FAQFilterPanel from '@/components/admin/faq/FAQFilterPanel.vue'
import FAQPageEditorDialog from '@/components/admin/faq/FAQPageEditorDialog.vue'
import { Button } from '@/components/ui/button'
import { useFaqAdmin } from '@/composables/useFaqAdmin'

const {
  adminLocale,
  frontendMaintainedPages,
  frontendPageDirectoryUnavailable,
  faqRefreshIncomplete,
  refreshFAQs,
  loading,
  structureLoading,
  faqGroups,
  activeStructureLocale,
  selectedFAQs,
  dialogVisible,
  dialogMode,
  submitting,
  placementLocked,
  pageDialogVisible,
  pageSubmitting,
  formErrors,
  filters,
  pagination,
  faqForm,
  pageForm,
  confirmation,
  statusFilterOptions,
  structureLocales,
  languageOptions,
  structurePageOptions,
  faqPageOptions,
  pageFilterOptions,
  hasPermission,
  localeName,
  statusName,
  statusTone,
  visibilityName,
  visibilityTone,
  routeStatusName,
  routeStatusTone,
  domainName,
  plainTextFromHTML,
  clearFieldError,
  updateFAQAnswer,
  switchStructureLocale,
  applyFilters,
  resetFilters,
  showCreateDialog,
  showEditDialog,
  submitForm,
  showPageDialog,
  submitPageForm,
  syncStorefrontRoutes,
  isSelected,
  toggleFAQ,
  requestDelete,
  requestBatchDelete,
  executeConfirmedAction
} = useFaqAdmin()

const openCreateFAQDialog = (page: FAQStructurePage): void => {
  showCreateDialog({ page })
}
</script>
