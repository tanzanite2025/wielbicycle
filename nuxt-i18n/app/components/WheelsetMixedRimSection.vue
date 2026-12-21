<template>
  <div class="wheelset-guide-subsection">
    <p class="wheelset-guide-step__body">
      {{ t('guidesWheelsetBuyersSample.customBuilds.mixedRim.body') }}
    </p>

    <div class="wheelset-guide-panel-grid wheelset-guide-panel-grid--two">
      <section class="wheelset-guide-panel">
        <strong>{{ t('guidesWheelsetBuyersSample.customBuilds.mixedRim.mixedDepth.title') }}</strong>
        <p>{{ t('guidesWheelsetBuyersSample.customBuilds.mixedRim.mixedDepth.body') }}</p>
      </section>

      <section class="wheelset-guide-panel">
        <strong>{{ t('guidesWheelsetBuyersSample.customBuilds.mixedRim.mixedExternalWidth.title') }}</strong>
        <p>{{ t('guidesWheelsetBuyersSample.customBuilds.mixedRim.mixedExternalWidth.body') }}</p>
      </section>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from '#imports'

const { t } = useI18n()
</script>
