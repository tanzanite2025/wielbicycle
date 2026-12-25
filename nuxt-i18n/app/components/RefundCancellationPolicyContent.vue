<template>
  <article class="refund-cancellation-policy-content" :class="{ 'refund-cancellation-policy-content--compact': compact }">
    <header v-if="showTitle" class="refund-cancellation-policy-content__header">
      <h1 class="refund-cancellation-policy-content__title">
        {{ t('refundCancellation.title') }}
      </h1>
    </header>

    <StorefrontDataNotice
      v-if="policyFallbackNotice"
      class="refund-cancellation-policy-content__notice"
      tone="fallback"
      :title="policyFallbackNotice.title"
      :description="policyFallbackNotice.description"
    />

    <div v-if="loadError" class="refund-cancellation-policy-content__state">
      <StorefrontDataNotice
        tone="error"
        role="alert"
        :title="t('refundCancellation.policyDetails.unavailable.title')"
        :description="t('refundCancellation.policyDetails.unavailable.description')"
      >
        <template #actions>
          <button
            type="button"
            class="storefront-data-notice-action"
            :disabled="pending"
            @click="retryPolicy"
          >
            <Icon name="lucide:refresh-cw" aria-hidden="true" />
            {{ t('common.retry') }}
          </button>
        </template>
      </StorefrontDataNotice>
    </div>

    <div v-else-if="pending && !hasResolvedPolicy" class="refund-cancellation-policy-content__state">
      <StorefrontDataNotice
        tone="empty"
        :title="t('refundCancellation.policyDetails.loading.title')"
        :description="t('refundCancellation.policyDetails.loading.description')"
      />
    </div>

    <div v-else-if="!hasContent" class="refund-cancellation-policy-content__state">
      <StorefrontDataNotice
        tone="empty"
        :title="t('refundCancellation.policyDetails.unavailable.title')"
        :description="t('refundCancellation.policyDetails.unavailable.description')"
      />
    </div>

    <div v-else class="refund-cancellation-policy-content__sections" v-bind="publishedPolicyLanguageAttributes">
      <SafeRichText v-if="policy.intro" class="refund-cancellation-policy-content__rich-text" :html="policy.intro" />
      <section
        v-for="(section, index) in policy.sections"
        :id="section.id === 'policy-body' && !section.title ? undefined : sectionAnchor(section.id, index)"
        :key="`${section.id}-${index}`"
        class="refund-cancellation-policy-content__section"
      >
        <div class="refund-cancellation-policy-content__section-copy">
          <h3 v-if="section.title" class="refund-cancellation-policy-content__section-title">{{ section.title }}</h3>
          <SafeRichText class="refund-cancellation-policy-content__rich-text" :html="section.body" anchor-id-prefix="refund-cancellation-" />
        </div>
      </section>
    </div>

    <footer v-if="canShowPolicy && (policy.contact_label || policy.contact_url || policy.updated_at)" class="refund-cancellation-policy-content__footer">
      <p v-if="policy.contact_label" class="refund-cancellation-policy-content__contact" v-bind="publishedPolicyLanguageAttributes">
        {{ policy.contact_label }}
      </p>
      <NuxtLink
        v-if="policy.contact_url && !isExternalURL(policy.contact_url)"
        :to="policy.contact_url"
        class="refund-cancellation-policy-content__link"
      >
        {{ t('refundCancellation.policyDetails.contactSupport') }}
      </NuxtLink>
      <a
        v-else-if="policy.contact_url"
        :href="policy.contact_url"
        class="refund-cancellation-policy-content__link"
        target="_blank"
        rel="noopener noreferrer"
      >
        {{ t('refundCancellation.policyDetails.contactSupport') }}
      </a>
      <p v-if="policy.updated_at" class="refund-cancellation-policy-content__updated">
        {{ t('refundCancellation.policyDetails.lastUpdated', { date: formatPolicyUpdatedDate(policy.updated_at) }) }}
      </p>
    </footer>
  </article>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from '#imports'
import StorefrontDataNotice from '~/components/StorefrontDataNotice.vue'
import SafeRichText from '~/components/SafeRichText.vue'
import { useRefundCancellationPolicy } from '~/composables/useRefundCancellationPolicy'
import type { RefundCancellationPolicy } from '~/types/refundCancellationPolicy'
import { getStorefrontLocaleEntry, getStorefrontLocaleLanguageTag } from '~/utils/storefrontLocales'

const { locale, t } = useI18n()
const props = withDefaults(defineProps<{
  policy?: RefundCancellationPolicy | null
  compact?: boolean
  showTitle?: boolean
}>(), {
  policy: null,
  compact: false,
  showTitle: true,
})

const {
  policy: fetchedPolicy,
  pending,
  error,
  refresh,
  hasRemotePolicy,
  isFallbackPolicy,
  resolvedPolicyLocale,
} = useRefundCancellationPolicy()
const policy = computed(() => props.policy || fetchedPolicy.value)
const hasProvidedPolicy = computed(() => Boolean(props.policy))
const hasResolvedPolicy = computed(() => hasProvidedPolicy.value || hasRemotePolicy.value)
const loadError = computed(() => !hasProvidedPolicy.value && Boolean(error.value))
const canShowPolicy = computed(() => !loadError.value && hasResolvedPolicy.value)
const publishedPolicyLanguageAttributes = computed(() => {
  const publishedLocale = getStorefrontLocaleEntry(resolvedPolicyLocale.value)
  if (hasProvidedPolicy.value || !publishedLocale || publishedLocale.code === locale.value) return {}
  return { lang: publishedLocale.iso, dir: publishedLocale.dir || 'ltr' }
})
const hasContent = computed(() => canShowPolicy.value && (policy.value.sections.length > 0 || Boolean(policy.value.intro)))
const policyFallbackNotice = computed(() => {
  if (hasProvidedPolicy.value || !isFallbackPolicy.value || !hasResolvedPolicy.value) return null

  return {
    title: t('refundCancellation.policyDetails.fallbackNotice.title'),
    description: t('refundCancellation.policyDetails.fallbackNotice.description'),
  }
})

