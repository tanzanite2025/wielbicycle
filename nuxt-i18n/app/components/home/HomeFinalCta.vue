<template>
  <section class="bg-transparent py-6 tz-text-primary lg:py-8">
    <div class="page-content-shell home-section-shell home-section-panel">
      <StorefrontSectionHeadingWithDescription
        :title="t('home.finalCta.readyToRide')"
        :description="t('home.finalCta.subtitle')"
      />
      <div class="flex flex-wrap gap-3">
        <NuxtLink :to="localePath('/shop')" class="premium-button premium-button--active">
          {{ t('home.finalCta.primary') }}
        </NuxtLink>
        <NuxtLink :to="localePath('/resources/picture-warehouse')" class="premium-button">
          {{ t('home.finalCta.secondary') }}
        </NuxtLink>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import StorefrontSectionHeadingWithDescription from '~/components/StorefrontSectionHeadingWithDescription.vue'
import { useI18n, useLocalePath } from '#imports'

const { t } = useI18n()
const localePath = useLocalePath()
</script>
