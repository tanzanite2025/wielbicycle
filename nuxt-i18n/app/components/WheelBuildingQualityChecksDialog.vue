<template>
  <Teleport to="body">
    <dialog
      ref="qualityDialog"
      class="wheel-building-quality-dialog"
      :aria-labelledby="dialogTitleId"
      @cancel.prevent="closeTopWheelBuildingOverlay"
      @click.self="closeTopWheelBuildingOverlay"
    >
      <header class="wheel-building-quality-dialog__header">
        <h2 :id="dialogTitleId">{{ t('guidesWheelsetBuyersSample.process.assembly.title') }}</h2>
        <button type="button" autofocus class="tz-global-close-btn" :aria-label="t('common.close')" @click="closeTopWheelBuildingOverlay">
          <Icon name="lucide:x" aria-hidden="true" />
        </button>
      </header>
      <div ref="scrollContainer" class="wheel-building-quality-dialog__content">
        <NuxtErrorBoundary>
          <Suspense>
            <SupportWheelsetAssemblySection :show-brand-standard="false" />
            <template #fallback><p role="status">{{ t('common.loading') }}</p></template>
          </Suspense>
          <template #error="{ clearError }">
            <button type="button" class="premium-button" @click="clearError()">{{ t('common.retry') }}</button>
          </template>
        </NuxtErrorBoundary>
      </div>
    </dialog>
  </Teleport>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, provide, ref, useId } from 'vue'
import { useI18n } from '#imports'
import { NuxtErrorBoundary } from '#components'
import SupportWheelsetAssemblySection from './SupportWheelsetAssemblySection.vue'
import { useOverlayBackStack } from '~/composables/useOverlayBackStack'

const props = defineProps<{ openingButton: HTMLButtonElement }>()
const emit = defineEmits<{ close: [] }>()
const { t } = useI18n()
const qualityDialog = ref<HTMLDialogElement | null>(null)
const overlayId = `wheel-building-quality-${useId()}`
const dialogTitleId = `${overlayId}-title`
const overlayStack = useOverlayBackStack()
provide('guideImageLightboxHost', qualityDialog)

function closeTopWheelBuildingOverlay() {
  const topOverlay = overlayStack.activeLayers.value.at(-1)
  if (topOverlay) void overlayStack.close(topOverlay.id)
}

onMounted(() => {
  qualityDialog.value?.showModal()
  overlayStack.open(overlayId, reason => {
    qualityDialog.value?.close()
    emit('close')
    if (reason !== 'navigate') props.openingButton.focus({ preventScroll: true })
  }, { mode: 'push' })
})

onBeforeUnmount(() => {
  qualityDialog.value?.close()
  overlayStack.unregisterClosedOverlay(overlayId)
})
</script>

<style scoped>
:global(html:has(.wheel-building-quality-dialog[open])) {
  overflow: hidden;
}

.wheel-building-quality-dialog {
  position: fixed;
  inset: 0;
  width: calc(100% - 3rem);
  height: min(84dvh, 60rem);
  max-width: none;
  max-height: none;
  margin: auto;
  padding: 0;
  overflow: hidden;
  border: 1px solid var(--tz-border-subtle);
  border-radius: 1rem;
  background: var(--tz-card-surface);
  color: var(--tz-text-primary);
}

.wheel-building-quality-dialog[open] {
  display: flex;
  flex-direction: column;
}

.wheel-building-quality-dialog::backdrop { background: rgb(15 23 42 / 65%); }

.wheel-building-quality-dialog__header {
  display: flex;
  flex: none;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  padding: 0.75rem 1rem;
  border-bottom: 1px solid var(--tz-border-subtle);
  font-weight: 600;
}

.wheel-building-quality-dialog__content {
  position: relative;
  flex: 1;
  min-height: 0;
  padding: 1rem;
  overflow: auto;
  overscroll-behavior: contain;
}

@media (max-width: 767px) {
  .wheel-building-quality-dialog {
    inset: auto 2px 0;
    width: calc(100% - 4px);
    height: 80dvh;
    margin: 0;
    border-radius: 1rem 1rem 0 0;
  }

  .wheel-building-quality-dialog__content {
    padding-bottom: calc(1rem + env(safe-area-inset-bottom, 0px));
  }

  @media (prefers-reduced-motion: no-preference) {
    .wheel-building-quality-dialog[open] { animation: wheel-building-sheet-enter 220ms ease-out; }
  }
}

@keyframes wheel-building-sheet-enter {
  from { transform: translateY(100%); }
  to { transform: translateY(0); }
}
</style>
