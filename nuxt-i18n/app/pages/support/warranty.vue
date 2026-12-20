<template>
  <div class="support-warranty">
    <!-- SEO-friendly hidden H1 -->
    <h1 class="support-page__title support-page__title--sr-only">{{ warrantyPageTitle }}</h1>

    <!-- Tab Components -->
    <WarrantyWarrantyPolicyTab
      v-if="activeTab === 'warranty'"
      :contact-email="supportEmail"
    />
    
    <WarrantyAccidentalDamageTab
      v-if="activeTab === 'accidental-damage'"
    />
    
    <WarrantySubmitClaimTab
      v-if="activeTab === 'submit-warranty'"
    />

  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import WarrantyWarrantyPolicyTab from '~/components/warranty/WarrantyPolicyTab.vue'
import WarrantyAccidentalDamageTab from '~/components/warranty/AccidentalDamageTab.vue'
import WarrantySubmitClaimTab from '~/components/warranty/SubmitClaimTab.vue'
import { usePageSubNavigationTab } from '~/composables/usePageSubNavigationTab'
import { warrantyTabs } from '~/utils/pageSubNavigation'
import { useSiteSettings } from '~/composables/usePublicSettings'
import { useI18n } from '#imports'

definePageMeta({
  layout: 'support',
  footerLabelKey: 'support.nav.warrantyCoverage',
  footerLabelFallback: 'Warranty coverage',
})

const { t } = useI18n()
const tabs = warrantyTabs
const { siteSettings } = useSiteSettings()

const { activeTab } = usePageSubNavigationTab({
  tabs,
  basePath: '/support/warranty',
  defaultValue: 'warranty',
})
const warrantyPageTitle = computed(() => {
  if (activeTab.value === 'accidental-damage') return t('support.nav.accidentalDamage')
  if (activeTab.value === 'submit-warranty') return t('support.nav.submitWarranty')
  return t('support.nav.warrantyCoverage')
})
const supportEmail = computed(() => siteSettings.value.contactEmail?.trim() || '')

useHead(() => ({
  title: warrantyPageTitle.value,
}))
</script>

<style scoped>
.support-warranty {
  margin-top: 0;
}

.support-page__title {
  margin: 0 0 0.75rem;
  font-size: var(--tz-type-page-title);
  line-height: 1.18;
  font-weight: 600;
  color: var(--tz-text-primary);
}

.support-page__title--sr-only {
  position: absolute;
  width: 1px;
  height: 1px;
  padding: 0;
  margin: -1px;
  overflow: hidden;
  clip: rect(0, 0, 0, 0);
  white-space: nowrap;
  border-width: 0;
}
</style>
