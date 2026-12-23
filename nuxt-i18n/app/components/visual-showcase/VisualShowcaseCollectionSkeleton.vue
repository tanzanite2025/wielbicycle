<template>
  <section
    class="visual-showcase-collection-skeleton bg-transparent py-7 tz-text-primary lg:py-10"
    aria-hidden="true"
  >
    <div class="page-content-shell">
      <div class="mx-auto mb-6 max-w-3xl space-y-3 text-center sm:mb-8">
        <div class="mx-auto h-8 w-64 animate-pulse rounded bg-black/10 dark:bg-white/10 sm:h-9" />
        <div class="mx-auto h-4 w-full max-w-xl animate-pulse rounded bg-black/5 dark:bg-white/5" />
      </div>

      <div class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3 xl:gap-5">
        <article
          v-for="cardIndex in props.cardCount"
          :key="cardIndex"
          class="overflow-hidden rounded-2xl border border-black/5 bg-white shadow-sm dark:border-white/10 dark:bg-zinc-900"
        >
          <div
            class="animate-pulse bg-black/10 dark:bg-white/10"
            :style="{ aspectRatio: props.imageAspectRatio }"
          />
          <div class="space-y-3 px-4 py-4 sm:px-5">
            <div class="h-5 w-3/4 animate-pulse rounded bg-black/10 dark:bg-white/10" />
            <div class="h-4 w-full animate-pulse rounded bg-black/5 dark:bg-white/5" />
          </div>
        </article>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
const props = withDefaults(defineProps<{
  cardCount?: number
  imageAspectRatio?: string
}>(), {
  cardCount: 3,
  imageAspectRatio: '1 / 1',
})
</script>
