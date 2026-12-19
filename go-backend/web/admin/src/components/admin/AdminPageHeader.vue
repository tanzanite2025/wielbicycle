<template>
  <header class="uds-header-box px-4 py-3 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
    <div class="relative z-10 min-w-0">
      <h1 class="truncate text-lg font-black tracking-tighter uppercase text-foreground">{{ title }}</h1>
    </div>
    <div v-if="$slots.actions" class="relative z-10 flex shrink-0 flex-wrap items-center gap-2">
      <slot name="actions" />
    </div>
  </header>
</template>

<script setup lang="ts">
withDefaults(defineProps<{
  title: string
  description?: string
}>(), {
  description: ''
})
</script>
