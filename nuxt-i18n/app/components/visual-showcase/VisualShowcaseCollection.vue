<template>
  <VisualShowcaseCollectionSkeleton
    v-if="pending && !visibleItems.length"
    :image-aspect-ratio="props.imageAspectRatio"
  />

  <section
    v-else-if="visibleItems.length"
    class="visual-showcase-collection bg-transparent py-7 tz-text-primary lg:py-10"
    :aria-label="props.title"
  >
    <div class="page-content-shell">
      <header class="mx-auto mb-6 max-w-3xl text-center sm:mb-8">
        <h2 class="text-2xl font-semibold leading-tight tz-text-primary sm:text-3xl">
          {{ props.title }}
        </h2>
        <p v-if="props.description" class="mx-auto mt-3 max-w-2xl text-sm leading-relaxed tz-text-secondary sm:text-base">
          {{ props.description }}
        </p>
      </header>

      <div class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3 xl:gap-5">
        <article
          v-for="item in visibleItems"
          :key="item.id"
          class="visual-showcase-collection__item overflow-hidden rounded-2xl border border-black/5 bg-white shadow-sm dark:border-white/10 dark:bg-zinc-900"
        >
          <div
            class="visual-showcase-collection__image-frame overflow-hidden bg-zinc-100 dark:bg-zinc-800"
            :style="{ aspectRatio: props.imageAspectRatio }"
          >
            <StorefrontImage
              :src="item.imageUrl"
              :alt="item.altText"
              preset="card"
              class="size-full object-contain"
              sizes="xs:90vw sm:44vw md:30vw lg:30vw xl:30vw"
            />
          </div>

          <div class="px-4 py-4 sm:px-5">
            <h3 class="text-base font-semibold leading-snug tz-text-primary sm:text-lg">
              {{ item.title }}
            </h3>
            <p v-if="item.caption" class="mt-2 text-sm leading-relaxed tz-text-secondary">
              {{ item.caption }}
            </p>
          </div>
        </article>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import StorefrontImage from '~/components/StorefrontImage.vue'
import { useVisualShowcaseCollection } from '~/composables/useVisualShowcaseCollection'
import VisualShowcaseCollectionSkeleton from '~/components/visual-showcase/VisualShowcaseCollectionSkeleton.vue'

const props = withDefaults(defineProps<{
  collectionKey: string
  title: string
  description?: string
  maximumVisibleItems?: number
  imageAspectRatio?: string
}>(), {
  description: '',
  maximumVisibleItems: 12,
  imageAspectRatio: '1 / 1',
})

const { items, pending } = await useVisualShowcaseCollection(() => props.collectionKey)
const visibleItems = computed(() => items.value.slice(0, Math.max(0, props.maximumVisibleItems)))
</script>
