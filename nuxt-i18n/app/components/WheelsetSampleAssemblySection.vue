<template>
  <div class="wheelset-policy-flow">
    <article class="wheelset-guide-step">
      <div class="wheelset-guide-step__number">1</div>
      <div class="wheelset-guide-step__content">
        <h2 class="wheelset-guide-step__title">
          {{ t('guidesWheelsetBuyersSample.professional.title') }}
        </h2>
        <p class="wheel-building-service-scope">
          {{ t('guidesWheelsetBuyersSample.professional.finishedWheelsetStandard') }}
        </p>
        <p class="wheelset-guide-step__body">
          {{ t('guidesWheelsetBuyersSample.professional.body') }}
        </p>

        <aside class="wheelset-guide-panel wheelset-guide-panel--notice wheelset-service-area-notice mb-4" role="note">
          <strong>
            <span class="wheelset-service-area-notice__title wheelset-service-area-notice__title--desktop">{{ t('guidesWheelsetBuyersSample.serviceArea.title') }}</span>
            <span class="wheelset-service-area-notice__title wheelset-service-area-notice__title--mobile">{{ t('guidesWheelsetBuyersSample.serviceArea.mobileTitle') }}</span>
            <QuickBuyLocalizedHelpQuestionMarkDialog
              v-if="isMobileServiceAreaNotice"
              :title="t('guidesWheelsetBuyersSample.serviceArea.title')"
              :content="t('guidesWheelsetBuyersSample.serviceArea.body')"
              :close-label="t('common.close')"
              show-mobile-backdrop
            />
          </strong>
          <p class="hidden md:block">{{ t('guidesWheelsetBuyersSample.serviceArea.body') }}</p>
        </aside>

        <h3 class="wheel-building-service-fee-title">
          {{ t('guidesWheelsetBuyersSample.professional.feeTitle') }}
        </h3>
        <div class="wheelset-guide-panel-grid">
          <section class="wheelset-guide-panel wheel-building-service-fee-card" aria-labelledby="custom-wheel-building-professional-fee">
            <h4 id="custom-wheel-building-professional-fee" class="font-semibold">
              {{ t('guidesWheelsetBuyersSample.professional.comparison.professionalGrade') }}
            </h4>
            <dl class="wheel-building-service-fee-card__details">
              <div><dt>{{ t('guidesWheelsetBuyersSample.professional.comparison.sameSideTensionDifference') }}</dt><dd><bdi dir="ltr">≤ {{ numberFormatter.format(15) }} kgf</bdi></dd></div>
              <div><dt>{{ t('guidesWheelsetBuyersSample.professional.comparison.stressRelief') }}</dt><dd>{{ t('guidesWheelsetBuyersSample.professional.comparison.threeCycles') }}</dd></div>
              <div><dt>{{ t('guidesWheelsetBuyersSample.professional.comparison.centerOffset') }}</dt><dd><bdi dir="ltr">≤ {{ numberFormatter.format(0.5) }} mm</bdi></dd></div>
              <div><dt>{{ t('guidesWheelsetBuyersSample.professional.comparison.labor') }}</dt><dd class="wheel-building-service-fee-card__amount"><bdi>{{ yuanFormatter.format(200) }}</bdi></dd></div>
            </dl>
            <p class="wheel-building-service-fee-card__checks">
              {{ t('guidesWheelsetBuyersSample.professional.comparison.sharedChecks', { limit: numberFormatter.format(0.2) }) }}
            </p>
          </section>
          <section class="wheelset-guide-panel wheel-building-service-fee-card" aria-labelledby="custom-wheel-building-race-fee">
            <h4 id="custom-wheel-building-race-fee" class="font-semibold">
              {{ t('guidesWheelsetBuyersSample.professional.comparison.raceGrade') }}
            </h4>
            <dl class="wheel-building-service-fee-card__details">
              <div><dt>{{ t('guidesWheelsetBuyersSample.professional.comparison.sameSideTensionDifference') }}</dt><dd><bdi dir="ltr">≤ {{ numberFormatter.format(10) }} kgf</bdi></dd></div>
              <div><dt>{{ t('guidesWheelsetBuyersSample.professional.comparison.stressRelief') }}</dt><dd>{{ t('guidesWheelsetBuyersSample.professional.comparison.untilStable') }}</dd></div>
              <div><dt>{{ t('guidesWheelsetBuyersSample.professional.comparison.centerOffset') }}</dt><dd><bdi dir="ltr">≤ {{ numberFormatter.format(0.2) }} mm</bdi></dd></div>
              <div><dt>{{ t('guidesWheelsetBuyersSample.professional.comparison.labor') }}</dt><dd class="wheel-building-service-fee-card__amount"><bdi>{{ yuanFormatter.format(300) }}</bdi></dd></div>
            </dl>
            <p class="wheel-building-service-fee-card__checks">
              {{ t('guidesWheelsetBuyersSample.professional.comparison.sharedChecks', { limit: numberFormatter.format(0.2) }) }}
            </p>
          </section>
        </div>
        <aside class="wheelset-guide-panel wheelset-guide-panel--notice wheel-building-service-fee-note" role="note">
          <p>{{ t('guidesWheelsetBuyersSample.professional.feeBody') }}</p>
        </aside>
      </div>
    </article>

    <article class="wheelset-guide-step">
      <div class="wheelset-guide-step__number">2</div>
      <div class="wheelset-guide-step__content">
        <h2 class="wheelset-guide-step__title">
          {{ t('guidesWheelsetBuyersSample.process.title') }}
        </h2>
        <div class="wheelset-guide-panel-grid">
          <div class="wheelset-guide-panel">
            <strong>{{ t('guidesWheelsetBuyersSample.process.shipping.title') }}</strong>
            <p>{{ t('guidesWheelsetBuyersSample.process.shipping.body') }}</p>
          </div>
          <div class="wheelset-guide-panel">
            <strong>{{ t('guidesWheelsetBuyersSample.process.confirmation.title') }}</strong>
            <p>{{ t('guidesWheelsetBuyersSample.process.confirmation.body') }}</p>
          </div>
          <div class="wheelset-guide-panel wheelset-assembly-process-panel">
            <strong>{{ t('guidesWheelsetBuyersSample.process.assembly.title') }}</strong>
            <p>{{ t('guidesWheelsetBuyersSample.process.assembly.body') }}</p>
            <div class="wheelset-assembly-details">
              <TechnicalTensionAssemblyProcessSection />
            </div>
            <button
              type="button"
              aria-haspopup="dialog"
              class="wheelset-guide-button wheelset-guide-button--solid wheel-building-quality-guide-button"
              @click="openWheelBuildingQualityDialog($event)"
            >
              {{ t('guidesWheelsetBuyersSample.process.assembly.viewAssemblySteps') }}
            </button>
          </div>
          <div class="wheelset-guide-panel">
            <strong>{{ t('guidesWheelsetBuyersSample.process.delivery.title') }}</strong>
            <p>{{ t('guidesWheelsetBuyersSample.process.delivery.body') }}</p>
          </div>
        </div>
      </div>
    </article>

    <section
      id="wheelset-custom-tension-guidance"
      class="wheelset-custom-tension-guidance"
      aria-labelledby="wheel-building-spoke-tension-heading"
    >
      <TechnicalTensionSection />
    </section>

    <article class="wheelset-guide-step">
      <div class="wheelset-guide-step__number">3</div>
      <div class="wheelset-guide-step__content">
        <h2 class="wheelset-guide-step__title">
          {{ t('guidesWheelsetBuyersSample.scope.title') }}
        </h2>
        <div class="wheelset-guide-panel-grid">
          <div class="wheelset-guide-panel">
            <strong>{{ t('guidesWheelsetBuyersSample.scope.acceptedTitle') }}</strong>
            <p>{{ t('guidesWheelsetBuyersSample.scope.acceptedBody') }}</p>
          </div>
          <div class="wheelset-guide-panel">
            <strong>{{ t('guidesWheelsetBuyersSample.scope.spareSpokesTitle') }}</strong>
            <p>{{ t('guidesWheelsetBuyersSample.scope.spareSpokesBody') }}</p>
          </div>
          <div class="wheelset-guide-panel">
            <strong>{{ t('guidesWheelsetBuyersSample.scope.importantTitle') }}</strong>
            <ul>
              <li v-for="(item, index) in scopeItems" :key="index">
                {{ rt(item) }}
              </li>
            </ul>
          </div>
        </div>
      </div>
    </article>

    <article class="wheelset-guide-step">
      <div class="wheelset-guide-step__number">4</div>
      <div class="wheelset-guide-step__content">
        <h2 class="wheelset-guide-step__title">
          {{ t('guidesWheelsetBuyersSample.ownBuild.title') }}
        </h2>
        <i18n-t keypath="guidesWheelsetBuyersSample.ownBuild.body" tag="p" scope="global" class="wheelset-guide-step__body">
          <template #holePatterns>
            <NuxtLink :to="localePath('/company/about/hole-patterns')" class="underline underline-offset-2">
              {{ t('guidesWheelsetBuyersSample.ownBuild.holePatterns') }}
            </NuxtLink>
          </template>
          <template #tensionRanges>
            <NuxtLink to="#wheelset-custom-tension-guidance" class="underline underline-offset-2">
              {{ t('guidesWheelsetBuyersSample.ownBuild.tensionRanges') }}
            </NuxtLink>
          </template>
        </i18n-t>
      </div>
    </article>

    <article class="wheelset-guide-step">
      <div class="wheelset-guide-step__number">5</div>
      <div class="wheelset-guide-step__content">
        <h2 class="wheelset-guide-step__title">
          {{ t('guidesWheelsetBuyersSample.customBuilds.title') }}
        </h2>

        <div class="wheelset-supported-build-options">
          <section class="wheelset-supported-build-option">
            <h3>{{ t('guidesWheelsetBuyersSample.customBuilds.pairedWheelset.title') }}</h3>

            <section class="wheelset-supported-build-variant">
              <h4>{{ t('guidesWheelsetBuyersSample.customBuilds.mullet.title') }}</h4>
              <p class="wheelset-guide-step__body">
                {{ t('guidesWheelsetBuyersSample.customBuilds.mullet.body') }}
              </p>
              <div class="wheelset-guide-panel-grid wheelset-guide-panel-grid--two">
                <div class="wheelset-guide-panel">
                  <strong>{{ t('guidesWheelsetBuyersSample.customBuilds.mullet.frontTitle') }}</strong>
                  <p>{{ t('guidesWheelsetBuyersSample.customBuilds.mullet.frontBody') }}</p>
                </div>
                <div class="wheelset-guide-panel">
                  <strong>{{ t('guidesWheelsetBuyersSample.customBuilds.mullet.rearTitle') }}</strong>
                  <p>{{ t('guidesWheelsetBuyersSample.customBuilds.mullet.rearBody') }}</p>
                </div>
              </div>
            </section>

            <section class="wheelset-supported-build-variant">
              <h4>{{ t('guidesWheelsetBuyersSample.customBuilds.mixedRim.title') }}</h4>
              <WheelsetMixedRimSection />
            </section>
          </section>

          <section class="wheelset-supported-build-option">
            <h3>{{ t('guidesWheelsetBuyersSample.customBuilds.singleWheel.title') }}</h3>
            <p class="wheelset-guide-step__body">
              {{ t('guidesWheelsetBuyersSample.customBuilds.singleWheel.body') }}
            </p>
            <div class="wheelset-guide-panel">
              <strong>{{ t('guidesWheelsetBuyersSample.customBuilds.singleWheel.beforeTitle') }}</strong>
              <p>{{ t('guidesWheelsetBuyersSample.customBuilds.singleWheel.beforeBody') }}</p>
            </div>
          </section>
        </div>

        <div class="wheelset-guide-actions">
          <button
            type="button"
            class="wheelset-guide-button"
            :aria-label="t('guidesWheelsetBuyersSample.customBuilds.mixedRim.builderButton')"
            :data-cta-note="ctaNotes.quickBuyEntry"
            @click="openQuickBuy"
          >
            {{ t('guidesWheelsetBuyersSample.customBuilds.mixedRim.builderButton') }}
          </button>
          <button
            type="button"
            class="wheelset-guide-button wheelset-guide-button--solid"
            :aria-label="t('guidesWheelsetBuyersSample.customBuilds.mixedRim.expertButton')"
            :data-cta-note="ctaNotes.customBuildsExpertChat"
            @click="openWhatsAppChat"
          >
            {{ t('guidesWheelsetBuyersSample.customBuilds.mixedRim.expertButton') }}
          </button>
        </div>
      </div>
    </article>
    <WheelBuildingQualityChecksDialog
      v-if="wheelBuildingQualityDialog"
      :opening-button="wheelBuildingQualityDialog.openingButton"
      @close="wheelBuildingQualityDialog = null"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, defineAsyncComponent, shallowRef, watch } from 'vue'
