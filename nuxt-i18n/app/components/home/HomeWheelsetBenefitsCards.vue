<template>
  <section
    class="wheelset-benefits py-6 lg:py-4"
    :data-wheelset-benefits-hydrating="!hasMountedBenefitCards || undefined"
  >
    <div class="page-content-shell home-section-shell wheelset-benefits__cards md:grid-cols-2 lg:grid-cols-3 2xl:grid-cols-5">
      <NuxtLink
        v-for="card in wheelsetBenefitsCards"
        :key="card.messageKey"
        :to="localePath(card.to)"
        class="benefit-card premium-card"
      >
        <span class="benefit-card__icon-panel" aria-hidden="true">
          <Icon :name="card.icon" class="benefit-card__icon" />
        </span>
        <div class="min-w-0 md:py-3 md:pe-4">
          <h3 class="flex items-baseline justify-between gap-2 text-lg font-bold leading-tight tz-text-primary">
            {{ t(`home.wheelsetBenefits.${card.messageKey}.title`) }}
            <Icon name="lucide:arrow-up-right" aria-hidden="true" class="benefit-card__link-icon shrink-0 text-sm tz-text-secondary rtl:-scale-x-100" />
          </h3>
          <p class="mt-1.5 text-sm leading-snug tz-text-secondary lg:mt-2.5 lg:text-[13px]">
            {{ t(`home.wheelsetBenefits.${card.messageKey}.description`) }}
          </p>
        </div>
        <span v-if="!hasMountedBenefitCards" class="benefit-card__skeleton" aria-hidden="true">
          <span class="benefit-card__skeleton-icon" />
          <span class="benefit-card__skeleton-title" />
          <span class="benefit-card__skeleton-description" />
          <span class="benefit-card__skeleton-description benefit-card__skeleton-description--short" />
        </span>
      </NuxtLink>
    </div>
  </section>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n, useLocalePath } from '#imports'

const { t } = useI18n()
const localePath = useLocalePath()
const hasMountedBenefitCards = ref(false)

onMounted(() => {
  hasMountedBenefitCards.value = true
})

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
.wheelset-benefits {
  background-color: color-mix(in srgb, var(--tz-surface-page) 65%, var(--tz-surface-card));
}

.wheelset-benefits__cards {
  --wheelset-benefits-card-gap: 0.75rem;
  display: grid;
  gap: var(--wheelset-benefits-card-gap);
}

.benefit-card {
  display: grid;
  grid-template-columns: clamp(4.5rem, 22%, 7rem) minmax(0, 1fr);
  align-items: center;
  gap: 1rem;
  min-height: 6rem;
  overflow: hidden;
  border: none;
  border-radius: 0;
  background-color: transparent;
  box-shadow: none;
}

.benefit-card__icon-panel {
  display: grid;
  width: 100%;
  min-height: 6rem;
  place-items: center;
  align-self: stretch;
  background: transparent;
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

.benefit-card__skeleton {
  display: none;
}

@media (max-width: 767.98px) {
  .wheelset-benefits__cards {
    grid-auto-flow: column;
    grid-auto-columns: calc((100% - var(--wheelset-benefits-card-gap)) / 1.5);
    overflow-x: auto;
    overscroll-behavior-inline: contain;
    scroll-snap-type: x mandatory;
    scrollbar-width: none;
  }

  .wheelset-benefits__cards::-webkit-scrollbar {
    display: none;
  }

  .benefit-card {
    --benefit-card-padding: 0.875rem;
    grid-template-columns: minmax(0, 1fr);
    align-content: start;
    gap: 0.5rem;
    padding: var(--benefit-card-padding);
    overflow-wrap: anywhere;
    scroll-snap-align: start;
    border: 1px solid var(--tz-border-subtle);
    border-radius: 0.75rem;
    background-color: var(--tz-card-surface);
  }

  .benefit-card:focus-visible {
    outline-offset: -2px;
  }

  .benefit-card__icon-panel {
    min-height: 0;
    place-items: start;
  }

  .benefit-card__link-icon {
    display: none;
  }
}

@media (max-width: 767.98px) and (scripting: enabled) {
  .wheelset-benefits[data-wheelset-benefits-hydrating] .benefit-card {
    position: relative;
    overflow: visible;
    visibility: hidden;
  }

  .benefit-card__skeleton {
    position: absolute;
    inset: -1px;
    display: grid;
    align-content: start;
    gap: 0.5rem;
    padding: var(--benefit-card-padding);
    visibility: visible;
    pointer-events: none;
    border: inherit;
    border-radius: inherit;
    background-color: inherit;
  }

  .benefit-card__skeleton > span {
    border-radius: 0.375rem;
    background-color: var(--tz-border-subtle);
  }

  .benefit-card__skeleton-icon {
    inline-size: 2rem;
    block-size: 2rem;
  }

  .benefit-card__skeleton-title {
    inline-size: 65%;
    block-size: 1rem;
  }

  .benefit-card__skeleton-description {
    inline-size: 92%;
    block-size: 0.625rem;
  }

  .benefit-card__skeleton-description--short {
    inline-size: 70%;
  }
}
</style>
