<template>
  <div class="space-y-4">
    <AdminPageHeader :title="t('analyticsSettings.title')" :description="t('analyticsSettings.description')">
      <template #actions>
        <Button variant="outline" :disabled="loading || saving" @click="load">
          <RefreshCw :class="['size-4', loading ? 'animate-spin': '']" />
          {{ t('analyticsSettings.refresh') }}
        </Button>
        <Button v-if="canEdit" :disabled="loading || saving" @click="save">
          <LoaderCircle v-if="saving" class="size-4 animate-spin" />
          <Save v-else class="size-4" />
          {{ saving ? t('analyticsSettings.saving') : t('analyticsSettings.save') }}
        </Button>
      </template>
    </AdminPageHeader>

    <section class="rounded-2xl border bg-muted/20 p-4">
      <div class="mb-4">
        <p class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/60">{{ t('analyticsSettings.tracking') }}</p>
        <h2 class="mt-1 text-sm font-black">{{ t('analyticsSettings.identifiers') }}</h2>
      </div>

      <div class="grid gap-4 md:grid-cols-2">
        <AdminFormField label="Google Analytics" :description="t('analyticsSettings.googleAnalyticsDescription')">
          <Input v-model="form.google_analytics" maxlength="128" :placeholder="t('analyticsSettings.googleAnalyticsPlaceholder')" :disabled="!canEdit || loading" />
        </AdminFormField>
        <AdminFormField label="Google Tag Manager" :description="t('analyticsSettings.tagManagerDescription')">
          <Input v-model="form.google_tag_manager" maxlength="128" :placeholder="t('analyticsSettings.tagManagerPlaceholder')" :disabled="!canEdit || loading" />
        </AdminFormField>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { toast } from 'vue-sonner'
import { LoaderCircle, RefreshCw, Save } from '@lucide/vue'
import AdminFormField from '@/components/admin/AdminFormField.vue'
import AdminPageHeader from '@/components/admin/AdminPageHeader.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { useAuthStore } from '@/stores/auth'
import { analyticsApi } from '@/modules/analytics/api'
import type { AnalyticsSettings } from '@/modules/analytics/types'
import { useAdminI18n } from '@/i18n'

const { t } = useAdminI18n()
const authStore = useAuthStore()
const canEdit = authStore.hasPermission('analytics:edit')
const loading = ref(false)
const saving = ref(false)
const form = reactive<AnalyticsSettings>({
  google_analytics: '',
  google_tag_manager: '',
})

const applySettings = (settings: AnalyticsSettings) => {
  Object.assign(form, {
    google_analytics: settings.google_analytics || '',
    google_tag_manager: settings.google_tag_manager || '',
  })
}

const load = async () => {
  loading.value = true
  try {
    applySettings(await analyticsApi.get())
  } catch (error) {
    console.error('Failed to load analytics settings:', error)
    toast.error(t('analyticsSettings.loadFailed'))
  } finally {
    loading.value = false
  }
}

const save = async () => {
  if (!canEdit) return
  saving.value = true
  try {
    applySettings(await analyticsApi.update({ ...form, locale: 'en' }))
    toast.success(t('analyticsSettings.saved'))
  } catch (error) {
    console.error('Failed to save analytics settings:', error)
    toast.error(t('analyticsSettings.saveFailed'))
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>
