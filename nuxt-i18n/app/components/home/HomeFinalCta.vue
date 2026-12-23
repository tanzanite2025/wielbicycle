<template>
  <section class="bg-transparent tz-text-primary">
    <div class="page-content-shell px-0 md:px-4 pt-6 pb-6 lg:pt-8 lg:pb-8">
      <div class="flex min-h-[240px] flex-col items-center justify-center rounded-[32px] bg-[var(--tz-card-surface)] px-6 py-12 text-center shadow-md md:min-h-[280px] md:px-16 md:py-14">
        <h2 class="inline-flex items-center gap-3 rounded-full border border-[#059669]/30 bg-[#059669]/10 px-5 py-3 text-[length:var(--home-section-heading-font-size)] font-medium text-slate-800">
          <span class="h-2 w-2 rounded-full bg-[#059669] shadow-[0_0_8px_rgba(5, 150, 105,0.55)]"></span>
          <span>{{ t('home.finalCta.readyToRide') }}</span>
        </h2>
        <p class="home-section-description mt-3 mx-auto max-w-3xl tz-text-secondary">{{ t('home.finalCta.subtitle') }}</p>

        <div class="mt-6 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-center">
          <NuxtLink
            :to="localePath('/shop')"
            class="premium-button premium-button--active w-full sm:w-auto justify-center"
          >
            {{ t('home.finalCta.primary') }}
          </NuxtLink>

          <NuxtLink
:to="localePath('/resources/picture-warehouse')"
            class="premium-button w-full sm:w-auto justify-center"
          >
            {{ t('home.finalCta.secondary') }}
          </NuxtLink>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { useI18n, useLocalePath } from '#imports'

const { t } = useI18n()
const localePath = useLocalePath()
</script>
