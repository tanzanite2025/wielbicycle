<template>
  <section id="wheelset-assembly-instructions" class="wheelset-assembly-section" aria-labelledby="wheelset-assembly-instructions-heading">
    <h2 id="wheelset-assembly-instructions-heading" class="sr-only">
      {{ t('testReportAssembly.title') }}
    </h2>

    <section v-if="props.showBrandStandard" id="brand-wheelset-shipping-standard" class="mb-8 rounded-2xl border tz-border-subtle bg-[var(--tz-card-surface)] p-5 shadow-md md:p-6" aria-labelledby="brand-wheelset-shipping-standard-heading">
      <h3 id="brand-wheelset-shipping-standard-heading" class="mb-2 text-lg font-bold tz-text-primary">
        {{ t('testReportAssembly.brandStandard.title') }}
      </h3>
      <p class="mb-5 text-sm leading-relaxed tz-text-secondary">
        {{ t('testReportAssembly.brandStandard.intro') }}
      </p>

      <dl class="grid grid-cols-1 gap-3 text-sm sm:grid-cols-2 lg:grid-cols-4">
        <div class="rounded-lg tz-surface-panel p-4">
          <dt class="mb-1 font-semibold tz-text-primary">
            {{ t('testReportAssembly.brandStandard.sameSideTensionDifference') }}
          </dt>
          <dd class="m-0 tz-text-secondary"><bdi dir="ltr">≤ 10 kgf</bdi></dd>
        </div>
        <div class="rounded-lg tz-surface-panel p-4">
          <dt class="mb-1 font-semibold tz-text-primary">
            {{ t('testReportAssembly.brandStandard.stressRelief') }}
          </dt>
          <dd class="m-0 tz-text-secondary">
            {{ t('testReportAssembly.brandStandard.stressReliefBody') }}
          </dd>
        </div>
        <div class="rounded-lg tz-surface-panel p-4">
          <dt class="mb-1 font-semibold tz-text-primary">
            {{ t('testReportAssembly.brandStandard.lateralRadialRunout') }}
          </dt>
          <dd class="m-0 tz-text-secondary"><bdi dir="ltr">≤ 0.2 mm</bdi></dd>
        </div>
        <div class="rounded-lg tz-surface-panel p-4">
          <dt class="mb-1 font-semibold tz-text-primary">
            {{ t('testReportAssembly.brandStandard.dishOffset') }}
          </dt>
          <dd class="m-0 tz-text-secondary"><bdi dir="ltr">≤ 0.2 mm</bdi></dd>
        </div>
      </dl>

      <div class="brand-standard-special-request mt-5 flex flex-wrap items-center gap-3 rounded-xl border border-emerald-200 bg-emerald-50 p-4 text-sm tz-text-secondary">
        <p class="brand-standard-special-request__message m-0 min-w-0">
          {{ t('testReportAssembly.brandStandard.specialRequest') }}
          <NuxtLink :to="localePath('/company/contact')" class="font-semibold text-emerald-700 underline underline-offset-2">
            {{ t('testReportAssembly.brandStandard.contact') }}
          </NuxtLink>
        </p>
        <NuxtLink
          :to="localePath('/guides/wheelset-buyers/sample-assembly')"
          class="brand-standard-special-request__link premium-button"
        >
          {{ t('testReportAssembly.brandStandard.customBuildLink') }}
        </NuxtLink>
      </div>
    </section>

    <section
      v-if="props.showBrandStandard"
      id="spoke-tension"
      class="mb-8 overflow-hidden rounded-2xl border tz-border-subtle bg-[var(--tz-card-surface)] shadow-md"
      aria-labelledby="spoke-tension-heading"
    >
      <div class="border-b tz-border-subtle tz-surface-panel p-4 md:p-5">
        <div class="flex flex-wrap items-baseline justify-between gap-3">
          <h3 id="spoke-tension-heading" class="text-lg font-bold tz-text-primary">
            {{ t('testReportAssembly.brandStandard.tension.title') }}
          </h3>
          <span class="rounded-md border tz-border-subtle bg-[var(--tz-input-surface)] px-2 py-1 text-xs font-mono tz-text-muted">
            {{ t('testReportAssembly.brandStandard.tension.unit') }}
          </span>
        </div>
        <p class="mt-2 max-w-4xl text-sm leading-relaxed tz-text-secondary">
          {{ t('testReportAssembly.brandStandard.tension.intro') }}
        </p>
      </div>

      <div class="overflow-x-auto">
        <table class="brand-tension-table min-w-full text-start text-sm">
          <thead>
            <tr>
              <th>{{ t('testReportAssembly.brandStandard.tension.headers.item') }}</th>
              <th>{{ t('testReportAssembly.brandStandard.tension.headers.target') }}</th>
              <th>{{ t('testReportAssembly.brandStandard.tension.headers.check') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="index in 3" :key="`brand-tension-row-${index}`">
              <th scope="row">{{ t(`testReportAssembly.brandStandard.tension.rows.${index - 1}.item`) }}</th>
              <td
                class="brand-tension-table__target"
                :data-label="t('testReportAssembly.brandStandard.tension.headers.target')"
              >
                <bdi dir="ltr">{{ t(`testReportAssembly.brandStandard.tension.rows.${index - 1}.target`) }}</bdi>
              </td>
              <td :data-label="t('testReportAssembly.brandStandard.tension.headers.check')">
                {{ t(`testReportAssembly.brandStandard.tension.rows.${index - 1}.check`) }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <p class="border-t border-emerald-200/20 bg-emerald-500/[0.04] px-4 py-4 text-sm leading-relaxed tz-text-secondary md:px-5">
        <strong class="text-emerald-600">{{ t('testReportAssembly.brandStandard.tension.noteLabel') }}</strong>
        {{ t('testReportAssembly.brandStandard.tension.note') }}
      </p>
    </section>

    <div class="relative space-y-8 before:absolute before:inset-0 before:ms-5 before:h-full before:w-0.5 before:bg-slate-300 md:before:mx-auto">
      <div
        v-for="step in assemblySteps"
        :key="step.id"
        class="relative flex items-center justify-between md:justify-normal md:odd:flex-row-reverse group is-active"
      >
        <div
          class="flex items-center justify-center w-10 h-10 rounded-full border-4 border-[var(--tz-card-surface)] shadow shrink-0 md:order-1 md:group-odd:-translate-x-1/2 md:group-even:translate-x-1/2 rtl:md:group-odd:translate-x-1/2 rtl:md:group-even:-translate-x-1/2"
          :class="step.number === 0
            ? 'tz-surface-panel tz-text-secondary'
            : 'bg-emerald-500 tz-text-primary'"
        >
          <span class="font-bold text-sm">{{ step.number }}</span>
        </div>

        <div class="w-[calc(100%-4rem)] md:w-[calc(50%-2.5rem)] rounded-2xl bg-[var(--tz-card-surface)] shadow-md p-5 md:p-6">
          <h3 class="text-lg font-bold tz-text-primary mb-3">
            {{ t(`testReportAssembly.steps.${step.id}.title`) }}
          </h3>
          <div class="tz-text-secondary text-sm leading-relaxed space-y-4">
            <ul
              class="space-y-3 marker:text-emerald-600"
              :class="step.number === 0 ? 'list-none ps-0 space-y-4' : 'list-disc ps-4'"
            >
              <li
                v-for="index in step.itemCount"
                :key="`${step.id}-item-${index}`"
                :class="step.number === 0 ? 'flex gap-2' : undefined"
              >
                <span
                  v-if="step.number === 0"
                  class="text-emerald-600 shrink-0"
                >
                  {{ index }}.
                </span>
                <span>{{ t(`testReportAssembly.steps.${step.id}.items.${index - 1}`) }}</span>
                <div
                  v-if="step.id === 'nipples' && index === 2"
                  class="mt-2 text-[14px] bg-emerald-50 p-2 rounded border border-emerald-200"
                >
                  <strong class="text-emerald-700">
                    {{ t('testReportAssembly.steps.nipples.note.jBendLabel') }}
                  </strong>
                  {{ t('testReportAssembly.steps.nipples.note.jBendBody') }}<br>
                  <strong class="text-emerald-700">
                    {{ t('testReportAssembly.steps.nipples.note.straightPullLabel') }}
                  </strong>
                  {{ t('testReportAssembly.steps.nipples.note.straightPullBody') }}
                </div>
              </li>
            </ul>

            <div
              v-if="step.imageSources.length"
              class="grid grid-cols-2 items-start gap-3 mt-4"
            >
              <GuideImage
                v-for="(source, index) in step.imageSources"
                :key="source"
                :src="source"
                :alt="t(`testReportAssembly.steps.${step.id}.images.${index}.alt`)"
                class="wheel-building-timeline-image"
                aspectRatio="1 / 1"
                :caption="step.id === 'preparation'
                  ? t(`testReportAssembly.steps.${step.id}.images.${index}.caption`)
                  : undefined"
                :zoomOnClick="true"
              />
            </div>

            <div
              v-if="step.id === 'stressRelief'"
              class="mt-4 rounded-lg overflow-hidden shadow-md bg-black/40 cursor-pointer group/video relative aspect-video"
              @click="showStressReliefVideo = true"
            >
              <video
                class="w-full h-full object-cover opacity-80 group-hover/video:opacity-100 transition-opacity"
                muted
                preload="metadata"
              >
                <source src="/testreport/wheel-building-quality-checks/stress-relief/Industrial-stress-relieving_high.webm" type="video/webm" />
              </video>

              <div class="absolute inset-0 flex items-center justify-center">
                <div class="w-16 h-16 rounded-full bg-emerald-600/90 tz-text-primary flex items-center justify-center shadow-lg group-hover/video:scale-110 transition-transform">
                  <svg class="w-8 h-8 ml-1" fill="currentColor" viewBox="0 0 24 24">
                    <path d="M8 5v14l11-7z" />
                  </svg>
                </div>
              </div>
              <div class="absolute bottom-3 right-3 px-2 py-1 bg-black/70 rounded text-[14px] tz-text-primary font-medium backdrop-blur-sm">
                {{ t('testReportAssembly.video.clickToPlay') }}
              </div>
            </div>

            <div
              v-if="step.id === 'finalInspection'"
              class="flex items-center justify-center gap-2 text-emerald-600 font-bold mt-2"
            >
              <span>✓</span>
              <span>{{ t('testReportAssembly.steps.finalInspection.complete') }}</span>
            </div>
          </div>
        </div>
      </div>
    </div>

    <div
      v-if="showStressReliefVideo"
      class="support-video-modal"
      role="dialog"
      aria-modal="true"
    >
      <div class="support-video-modal__backdrop" @click="closeStressReliefVideo" />
      <div class="support-video-modal__content">
        <button
          type="button"
          class="tz-global-close-btn support-video-modal__close"
          :aria-label="t('common.close', 'Close')"
          @click="closeStressReliefVideo"
        >
          <Icon name="lucide:x" aria-hidden="true" />
        </button>
        <video
          class="support-video-modal__video"
          controls
          autoplay
        >
          <source src="/testreport/wheel-building-quality-checks/stress-relief/Industrial-stress-relieving_high.webm" type="video/webm" />
        </video>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { useI18n, useLocalePath } from '#imports'
import { useVisibleOverlayBackRegistration } from '~/composables/useVisibleOverlayBackRegistration'
import GuideImage from '~/components/GuideImage.vue'
import { usePageMessages } from '~/composables/usePageMessages'

const localePath = useLocalePath()
const { locale, t } = useI18n()
const { loadPageMessages } = usePageMessages('testReportAssembly')
const props = withDefaults(defineProps<{ showBrandStandard?: boolean }>(), {
  showBrandStandard: true,
})

await loadPageMessages(locale.value)

watch(locale, (nextLocale) => {
  void loadPageMessages(nextLocale)
})

const showStressReliefVideo = ref(false)
const closeStressReliefVideo = () => {
  showStressReliefVideo.value = false
}
useVisibleOverlayBackRegistration('wheelset-stress-relief-video', () => showStressReliefVideo.value, closeStressReliefVideo)

const assemblySteps = [
  {
    id: 'preparation',
    number: 0,
    itemCount: 2,
    imageSources: [
      '/testreport/wheel-building-quality-checks/preparation/wheelsbuild-wheel-truing-stand-and-wheel-building-jig.webp',
      '/testreport/wheel-building-quality-checks/preparation/wheel-building-tools.webp',
    ],
  },
  {
    id: 'lacing',
    number: 1,
    itemCount: 2,
    imageSources: [
      '/testreport/wheel-building-quality-checks/lacing/carbonrim- spoke-lacing.webp',
      '/testreport/wheel-building-quality-checks/lacing/carbonrim- spoke-lacing1.webp',
    ],
  },
  {
    id: 'nipples',
    number: 2,
    itemCount: 2,
    imageSources: [
      '/testreport/wheel-building-quality-checks/nipples/wheel-lacing.webp',
      '/testreport/wheel-building-quality-checks/nipples/wheel-lacing-end.webp',
    ],
  },
  {
    id: 'tensioning',
    number: 3,
    itemCount: 2,
    imageSources: [
      '/testreport/wheel-building-quality-checks/tensioning/tighten-the-spoke-nipples.webp',
      '/testreport/wheel-building-quality-checks/tensioning/measure-spoke-tension.webp',
    ],
  },
  {
    id: 'truing',
    number: 4,
    itemCount: 3,
    imageSources: [
      '/testreport/wheel-building-quality-checks/truing/custom-wheel-building-and-truing-equipment.webp',
      '/testreport/wheel-building-quality-checks/truing/wheelsbuilding-and-check-spoke-tension.webp',
    ],
  },
  {
    id: 'stressRelief',
    number: 5,
    itemCount: 2,
    imageSources: [],
  },
  {
    id: 'finalInspection',
    number: 6,
    itemCount: 3,
    imageSources: [
      '/testreport/wheel-building-quality-checks/final-inspection/tubeless-rim-tape.webp',
      '/testreport/wheel-building-quality-checks/final-inspection/wheelset-packaging.webp',
    ],
  },
] as const
</script>

<style scoped>
.support-video-modal {
  position: fixed;
  inset: 0;
  z-index: 10002;
  display: flex;
  align-items: center;
  justify-content: center;
  padding:
    var(--tz-safe-area-top, 0px)
    var(--tz-safe-area-right, 0px)
    var(--tz-safe-area-bottom, 0px)
    var(--tz-safe-area-left, 0px);
}

.support-video-modal__backdrop {
  position: absolute;
  inset: 0;
  background: rgba(15, 23, 42, 0.85);
  backdrop-filter: blur(4px);
}

.support-video-modal__content {
  position: relative;
  z-index: 41;
  width: 100%;
  max-width: 960px;
  margin: 0 1rem;
  background: var(--tz-card-surface);
  border-radius: 0.75rem;
  box-shadow: 0 20px 40px rgba(20, 32, 43, 0.16);
  overflow: hidden;
}

.support-video-modal__close {
  position: absolute;
  top: max(0.5rem, calc(0.5rem + var(--tz-safe-area-top, 0px)));
  right: max(1rem, calc(1rem + var(--tz-safe-area-right, 0px)));
  line-height: 1;
  z-index: 50;
}

.support-video-modal__video {
  display: block;
  width: 100%;
  height: auto;
  max-height: min(80vh, var(--tz-mobile-safe-viewport-height, 80vh));
}

.brand-tension-table {
  border-collapse: collapse;
  color: var(--tz-text-secondary);
}

.brand-tension-table th,
.brand-tension-table td {
  padding: 0.9rem 1.25rem;
  border-bottom: 1px solid var(--tz-border-subtle);
  vertical-align: top;
}

.brand-tension-table thead th {
  background: var(--tz-surface-subtle);
  color: var(--tz-text-secondary);
  font-weight: 600;
  white-space: nowrap;
}

.brand-tension-table tbody th {
  min-width: 13rem;
  color: var(--tz-text-primary);
  font-weight: 600;
  text-align: start;
}

.brand-tension-table__target {
  min-width: 12rem;
  color: var(--tz-text-primary);
  font-weight: 600;
  white-space: nowrap;
}

.brand-tension-table tbody tr:last-child th,
.brand-tension-table tbody tr:last-child td {
  border-bottom: 0;
}

.wheel-building-timeline-image :deep(.guide-image__img) {
  object-fit: cover;
}

.brand-standard-special-request__message {
  flex: 1 1 18rem;
  overflow-wrap: anywhere;
}

.brand-standard-special-request__link {
  min-width: 0;
  max-width: 100%;
  white-space: normal;
  overflow-wrap: anywhere;
  text-align: center;
}

@media (max-width: 767px) {
  .brand-tension-table {
    display: block;
    width: 100%;
    min-width: 0;
  }

  .brand-tension-table thead {
    position: absolute;
    width: 1px;
    height: 1px;
    padding: 0;
    margin: -1px;
    overflow: hidden;
    clip: rect(0 0 0 0);
    white-space: nowrap;
    border: 0;
  }

  .brand-tension-table tbody {
    display: grid;
    gap: 0.75rem;
    padding: 0.75rem;
  }

  .brand-tension-table tbody tr {
    display: block;
    padding: 1rem;
    border: 1px solid var(--tz-border-subtle);
    border-radius: 0.75rem;
    background: var(--tz-card-surface);
    box-shadow: 0 4px 12px rgb(15 23 42 / 0.06);
  }

  .brand-tension-table tbody th,
  .brand-tension-table tbody td {
    display: flex;
    width: auto;
    min-width: 0;
    padding: 0;
    border: 0;
    white-space: normal;
    overflow-wrap: anywhere;
  }

  .brand-tension-table tbody th {
    margin-bottom: 0.75rem;
    font-size: 0.95rem;
  }

  .brand-tension-table tbody td + td {
    margin-top: 0.75rem;
  }

  .brand-tension-table tbody td::before {
    flex: 0 1 7rem;
    min-width: 5.5rem;
    max-width: 42%;
    margin-inline-end: 0.75rem;
    color: var(--tz-text-muted);
    content: attr(data-label);
    font-size: 0.8rem;
    font-weight: 600;
    line-height: 1.5;
    overflow-wrap: anywhere;
  }

  .brand-tension-table tbody td > * {
    min-width: 0;
  }

  .brand-standard-special-request {
    align-items: stretch;
    flex-direction: column;
  }

  .brand-standard-special-request__message,
  .brand-standard-special-request__link {
    width: 100%;
  }

  .brand-standard-special-request__message {
    flex: 0 0 auto;
  }
}

</style>
