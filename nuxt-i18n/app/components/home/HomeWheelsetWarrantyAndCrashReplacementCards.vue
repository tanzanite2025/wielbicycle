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
        <StorefrontImage :src="card.photo" alt="" sizes="112px" class="coverage-card__photo" />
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
import StorefrontImage from '~/components/StorefrontImage.vue'

const { t } = useI18n()
const localePath = useLocalePath()
const coverageCards = [
  {
    messageKey: 'warranty',
    photo: '/company/aboutus/appearance/carbon-rim-laser-engraving-LOGO.webp',
    to: '/support/warranty',
  },
  {
    messageKey: 'crashReplacement',
    photo: '/media/company/about/hole-patterns/drilled-rim-lacing-photos/hope-32hole-3x-lacing.webp',
    to: '/support/warranty/accidental-damage',
  },
  {
    messageKey: 'claimResponse',
    photo: '/testreport/wheelsetassembly/4/wheelsbuilding-and-check-spoke-tension.webp',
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

.coverage-card__photo {
  width: 100%;
  height: 100%;
  min-height: 0;
  object-fit: cover;
}

.coverage-card:hover h3, .coverage-card:focus-visible h3 {
  color: var(--tz-site-accent);
}
</style>
