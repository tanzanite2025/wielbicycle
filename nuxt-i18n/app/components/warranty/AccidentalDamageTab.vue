<template>
  <section id="accidental-damage" class="support-section">
    <h2 class="support-section__title text-center mb-8 tz-text-primary">
      {{ t('warrantyAccidentalDamage.title') }}
    </h2>

    <div class="w-full max-w-none text-left space-y-10">
      <div v-if="publishedCrashReplacementPolicy" class="space-y-5">
        <PublishedWarrantyPolicyRichText
          :sections="publishedCrashReplacementPolicy.sections"
          anchor-id-prefix="crash-replacement-"
        />
        <NuxtLink
          :id="publishedCrashReplacementAnchors.has('crash-replacement-claim-process') ? undefined : 'crash-replacement-claim-process'"
          :to="localePath('/support/warranty/submit-warranty')"
          class="inline-flex scroll-mt-[calc(var(--tz-site-header-spacer-height)+1rem)] items-center gap-1 text-sm font-bold text-emerald-600 transition-colors hover:text-emerald-700"
        >
          {{ t('warrantyAccidentalDamage.sections.claimProcess.submitClaim') }}
        </NuxtLink>
      </div>
      <div v-else class="space-y-8">
         <div class="relative pl-12">
           <div class="absolute left-0 top-0 w-8 h-8 rounded-full tz-surface-panel border tz-border-subtle flex items-center justify-center tz-text-secondary font-bold text-sm shadow-md">1</div>
           <h3 class="tz-text-secondary font-bold text-lg mb-2 pt-0.5">
             {{ t('warrantyAccidentalDamage.sections.scope.title') }}
           </h3>
           <p class="tz-text-secondary text-sm leading-relaxed">
             {{ t('warrantyAccidentalDamage.sections.scope.body') }}
           </p>
         </div>

         <div class="relative pl-12">
           <div class="absolute left-0 top-0 w-8 h-8 rounded-full tz-surface-panel border tz-border-subtle flex items-center justify-center tz-text-secondary font-bold text-sm shadow-md">2</div>
           <h3 class="tz-text-secondary font-bold text-lg mb-2 pt-0.5">
             {{ t('warrantyAccidentalDamage.sections.productGroup.title') }}
           </h3>
           <p class="tz-text-secondary text-sm leading-relaxed">
             {{ t('warrantyAccidentalDamage.sections.productGroup.body') }}
           </p>
         </div>

         <div class="relative pl-12">
           <div class="absolute left-0 top-0 w-8 h-8 rounded-full tz-surface-panel border tz-border-subtle flex items-center justify-center tz-text-secondary font-bold text-sm shadow-md">3</div>
           <h3 class="tz-text-secondary font-bold text-lg mb-2 pt-0.5">
             {{ t('warrantyAccidentalDamage.sections.coverage.title') }}
           </h3>
           <ul class="space-y-2 tz-text-secondary text-sm leading-relaxed list-disc pl-4 marker:text-emerald-600/60">
             <li>{{ t('warrantyAccidentalDamage.sections.coverage.items.0') }}</li>
             <li>{{ t('warrantyAccidentalDamage.sections.coverage.items.1') }}</li>
           </ul>
         </div>

         <div class="relative pl-12">
           <div class="absolute left-0 top-0 w-8 h-8 rounded-full tz-surface-panel border tz-border-subtle flex items-center justify-center tz-text-secondary font-bold text-sm shadow-md">4</div>
           <h3 class="tz-text-secondary font-bold text-lg mb-2 pt-0.5">
             {{ t('warrantyAccidentalDamage.sections.conditions.title') }}
           </h3>
           <ul class="space-y-4 tz-text-secondary text-sm leading-relaxed list-decimal pl-4 marker:tz-text-muted">
             <li>{{ t('warrantyAccidentalDamage.sections.conditions.items.0') }}</li>
             <li>
               {{ t('warrantyAccidentalDamage.sections.conditions.items.1') }}
               <p class="mt-2 text-[14px] tz-surface-subtle p-2 rounded border tz-border-strong/5">
                 {{ t('warrantyAccidentalDamage.sections.conditions.note') }}
               </p>
             </li>
             <li>{{ t('warrantyAccidentalDamage.sections.conditions.items.2') }}</li>
           </ul>
         </div>

         <div class="relative pl-12">
           <div class="absolute left-0 top-0 w-8 h-8 rounded-full tz-surface-panel border tz-border-subtle flex items-center justify-center tz-text-secondary font-bold text-sm shadow-md">5</div>
           <h3 id="crash-replacement-claim-process" class="scroll-mt-[calc(var(--tz-site-header-spacer-height)+1rem)] tz-text-secondary font-bold text-lg mb-2 pt-0.5">
             {{ t('warrantyAccidentalDamage.sections.claimProcess.title') }}
           </h3>
           <ul class="space-y-3 tz-text-secondary text-sm leading-relaxed list-disc pl-4 marker:text-emerald-600/60">
             <li>{{ t('warrantyAccidentalDamage.sections.claimProcess.items.0') }}</li>
             <li>{{ t('warrantyAccidentalDamage.sections.claimProcess.items.1') }}</li>
             <li class="list-none -ml-4 mt-2">
               <NuxtLink :to="localePath('/support/warranty/submit-warranty')" class="inline-flex items-center gap-1 text-emerald-600 hover:text-emerald-700 font-bold transition-colors">
                 {{ t('warrantyAccidentalDamage.sections.claimProcess.submitClaim') }}
                 <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 7l5 5m0 0l-5 5m5-5H6" /></svg>
               </NuxtLink>
             </li>
           </ul>
         </div>
      </div>
      <PageFaq v-if="accidentalDamageFaq.items.length" :page-id="accidentalDamageFaq.pageId" :data="accidentalDamageFaq" heading-tag="h3" />
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, watch } from 'vue'
import { useI18n, useLocalePath } from '#imports'
import PageFaq from '~/components/PageFaq.vue'
import PublishedWarrantyPolicyRichText from '~/components/warranty/PublishedWarrantyPolicyRichText.vue'
import { usePageMessages } from '~/composables/usePageMessages'
import { usePublishedAccidentalDamageCrashReplacementPolicy } from '~/composables/usePublishedAccidentalDamageCrashReplacementPolicy'
import { normalizeRefundCancellationPolicy } from '~/composables/useRefundCancellationPolicy'
import { readCrashReplacementPolicyFaqAnswersFromPublishedSections } from '~/utils/readCrashReplacementPolicyFaqAnswersFromPublishedSections'
import { normalizeStorefrontLocaleCode } from '~/utils/storefrontLocales'

