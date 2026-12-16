<template>
  <div class="wheelset-selection-assistant-flow">
    <BicycleModelWheelsetFitmentSelector
      :source="props.source"
      @contact-support="handleBikeModelContactSupport"
    />
  </div>
</template>

<script setup lang="ts">
import BicycleModelWheelsetFitmentSelector from '~/components/wheelset-selection/BicycleModelWheelsetFitmentSelector.vue'
import {
  type WheelsetSelectionAssistantSource,
  type WheelsetSelectionRequestDraft,
} from '~/types/wheelsetSelectionAssistant'

const props = withDefaults(defineProps<{
  source?: WheelsetSelectionAssistantSource
}>(), {
  source: 'guides/wheelset-buyers',
})
const emit = defineEmits<{
  contactSupport: [draft: WheelsetSelectionRequestDraft]
}>()

const copyWheelsetSelectionRequestMessageToClipboard = async (message: string) => {
  if (!import.meta.client) return false

  try {
    if (navigator.clipboard?.writeText) {
      await navigator.clipboard.writeText(message)
      return true
    }
  } catch {
    // Fall through to the selection-based clipboard fallback.
  }

  const previouslyFocusedElement = document.activeElement
  const copyTextArea = document.createElement('textarea')
  copyTextArea.value = message
  copyTextArea.readOnly = true
  copyTextArea.style.position = 'fixed'
  copyTextArea.style.opacity = '0'

  try {
    document.body.appendChild(copyTextArea)
    copyTextArea.select()
    return document.execCommand('copy')
  } catch {
    return false
  } finally {
    copyTextArea.remove()
    if (previouslyFocusedElement instanceof HTMLElement) {
      previouslyFocusedElement.focus({ preventScroll: true })
    }
  }
}

const copyAndSendWheelsetSelectionRequest = async (draft: WheelsetSelectionRequestDraft) => {
  if (import.meta.client) {
    try {
      await copyWheelsetSelectionRequestMessageToClipboard(draft.message)
    } catch {
      // Sending through the customer chat still proceeds if clipboard access is unavailable.
    }
  }

  emit('contactSupport', draft)
}

const handleBikeModelContactSupport = (draft: WheelsetSelectionRequestDraft) => {
  void copyAndSendWheelsetSelectionRequest(draft)
}
</script>

<style scoped>
.wheelset-selection-assistant-flow {
  display: flex;
  width: 100%;
  height: 100%;
  min-height: 0;
  overflow: hidden;
}
</style>
