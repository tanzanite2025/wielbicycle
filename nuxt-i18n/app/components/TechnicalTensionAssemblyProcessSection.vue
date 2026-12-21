<template>
  <section
    class="technical-tension-assembly-process"
    aria-labelledby="technical-tension-assembly-process-heading"
  >
    <h3 id="technical-tension-assembly-process-heading" class="technical-tension-assembly-process__title">
      {{ t('testReportTension.process.title') }}
    </h3>

    <div class="technical-tension-assembly-process__timeline relative ps-6 space-y-8">
      <div
        v-for="index in 4"
        :key="`technical-tension-assembly-process-${index}`"
        class="technical-tension-assembly-process__step relative"
        :class="`technical-tension-assembly-process__step--${['one', 'two', 'three', 'four'][index - 1]}`"
      >
        <span class="technical-tension-assembly-process__marker absolute">
          <span class="technical-tension-assembly-process__dot block" />
        </span>
        <h4 class="text-sm font-bold tz-text-primary">
          {{ t(`testReportTension.process.steps.${index - 1}.title`) }}
        </h4>
        <p class="text-[14px] tz-text-secondary mt-1">
          {{ t(`testReportTension.process.steps.${index - 1}.body`) }}
        </p>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { watch } from 'vue'
import { useI18n } from '#imports'
import { usePageMessages } from '~/composables/usePageMessages'

const { locale, t } = useI18n()
const { loadPageMessages } = usePageMessages('testReportTension')

await loadPageMessages(locale.value)

watch(locale, (nextLocale) => {
  void loadPageMessages(nextLocale)
})
</script>

<style scoped>
.technical-tension-assembly-process {
  --technical-tension-process-accent: var(--tz-site-accent);
  --technical-tension-process-accent-soft: rgba(5, 150, 105, 0.12);
  color: var(--tz-text-secondary);
}

.technical-tension-assembly-process__title {
  display: flex;
  align-items: center;
  gap: 0.6rem;
  margin: 0 0 1.5rem;
  color: var(--tz-text-primary);
  font-size: var(--tz-type-card-title);
  font-weight: 700;
  line-height: 1.35;
}

.technical-tension-assembly-process__title::before {
  width: 0.4rem;
  height: 0.4rem;
  flex: 0 0 auto;
  border-radius: 9999px;
  background: var(--technical-tension-process-accent);
  box-shadow: 0 0 0 4px var(--technical-tension-process-accent-soft);
  content: '';
}

.technical-tension-assembly-process__timeline {
  border-inline-start: 1px solid rgba(5, 150, 105, 0.22);
}

.technical-tension-assembly-process__marker {
  top: 0.05rem;
  inset-inline-start: -1.9rem;
  padding: 0.35rem;
  background: var(--tz-card-surface);
}

.technical-tension-assembly-process__dot {
  width: 0.55rem;
  height: 0.55rem;
  border-radius: 9999px;
  background: var(--technical-tension-process-accent);
  box-shadow: 0 0 0 3px var(--technical-tension-process-accent-soft);
}

.technical-tension-assembly-process__step--two .technical-tension-assembly-process__dot {
  opacity: 0.82;
}

.technical-tension-assembly-process__step--three .technical-tension-assembly-process__dot {
  opacity: 0.64;
}

.technical-tension-assembly-process__step--four .technical-tension-assembly-process__dot {
  opacity: 0.46;
}
</style>
