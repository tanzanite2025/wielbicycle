<template>
  <div class="refund-cancellation-page">
    <h1 class="sr-only">{{ t('refundCancellation.title') }}</h1>

    <div class="refund-cancellation-page__content">
      <RefundCancellationPolicyContent />
      <p class="refund-cancellation-page__delivery-link">
        <NuxtLink :to="localePath('/support/shipping/delivery-issues')">
          {{ t('support.nav.delivery-issues') }}
        </NuxtLink>
      </p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { watch } from 'vue'
import { useHead, definePageMeta, useI18n, useLocalePath } from '#imports'
import RefundCancellationPolicyContent from '~/components/RefundCancellationPolicyContent.vue'
import { usePageMessages } from '~/composables/usePageMessages'

definePageMeta({
  layout: 'support',
  footer: false,
  footerLabelKey: 'support.nav.refundCancellation',
  footerLabelFallback: 'Refunds and cancellations',
})

const { locale, t } = useI18n()
const localePath = useLocalePath()
const { loadPageMessages } = usePageMessages('refundCancellation')

await loadPageMessages(locale.value)

watch(locale, (nextLocale) => {
  void loadPageMessages(nextLocale)
})

useHead(() => ({
  title: t('refundCancellation.title'),
}))
</script>

<style scoped>
.refund-cancellation-page {
  width: 100%;
  max-width: none;
  margin: 0 auto;
  padding: 0 16px;
}

.refund-cancellation-page__delivery-link {
  margin: 1.5rem 0 0;
  padding: 0.9rem 1rem;
  border: 1px solid var(--tz-border-subtle);
  border-radius: 0.65rem;
  background: var(--tz-surface-card);
  color: var(--tz-text-secondary);
  font-size: 0.9rem;
  line-height: 1.6;
}

.refund-cancellation-page__delivery-link a {
  color: var(--tz-site-accent);
  font-weight: 700;
  text-decoration: underline;
  text-underline-offset: 0.18em;
}

@media (max-width: 767px) {
  .refund-cancellation-page {
    max-width: 100%;
    padding-inline: 0;
  }
}
</style>
