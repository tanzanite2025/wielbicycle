<template>
  <VisualShowcaseCollectionSkeleton
    v-if="pending && !visibleItems.length"
    image-aspect-ratio="1 / 1"
  />

  <section
    v-else-if="visibleItems.length"
    class="home-wheelset-builds-image-collection bg-transparent py-7 tz-text-primary lg:py-10"
    :aria-label="props.title"
  >
    <div class="page-content-shell">
      <header class="mx-auto mb-6 max-w-3xl text-center sm:mb-8">
        <h2 class="text-2xl font-semibold leading-tight tz-text-primary sm:text-3xl">
          {{ props.title }}
        </h2>
      </header>

      <div class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3 xl:gap-5">
        <article
          v-for="(item, index) in visibleItems"
          :key="item.id"
          class="overflow-hidden rounded-2xl border border-black/5 bg-white shadow-sm dark:border-white/10 dark:bg-zinc-900"
        >
          <div class="aspect-square overflow-hidden bg-zinc-100 dark:bg-zinc-800">
            <StorefrontImage
              :src="item.imageUrl"
              :alt="`${props.title} ${index + 1}`"
              preset="card"
              class="size-full object-contain"
              sizes="xs:90vw sm:44vw md:30vw lg:30vw xl:30vw"
            />
          </div>
        </article>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import StorefrontImage from '~/components/StorefrontImage.vue'
import VisualShowcaseCollectionSkeleton from '~/components/visual-showcase/VisualShowcaseCollectionSkeleton.vue'
import { useHomeWheelsetBuildsImageCollection } from '~/composables/useHomeWheelsetBuildsImageCollection'

const props = withDefaults(defineProps<{
  collectionKey: string
  title: string
  maximumVisibleItems?: number
}>(), {
  maximumVisibleItems: 12,
})

const { items, pending } = await useHomeWheelsetBuildsImageCollection(() => props.collectionKey)
const visibleItems = computed(() => items.value.slice(0, Math.max(0, props.maximumVisibleItems)))
</script>
