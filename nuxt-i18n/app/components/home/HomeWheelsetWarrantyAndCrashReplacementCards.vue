<template>
  <section class="page-content-shell py-3 lg:px-6 lg:py-4" aria-labelledby="home-wheelset-warranty-heading">
    <h2 id="home-wheelset-warranty-heading" class="sr-only">{{ t('support.nav.warrantyCoverage') }}</h2>
    <div class="grid gap-3 lg:grid-cols-3">
      <NuxtLink
        v-for="card in coverageCards"
        :key="card.messageKey"
        :to="localePath(card.to)"
        class="coverage-card premium-card"
      >
        <span class="coverage-card__icon-panel" aria-hidden="true">
          <Icon :name="card.icon" class="coverage-card__icon" />
        </span>
        <div class="min-w-0 py-3 pe-4">
          <h3 class="flex items-baseline justify-between gap-2 text-lg font-bold leading-tight tz-text-primary">
            {{ t(`home.wheelsetCoverage.${card.messageKey}.title`) }}
            <Icon name="lucide:arrow-up-right" aria-hidden="true" class="shrink-0 text-sm tz-text-secondary rtl:-scale-x-100" />
          </h3>
          <p class="mt-1.5 text-sm leading-snug tz-text-secondary">
            {{ t(`home.wheelsetCoverage.${card.messageKey}.description`) }}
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
const coverageCards = [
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
    messageKey: 'claimResponse',
    icon: 'lucide:clock',
    to: '/support/warranty/accidental-damage#crash-replacement-claim-process',
  },
] as const
</script>

<style scoped>
.coverage-card {
  display: grid;
  grid-template-columns: clamp(4.5rem, 22%, 7rem) minmax(0, 1fr);
  align-items: center;
  gap: 1rem;
  min-height: 6rem;
  overflow: hidden;
  border-radius: 0.75rem;
}

.coverage-card__icon-panel {
  display: grid;
  width: 100%;
  min-height: 6rem;
  place-items: center;
  align-self: stretch;
  background: var(--tz-site-accent-soft-surface);
  color: var(--tz-site-accent);
}

.coverage-card__icon {
  width: 2rem;
  height: 2rem;
  stroke-width: 1.75;
}

.coverage-card:hover h3, .coverage-card:focus-visible h3 {
  color: var(--tz-site-accent);
}
</style>