import { useMediaQuery } from '@vueuse/core'
import { useI18n, useLocalePath } from '#imports'
import { usePageMessages } from '~/composables/usePageMessages'
import WheelsetMixedRimSection from '~/components/WheelsetMixedRimSection.vue'
import TechnicalTensionSection from '~/components/TechnicalTensionSection.vue'
import TechnicalTensionAssemblyProcessSection from '~/components/TechnicalTensionAssemblyProcessSection.vue'
import QuickBuyLocalizedHelpQuestionMarkDialog from '~/components/quick-buy/QuickBuyLocalizedHelpQuestionMarkDialog.vue'
import { getStorefrontLocaleLanguageTag } from '~/utils/storefrontLocales'

const { locale, t, tm, rt } = useI18n()
const localePath = useLocalePath()
const isMobileServiceAreaNotice = useMediaQuery('(max-width: 767px)', { ssrWidth: 1024 })
const serviceLanguage = computed(() => getStorefrontLocaleLanguageTag(locale.value))
const numberFormatter = computed(() => new Intl.NumberFormat(serviceLanguage.value))
const yuanFormatter = computed(() => new Intl.NumberFormat(serviceLanguage.value, {
  style: 'currency', currency: 'CNY', currencyDisplay: 'code', maximumFractionDigits: 0,
}))
const WheelBuildingQualityChecksDialog = defineAsyncComponent(() => import('./WheelBuildingQualityChecksDialog.vue'))
const wheelBuildingQualityDialog = shallowRef<{ openingButton: HTMLButtonElement } | null>(null)

