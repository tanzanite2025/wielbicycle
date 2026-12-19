<template>
  <div class="tz-mobile-text-inset">
    <template v-if="activeTab === 'overview'">
      <h2 class="support-page__title">{{ t('supportShipping.title') }}</h2>
      <p class="support-page__intro">
        {{ t('supportShipping.intro') }}
      </p>

      <NuxtLink
        class="shipping-delivery-issues-link"
        :to="localePath('/support/shipping/delivery-issues')"
      >
        <span class="shipping-delivery-issues-link__copy">
          <strong>{{ t('support.nav.delivery-issues') }}</strong>
          <span>{{ t('support.nav.deliveryIssuesDescription') }}</span>
        </span>
        <Icon name="lucide:arrow-up-right" aria-hidden="true" />
      </NuxtLink>

      <section class="support-section">
        <h3 class="support-section__title">{{ t('supportShipping.sections.overview.title') }}</h3>
        <p class="support-section__body">
          {{ t('supportShipping.sections.overview.body') }}
        </p>
      </section>

      <section class="support-section">
        <h3 class="support-section__title">{{ t('supportShipping.sections.processing.title') }}</h3>
        <p class="support-section__body">
          {{ t('supportShipping.sections.processing.body') }}
        </p>
      </section>

      <section class="support-section">
        <h3 class="support-section__title">{{ t('supportShipping.sections.international.title') }}</h3>
        <p class="support-section__body">
          {{ t('supportShipping.sections.international.body') }}
        </p>
      </section>

      <section class="support-section">
        <h3 class="support-section__title">{{ t('supportShipping.sections.comingSoon.title') }}</h3>
        <p class="support-section__body">
          {{ t('supportShipping.sections.comingSoon.body') }}
        </p>
      </section>
    </template>

    <template v-else>
      <section class="shipping-delay-guidance">
        <h2 class="support-section__title">{{ t('support.nav.deliveryDelayTitle') }}</h2>
        <p class="support-section__body">{{ t('support.nav.deliveryDelayDescription') }}</p>
        <NuxtLink
          class="shipping-delay-guidance__contact"
          :to="localePath('/company/contact')"
        >
          {{ t('support.nav.deliveryDelayContact') }}
        </NuxtLink>
      </section>
      <WarrantyDamagedLostTab :contact-email="supportEmail" />
    </template>

  </div>
</template>

<script setup lang="ts">
import { computed, watch } from 'vue'
import { definePageMeta, useHead, useI18n, useLocalePath } from '#imports'
import WarrantyDamagedLostTab from '~/components/warranty/DamagedLostTab.vue'
import { usePageSubNavigationTab } from '~/composables/usePageSubNavigationTab'
import { useSiteSettings } from '~/composables/usePublicSettings'
import { usePageMessages } from '~/composables/usePageMessages'
import { shippingTabs } from '~/utils/pageSubNavigation'

definePageMeta({
  layout: 'support',
  footerLabelKey: 'support.nav.shipping',
  footerLabelFallback: 'Shipping and delivery',
  footerBadgeKey: 'support.nav.shippingBadge',
  footerBadgeFallback: 'Lost or damaged',
})

const { locale, t } = useI18n()
const localePath = useLocalePath()
const { loadPageMessages } = usePageMessages('supportShipping')
const { loadPageMessages: loadDeliveryIssueMessages } = usePageMessages('warrantyDamagedLost')
const { siteSettings } = useSiteSettings()
const { activeTab } = usePageSubNavigationTab({
  tabs: shippingTabs,
  basePath: '/support/shipping',
  defaultValue: 'overview',
})
const supportEmail = computed(() => siteSettings.value.contactEmail?.trim() || '')

await loadPageMessages(locale.value)
if (activeTab.value === 'delivery-issues') {
  await loadDeliveryIssueMessages(locale.value)
}

watch(locale, (nextLocale) => {
  void loadPageMessages(nextLocale)
  if (activeTab.value === 'delivery-issues') {
    void loadDeliveryIssueMessages(nextLocale)
  }
})

useHead(() => ({
  title: activeTab.value === 'delivery-issues'
    ? t('warrantyDamagedLost.title')
    : t('supportShipping.title'),
}))
</script>

<style scoped>
.support-page__title {
  margin: 0 0 0.75rem;
  font-size: var(--tz-type-page-title);
  line-height: 1.18;
  font-weight: 600;
  color: var(--tz-text-primary);
}

.support-page__intro {
  margin: 0 0 1.25rem;
  font-size: 0.95rem;
  color: var(--tz-text-secondary);
}

.support-section {
  margin-top: 1.75rem;
}

.support-section__title {
  margin: 0 0 0.5rem;
  font-size: var(--tz-type-section-title);
  line-height: 1.35;
  font-weight: 600;
  color: var(--tz-text-primary);
}

.support-section__body {
  margin: 0;
  font-size: 0.9rem;
  line-height: 1.6;
  color: var(--tz-text-secondary);
}

.shipping-delivery-issues-link {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  margin: 1.5rem 0 1.75rem;
  padding: 1rem 1.1rem;
  border: 1px solid color-mix(in srgb, var(--tz-site-accent) 28%, transparent);
  border-radius: 0.85rem;
  background: color-mix(in srgb, var(--tz-site-accent) 7%, transparent);
  color: var(--tz-text-primary);
  text-decoration: none;
  transition: border-color 0.18s ease, background-color 0.18s ease;
}

.shipping-delivery-issues-link:hover,
.shipping-delivery-issues-link:focus-visible {
  border-color: var(--tz-site-accent);
  background: color-mix(in srgb, var(--tz-site-accent) 12%, transparent);
}

.shipping-delivery-issues-link__copy {
  display: grid;
  gap: 0.25rem;
}

.shipping-delivery-issues-link__copy span {
  color: var(--tz-text-secondary);
  font-size: 0.875rem;
  line-height: 1.5;
}

.shipping-delivery-issues-link > :deep(svg) {
  width: 1.1rem;
  height: 1.1rem;
  flex: 0 0 auto;
  color: var(--tz-site-accent);
}

.shipping-delay-guidance {
  margin-bottom: 2rem;
}

.shipping-delay-guidance__contact {
  display: inline-flex;
  margin-top: 0.6rem;
  color: var(--tz-site-accent);
  font-size: 0.9rem;
  font-weight: 700;
  text-decoration: underline;
  text-underline-offset: 0.18em;
}
</style>
