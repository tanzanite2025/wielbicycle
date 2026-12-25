<template>
  <div class="shipping-page tz-mobile-text-inset">
    <h2 class="support-page__title">{{ t('support.nav.shippingAndIssues') }}</h2>
    <ReusablePageSectionUnderlineTabs
      :tabs="localizedShippingTabs"
      :active-id="activeTab"
      :tab-list-label="t('support.nav.shippingAndIssues', 'Shipping and delivery issues')"
      @select="setActiveTab"
    />

    <section
      :id="activeShippingTabPanelId"
      class="shipping-page__tab-panel"
      role="tabpanel"
      :aria-labelledby="activeShippingTabId"
      tabindex="0"
    >
      <div v-if="shippingContentPending" class="shipping-page__load-error" role="status">
        {{ isChineseLocale ? '正在加载物流内容…' : 'Loading shipping content…' }}
      </div>
      <div v-else-if="shippingContentError" class="shipping-page__load-error" role="alert">
        <p>{{ isChineseLocale ? '物流内容暂时无法加载。' : 'Shipping content could not be loaded.' }}</p>
        <button type="button" :disabled="shippingContentPending" @click="retryShippingContent">
          {{ isChineseLocale ? '重试' : 'Retry' }}
        </button>
      </div>
      <SafeRichText
        v-else
        class="shipping-page__rich-text"
        :html="shippingContent[activeShippingContentTab]"
        v-bind="shippingContentLanguageAttributes"
      />
    </section>

  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { definePageMeta, useHead, useI18n } from '#imports'
import ReusablePageSectionUnderlineTabs from '~/components/ReusablePageSectionUnderlineTabs.vue'
import SafeRichText from '~/components/SafeRichText.vue'
import { useShippingSupportContent } from '~/composables/useShippingSupportContent'
import { usePageSubNavigationTab } from '~/composables/usePageSubNavigationTab'
import type { PageSubNavigationTab } from '~/utils/pageSubNavigationData'
import { isSimplifiedChineseStorefrontLocale } from '~/utils/storefrontLocales'

definePageMeta({
  layout: 'support',
  footerLabelKey: 'support.nav.shippingAndIssues',
  footerLabelFallback: 'Shipping and delivery issues',
  footerBadgeKey: 'support.nav.shippingBadge',
  footerBadgeFallback: 'Lost or damaged',
})

const { locale, t } = useI18n()
const { content: shippingContent, tabStatuses, pending: shippingContentPending, error: shippingContentError, retry: retryShippingContent } = useShippingSupportContent()
const isChineseLocale = computed(() => isSimplifiedChineseStorefrontLocale(locale.value))
const shippingTabs = [
  { id: 'overview', labelKey: 'support.nav.shippingTabDelivery', fallback: 'Delivery' },
  { id: 'delivery-issues', labelKey: 'support.nav.shippingTabIssues', fallback: 'Issues' },
] as const satisfies readonly PageSubNavigationTab[]
const { activeTab, setActiveTab } = usePageSubNavigationTab({
  tabs: shippingTabs,
  basePath: '/support/shipping',
  defaultValue: 'overview',
  syncWithUrl: false,
})
const localizedShippingTabs = computed(() => shippingTabs.map(tab => ({
  id: tab.id,
  label: t(tab.labelKey, tab.fallback),
  tabId: `shipping-tab-${tab.id}`,
  panelId: `shipping-tab-panel-${tab.id}`,
})))
const activeShippingTabId = computed(() => `shipping-tab-${activeTab.value}`)
const activeShippingTabPanelId = computed(() => `shipping-tab-panel-${activeTab.value}`)
const activeShippingContentTab = computed(() => activeTab.value === 'overview' ? 'overview' : 'delivery_issues')
const shippingContentLanguageAttributes = computed(() => {
  const status = tabStatuses.value?.[activeShippingContentTab.value]
  return status?.fallback && status.locale === 'en' && locale.value !== 'en' ? { lang: 'en-US', dir: 'ltr' } : {}
})

useHead(() => ({
  title: activeTab.value === 'delivery-issues'
    ? t('support.nav.delivery-issues')
    : t('support.nav.shippingAndIssues'),
}))
</script>

<style scoped>
.support-page__title {
  margin: 0 0 0.75rem;
  font-size: var(--tz-type-page-title);
  line-height: 1.18;
  font-weight: 600;
  color: var(--tz-text-primary);
  text-align: center;
}

.shipping-page :deep(.reusable-page-section-underline-tabs__tab) {
  font-size: 1rem;
}

.shipping-page__rich-text {
  margin-top: 1.75rem;
  color: var(--tz-text-secondary);
  font-size: 0.9rem;
  line-height: 1.6;
}

.shipping-page__load-error {
  margin-top: 1.75rem;
  text-align: center;
  color: var(--tz-text-secondary);
}

.shipping-page__load-error button {
  margin-top: 0.75rem;
  color: var(--tz-site-accent);
  font-weight: 700;
  text-decoration: underline;
  text-underline-offset: 0.18em;
}
</style>