function openWheelBuildingQualityDialog(event: MouseEvent) {
  wheelBuildingQualityDialog.value = { openingButton: event.currentTarget as HTMLButtonElement }
}

const { loadPageMessages } = usePageMessages('guidesWheelsetBuyersSample')
await loadPageMessages(locale.value)
watch(locale, (nextLocale) => {
  void loadPageMessages(nextLocale)
})

const scopeItems = computed<string[]>(() => (
  tm('guidesWheelsetBuyersSample.scope.items') as string[]
))

const { openWhatsAppChat, openQuickBuy, ctaNotes } = defineProps<{
  openWhatsAppChat: () => void | Promise<void>
  openQuickBuy: () => void
  ctaNotes: {
    quickBuyEntry: string
    customBuildsExpertChat: string
  }
}>()
</script>

<style scoped>
.wheel-building-service-scope {
  margin-block-end: 0.5rem;
  color: var(--tz-text-primary);
  font-weight: 600;
  text-align: start;
}

.wheel-building-service-fee-title { margin-block: 1rem 0.75rem; font-weight: 650; }
.wheel-building-service-fee-card__details {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
  gap: 0.7rem 1rem;
  margin-top: 0.9rem;
}

.wheel-building-service-fee-card__details > div { min-width: 0; }
.wheel-building-service-fee-card__details dt { font-size: 0.88rem; color: var(--tz-text-secondary); }
.wheel-building-service-fee-card__details dd { margin: 0.15rem 0 0; overflow-wrap: anywhere; font-weight: 600; }
.wheel-building-service-fee-card__details .wheel-building-service-fee-card__amount { font-size: 1.2rem; font-weight: 750; }
.wheel-building-service-fee-card__checks { margin-top: 0.9rem; font-size: 0.9rem; }
.wheel-building-service-fee-note { margin-top: 0.75rem; }

