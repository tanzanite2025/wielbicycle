<template>
  <div class="refund-cancellation-page">
    <div class="refund-cancellation-page__content">
      <RefundCancellationPolicyContent />
    </div>
  </div>
</template>

<script setup lang="ts">
import { watch } from 'vue'
import { definePageMeta, useHead, useI18n } from '#imports'
import RefundCancellationPolicyContent from '~/components/RefundCancellationPolicyContent.vue'
import { usePageMessages } from '~/composables/usePageMessages'

definePageMeta({
  layout: 'support',
  footer: false,
  footerLabelKey: 'support.nav.refundCancellation',
  footerLabelFallback: 'Refunds, returns and cancellations',
})

const { locale, t } = useI18n()
const { loadPageMessages } = usePageMessages('refundCancellation')

await loadPageMessages(locale.value)
useHead(() => ({ title: t('refundCancellation.title') }))

watch(locale, (nextLocale) => {
  void loadPageMessages(nextLocale)
})

</script>

<style scoped>
.refund-cancellation-page {
  width: 100%;
  max-width: none;
  margin: 0 auto;
  padding: 0 16px;
}

@media (max-width: 767px) {
  .refund-cancellation-page {
    max-width: 100%;
    padding-inline: 0;
  }
}
</style>