const sectionAnchor = (id: string, index: number): string => {
  const normalized = String(id || '')
    .trim()
    .toLowerCase()
    .replace(/[^a-z0-9_-]+/g, '-')
    .replace(/^-+|-+$/g, '')
  return normalized ? `refund-cancellation-${normalized}` : `refund-cancellation-section-${index + 1}`
}

const isExternalURL = (value: string): boolean => /^(?:https?:|mailto:)/i.test(value)

const formatPolicyUpdatedDate = (value: string): string => {
  const date = new Date(value)
  return Number.isNaN(date.getTime())
    ? value
    : new Intl.DateTimeFormat(getStorefrontLocaleLanguageTag(locale.value, 'en-US'), {
      year: 'numeric',
      month: 'long',
      day: 'numeric',
      timeZone: 'UTC',
    }).format(date)
}

const retryPolicy = () => {
  void refresh()
}
</script>

<style scoped>
.refund-cancellation-policy-content {
  width: 100%;
  color: var(--tz-text-secondary);
}

.refund-cancellation-policy-content__header {
  margin-bottom: 2rem;
}

.refund-cancellation-policy-content__title {
  margin: 0;
  color: var(--tz-text-primary);
  font-size: clamp(1.35rem, 2vw, 2rem);
  font-weight: 700;
  line-height: 1.2;
  text-align: center;
  overflow-wrap: anywhere;
  text-wrap: balance;
}

.refund-cancellation-policy-content__contact {
  margin: 0;
  font-size: 0.95rem;
  line-height: 1.8;
}

.refund-cancellation-policy-content__rich-text :deep(p),
.refund-cancellation-policy-content__rich-text :deep(ul),
.refund-cancellation-policy-content__rich-text :deep(ol),
.refund-cancellation-policy-content__rich-text :deep(figure),
.refund-cancellation-policy-content__rich-text :deep(blockquote),
.refund-cancellation-policy-content__rich-text :deep(table) {
  margin: 0 0 0.8rem;
}

.refund-cancellation-policy-content__rich-text {
  font-size: 0.875rem;
  line-height: 1.5rem;
}

.refund-cancellation-policy-content__rich-text :deep(h2),
.refund-cancellation-policy-content__rich-text :deep(h3),
.refund-cancellation-policy-content__rich-text :deep(h4) {
  margin: 0.85rem 0 0.45rem;
  color: var(--tz-text-primary);
  font-weight: 800;
  line-height: 1.3;
}

.refund-cancellation-policy-content__rich-text :deep(h2) {
  font-size: 1.15rem;
}

.refund-cancellation-policy-content__rich-text :deep(div[id^='refund-cancellation-'] + div[id^='refund-cancellation-']) {
  margin-top: 2rem;
}

.refund-cancellation-policy-content__rich-text :deep(blockquote) {
  border-inline-start: 3px solid var(--tz-site-accent);
  padding-inline-start: 0.85rem;
  color: var(--tz-text-muted);
}

.refund-cancellation-policy-content__rich-text :deep(img) {
  display: block;
  max-width: 100%;
  height: auto;
  border-radius: 0.5rem;
}

.refund-cancellation-policy-content__rich-text :deep(ul),
.refund-cancellation-policy-content__rich-text :deep(ol) {
  padding-inline-start: 1.3rem;
}

.refund-cancellation-policy-content__rich-text :deep(ul) {
  list-style: disc;
}

.refund-cancellation-policy-content__rich-text :deep(ol) {
  list-style: decimal;
}

.refund-cancellation-policy-content__rich-text :deep(a) {
  color: var(--tz-site-accent);
  text-decoration: underline;
  text-underline-offset: 0.18em;
}

.refund-cancellation-policy-content__sections {
  display: grid;
  gap: 2rem;
}

.refund-cancellation-policy-content__section {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 1.25rem;
}

.refund-cancellation-policy-content__section-title {
  margin: 0 0 0.75rem;
  color: var(--tz-text-primary);
  font-size: 1.15rem;
  font-weight: 700;
  line-height: 1.3;
}

.refund-cancellation-policy-content__updated {
  padding: 0.7rem 0.9rem;
  color: var(--tz-text-muted);
  font-size: 14px;
  line-height: 1.5;
}

.refund-cancellation-policy-content__footer {
  display: grid;
  gap: 0.65rem;
  margin-top: 2rem;
  padding-top: 1.25rem;
  border-top: 1px solid rgba(148, 163, 184, 0.18);
}

.refund-cancellation-policy-content__notice {
  margin-bottom: 1.25rem;
}

.refund-cancellation-policy-content__state {
  display: grid;
  min-height: 8rem;
  align-items: center;
}

.refund-cancellation-policy-content__link {
  color: var(--tz-site-accent);
  text-decoration: underline;
  text-underline-offset: 0.18em;
}

.refund-cancellation-policy-content--compact .refund-cancellation-policy-content__header {
  margin-bottom: 1.25rem;
}

.refund-cancellation-policy-content--compact .refund-cancellation-policy-content__sections {
  gap: 1.25rem;
}

</style>