.wheelset-supported-build-options {
  display: grid;
  gap: 1.5rem;
  margin-top: 1rem;
}

.wheelset-supported-build-option > h3 {
  margin-bottom: 0.5rem;
  font-size: 1.05rem;
  font-weight: 650;
}

.wheelset-supported-build-variant + .wheelset-supported-build-variant {
  margin-top: 1.25rem;
}

.wheelset-custom-tension-guidance {
  scroll-margin-top: calc(var(--tz-site-header-spacer-height, 120px) + 1rem);
}

.wheelset-supported-build-variant {
  border: 1px solid #d4dee9;
  border-radius: 0.75rem;
  background: #eaf0f6;
  box-shadow: 0 10px 22px -12px rgb(15 23 42 / 0.26);
  padding: 1rem;
}

.wheelset-supported-build-variant > h4 {
  margin-bottom: 0.5rem;
  font-size: 0.98rem;
  font-weight: 650;
}

.wheelset-service-area-notice__title--mobile {
  display: none;
}

.wheelset-assembly-details {
  margin-top: 1rem;
  padding-top: 1rem;
  border-top: 1px solid var(--tz-border-subtle);
}

:deep(.wheel-building-quality-guide-button) {
  display: flex;
  width: fit-content;
  margin-block: 0.75rem 0;
  text-align: center;
}

