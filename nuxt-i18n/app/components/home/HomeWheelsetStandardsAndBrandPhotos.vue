<template>
  <div class="bg-transparent py-6 tz-text-primary lg:py-8">
    <div class="page-content-shell home-section-shell">
      <HomeWheelsetStandards class="home-section-panel" />
      <HomeBrandPhotoCarousel class="home-section-panel mt-8 lg:mt-12" />
    </div>
  </div>
</template>

<script setup lang="ts">
import HomeBrandPhotoCarousel from '~/components/home/HomeBrandPhotoCarousel.vue'
import HomeWheelsetStandards from '~/components/home/HomeWheelsetStandards.vue'
</script>
