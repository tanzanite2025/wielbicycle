<template>
  <div class="space-y-5 tz-text-secondary">
    <section v-for="section in sections" :key="section.id">
      <h3 v-if="section.title" class="mb-2 text-lg font-bold">{{ section.title }}</h3>
      <SafeRichText v-if="section.body" class="published-warranty-policy-rich-text" :html="section.body" :anchor-id-prefix="anchorIdPrefix" />
      <ul v-if="section.bullets?.length" class="list-disc ps-5 text-sm">
        <li v-for="(bullet, index) in section.bullets" :key="index">{{ bullet }}</li>
      </ul>
      <figure v-if="section.image">
        <img :src="section.image.url" :alt="section.image.alt" loading="lazy" class="max-w-full rounded-lg" />
        <figcaption v-if="section.image.caption" class="text-sm">{{ section.image.caption }}</figcaption>
      </figure>
    </section>
  </div>
</template>

<script setup lang="ts">
import SafeRichText from '~/components/SafeRichText.vue'
import type { RefundCancellationPolicySection } from '~/types/refundCancellationPolicy'

defineProps<{
  sections: RefundCancellationPolicySection[]
  anchorIdPrefix: string
}>()
</script>

<style scoped>
.published-warranty-policy-rich-text {
  font-size: 0.875rem;
  line-height: 1.625;
  overflow-wrap: anywhere;
}

.published-warranty-policy-rich-text :deep(h2) {
  margin: 1.5rem 0 0.5rem;
  font-size: 1.125rem;
  font-weight: 700;
}

.published-warranty-policy-rich-text :deep(h3) {
  margin: 1rem 0 0.5rem;
  font-weight: 700;
}

.published-warranty-policy-rich-text :deep(p),
.published-warranty-policy-rich-text :deep(ul),
.published-warranty-policy-rich-text :deep(ol),
.published-warranty-policy-rich-text :deep(figure) {
  margin-block: 0.5rem;
}

.published-warranty-policy-rich-text :deep(ul),
.published-warranty-policy-rich-text :deep(ol) {
  padding-inline-start: 1.25rem;
}

.published-warranty-policy-rich-text :deep(ul) { list-style-type: disc; }
.published-warranty-policy-rich-text :deep(ol) { list-style-type: decimal; }
.published-warranty-policy-rich-text :deep([id='crash-replacement-claim-process']) { scroll-margin-top: calc(var(--tz-site-header-spacer-height) + 1rem); }
.published-warranty-policy-rich-text :deep(a) { text-decoration: underline; }
.published-warranty-policy-rich-text :deep(img) { max-width: 100%; height: auto; }
</style>