.wheelset-assembly-process-panel {
  grid-column: 1 / -1;
}

@media (max-width: 767px) {
  .wheelset-supported-build-variant {
    padding: 0.75rem;
  }

  .wheelset-service-area-notice {
    display: flex;
    min-height: 0;
    align-items: center;
    margin-bottom: 1rem !important;
    padding: 0.55rem 0.75rem !important;
  }

  .wheelset-service-area-notice > strong {
    display: flex;
    width: auto;
    align-items: center;
    justify-content: flex-start;
    gap: 0.45rem;
    margin: 0 !important;
    border: 0 !important;
    border-radius: 0 !important;
    background: transparent !important;
    padding: 0 !important;
  }

  .wheelset-service-area-notice__title--desktop {
    display: none;
  }

  .wheelset-service-area-notice__title--mobile {
    display: inline;
  }

  .wheelset-service-area-notice__title {
    min-width: 0;
    color: var(--tz-status-warning-text);
    font-size: 0.9rem;
    line-height: 1.35;
  }

  .wheelset-service-area-notice :deep(.quickbuy-localized-help-dialog-root) {
    display: inline-flex;
    align-items: center;
    flex: 0 0 auto;
  }

  .wheelset-service-area-notice :deep(.quickbuy-localized-help-question-trigger) {
    width: 1.45rem;
    height: 1.45rem;
    border: 1px solid color-mix(in srgb, var(--tz-status-warning-text) 48%, transparent);
    color: var(--tz-status-warning-text);
    background: color-mix(in srgb, var(--tz-status-warning-bg) 82%, white);
    box-shadow: none;
    animation: none;
    font-size: 0.8rem;
  }

  .wheelset-service-area-notice :deep(.quickbuy-localized-help-question-trigger:hover) {
    color: var(--tz-status-warning-text);
    background: color-mix(in srgb, var(--tz-status-warning-bg) 70%, transparent);
  }

  .wheelset-service-area-notice :deep(.quickbuy-localized-help-question-trigger__icon) {
    width: auto;
    height: auto;
    background: transparent;
    font-size: 0.8rem;
  }
}
</style>
