<template>
  <section id="accidental-damage" class="support-section">
    <h2 class="support-section__title text-center mb-8 tz-text-primary">
      {{ t('warrantyAccidentalDamage.title') }}
    </h2>

    <div class="w-full max-w-none text-left space-y-10">
      <div class="space-y-8">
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
      <PageFaq :page-id="accidentalDamageFaq.pageId" :data="accidentalDamageFaq" heading-tag="h3" />
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, watch } from 'vue'
import { useI18n, useLocalePath } from '#imports'
import PageFaq from '~/components/PageFaq.vue'
import { usePageMessages } from '~/composables/usePageMessages'

const { locale, t } = useI18n()
const localePath = useLocalePath()
const { loadPageMessages } = usePageMessages('warrantyAccidentalDamage')

await loadPageMessages(locale.value)

const policySectionsByFaqQuestion = {
  eligibleProducts: 'productGroup.body',
  secondhandPurchase: 'conditions.items.0',
  claimDeadline: 'coverage.items.0',
  replacementDiscount: 'coverage.items.1',
  shippingAndTaxes: 'conditions.items.2',
  returnDamagedProduct: 'claimProcess.items.1',
  replacementWarranty: 'conditions.note',
  reportReplacementIssue: 'conditions.items.1',
}

const accidentalDamageFaq = computed(() => ({
  pageId: 'support-warranty-accidental-damage',
  title: t('faq.title'),
  items: Object.entries(policySectionsByFaqQuestion).map(([questionKey, policySection]) => ({
    id: questionKey,
    question: t(`warrantyAccidentalDamage.faqQuestions.${questionKey}`),
    answer: t(`warrantyAccidentalDamage.sections.${policySection}`),
  })),
}))

watch(locale, (nextLocale) => {
  void loadPageMessages(nextLocale)
})

</script>
