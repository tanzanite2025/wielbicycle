<template>
  <header class="storefront-section-heading">
    <div class="storefront-section-heading__copy">
      <h2 :id="headingId">{{ title }}</h2>
      <p v-if="description">{{ description }}</p>
    </div>
    <slot />
  </header>
</template>

<script setup lang="ts">
defineProps<{
  headingId?: string
  title: string
  description?: string
}>()
</script>

<style scoped>
.storefront-section-heading {
  display: flex;
  flex-wrap: wrap;
  align-items: end;
  justify-content: space-between;
  gap: 0.5rem 1.5rem;
  margin-block-end: 1rem;
  padding-block-end: 0.75rem;
  border-block-end: 1px solid rgba(20, 32, 43, 0.12);
  text-align: start;
}

.storefront-section-heading__copy {
  flex: 1 1 20rem;
  min-width: 0;
  overflow-wrap: anywhere;
}

.storefront-section-heading h2 {
  margin: 0;
  color: var(--tz-text-primary);
  font-size: 1.25rem;
  font-weight: 700;
  letter-spacing: -0.01em;
  line-height: 1.2;
}

.storefront-section-heading p {
  margin: 0.25rem 0 0;
  color: var(--tz-text-secondary);
  font-size: 0.9375rem;
  line-height: 1.55;
}

@media (min-width: 768px) {
  .storefront-section-heading h2 {
    font-size: 1.45rem;
  }
}
</style>