const { locale, t } = useI18n()
const localePath = useLocalePath()
const { loadPageMessages } = usePageMessages('warrantyAccidentalDamage')
const crashReplacementPolicyRequest = usePublishedAccidentalDamageCrashReplacementPolicy()

const [{ data: crashReplacementPolicyResponse }] = await Promise.all([
  crashReplacementPolicyRequest,
  loadPageMessages(locale.value),
])

const publishedCrashReplacementPolicy = computed(() => {
  const response = crashReplacementPolicyResponse.value
  const storefrontLocale = normalizeStorefrontLocaleCode(locale.value) || 'en'
  if (!response?.policy || response.fallback || response.locale !== storefrontLocale) return null
  const policy = normalizeRefundCancellationPolicy(response.policy)
  return policy.sections.length ? policy : null
})
const publishedCrashReplacementAnchors = computed(() => readCrashReplacementPolicyFaqAnswersFromPublishedSections(
  publishedCrashReplacementPolicy.value?.sections ?? [],
))

const policySectionsByFaqQuestion = {
  eligibleProducts: {
    anchor: 'eligible-products',
    question: () => t('warrantyAccidentalDamage.faqQuestions.eligibleProducts'),
    fallbackAnswer: () => t('warrantyAccidentalDamage.sections.productGroup.body'),
  },
  secondhandPurchase: {
    anchor: 'secondhand-purchase',
    question: () => t('warrantyAccidentalDamage.faqQuestions.secondhandPurchase'),
    fallbackAnswer: () => t('warrantyAccidentalDamage.sections.conditions.items.0'),
  },
  claimDeadline: {
    anchor: 'claim-deadline',
    question: () => t('warrantyAccidentalDamage.faqQuestions.claimDeadline'),
    fallbackAnswer: () => t('warrantyAccidentalDamage.sections.coverage.items.0'),
  },
  replacementDiscount: {
    anchor: 'replacement-discount',
    question: () => t('warrantyAccidentalDamage.faqQuestions.replacementDiscount'),
    fallbackAnswer: () => t('warrantyAccidentalDamage.sections.coverage.items.1'),
  },
  shippingAndTaxes: {
    anchor: 'shipping-and-taxes',
    question: () => t('warrantyAccidentalDamage.faqQuestions.shippingAndTaxes'),
    fallbackAnswer: () => t('warrantyAccidentalDamage.sections.conditions.items.2'),
  },
  returnDamagedProduct: {
    anchor: 'return-damaged-product',
    question: () => t('warrantyAccidentalDamage.faqQuestions.returnDamagedProduct'),
    fallbackAnswer: () => t('warrantyAccidentalDamage.sections.claimProcess.items.1'),
  },
  replacementWarranty: {
    anchor: 'replacement-warranty',
    question: () => t('warrantyAccidentalDamage.faqQuestions.replacementWarranty'),
    fallbackAnswer: () => t('warrantyAccidentalDamage.sections.conditions.note'),
  },
  reportReplacementIssue: {
    anchor: 'report-replacement-issue',
    question: () => t('warrantyAccidentalDamage.faqQuestions.reportReplacementIssue'),
    fallbackAnswer: () => t('warrantyAccidentalDamage.sections.conditions.items.1'),
  },
}

const accidentalDamageFaq = computed(() => {
  const publishedAnswers = publishedCrashReplacementPolicy.value && publishedCrashReplacementAnchors.value
  return {
    pageId: 'support-warranty-accidental-damage',
    title: t('faq.title'),
    items: Object.entries(policySectionsByFaqQuestion).flatMap(([questionKey, policySection]) => {
      const answer = publishedAnswers
        ? publishedAnswers.get('crash-replacement-' + policySection.anchor)
        : policySection.fallbackAnswer()
      return answer ? [{ id: questionKey, question: policySection.question(), answer }] : []
    }),
  }
})

watch(locale, (nextLocale) => {
  void loadPageMessages(nextLocale)
})

</script>
