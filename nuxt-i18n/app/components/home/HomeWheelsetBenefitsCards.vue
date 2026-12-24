<template>
  <section class="page-content-shell py-3 lg:px-6 lg:py-4" aria-labelledby="home-wheelset-benefits-heading">
    <h2 id="home-wheelset-benefits-heading" class="sr-only">{{ t('home.whyChooseUs.title') }}</h2>
    <div class="grid gap-3 sm:grid-cols-2 lg:grid-cols-3 2xl:grid-cols-5">
      <NuxtLink
        v-for="card in wheelsetBenefitsCards"
        :key="card.messageKey"
        :to="localePath(card.to)"
        class="benefit-card premium-card"
      >
        <span class="benefit-card__icon-panel" aria-hidden="true">
          <Icon :name="card.icon" class="benefit-card__icon" />
        </span>
        <div class="min-w-0 py-3 pe-4">
          <h3 class="flex items-baseline justify-between gap-2 text-lg font-bold leading-tight tz-text-primary">
            {{ t(`home.wheelsetBenefits.${card.messageKey}.title`) }}
            <Icon name="lucide:arrow-up-right" aria-hidden="true" class="shrink-0 text-sm tz-text-secondary rtl:-scale-x-100" />
          </h3>
          <p class="mt-1.5 text-sm leading-snug tz-text-secondary">
            {{ t(`home.wheelsetBenefits.${card.messageKey}.description`) }}
          </p>
        </div>
      </NuxtLink>
    </div>
  </section>
</template>

<script setup lang="ts">
import { useI18n, useLocalePath } from '#imports'
const { t } = useI18n()
const localePath = useLocalePath()
const wheelsetBenefitsCards = [
  {
    messageKey: 'warranty',
    icon: 'lucide:shield-check',
    to: '/support/warranty',
  },
  {
    messageKey: 'crashReplacement',
    icon: 'lucide:refresh-cw',
    to: '/support/warranty/accidental-damage',
  },
  {
    messageKey: 'customerSupportAvailability',
    icon: 'lucide:clock',
    to: '/company/contact',
  },
  {
    messageKey: 'strictQualityControl',
    icon: 'lucide:badge-check',
    to: '/technology/wheel-building-quality-checks#brand-wheelset-shipping-standard',
  },
  {
    messageKey: 'professionalWheelBuilding',
    icon: 'lucide:bike',
    to: '/technology/wheel-building-quality-checks#wheelset-assembly-instructions',
  },
] as const
</script>

<style scoped>
.benefit-card {
  display: grid;
  grid-template-columns: clamp(4.5rem, 22%, 7rem) minmax(0, 1fr);
  align-items: center;
  gap: 1rem;
  min-height: 6rem;
  overflow: hidden;
  border-radius: 0.75rem;
}

.benefit-card__icon-panel {
  display: grid;
  width: 100%;
  min-height: 6rem;
  place-items: center;
  align-self: stretch;
  background: var(--tz-site-accent-soft-surface);
  color: var(--tz-site-accent);
}

.benefit-card__icon {
  width: 2rem;
  height: 2rem;
  stroke-width: 1.75;
}

.benefit-card:hover h3, .benefit-card:focus-visible h3 {
  color: var(--tz-site-accent);
}
</style>
