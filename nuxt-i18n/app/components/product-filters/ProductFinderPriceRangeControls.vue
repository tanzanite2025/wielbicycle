<template>
  <div class="product-finder-price-range" role="group" :aria-label="t('filter.priceRange', 'Price range')">
    <span class="product-finder-price-range__label">
      <span>{{ t('filter.price', 'Price') }}</span>
      <strong>{{ currency }}</strong>
    </span>
    <input
      v-model.number="minimumPriceInput"
      class="product-finder-price-range__number"
      type="number"
      min="0"
      step="1"
      inputmode="numeric"
      aria-label="Minimum price"
      @change="normalizeProductFinderPriceInputs"
    >
    <div class="product-finder-price-range__track" :style="{ background: priceTrackBackground }">
      <input
        class="product-finder-price-range__slider"
        type="range"
        min="0"
        :max="priceSliderMaximum"
        :step="priceRangeStep"
        :value="priceRange[0]"
        aria-label="Minimum price slider"
        @input="updateMinimumPriceFromSlider"
      >
      <input
        class="product-finder-price-range__slider"
        type="range"
        min="0"
        :max="priceSliderMaximum"
        :step="priceRangeStep"
        :value="priceRange[1]"
        aria-label="Maximum price slider"
        @input="updateMaximumPriceFromSlider"
      >
    </div>
    <input
      v-model.number="maximumPriceInput"
      class="product-finder-price-range__number"
      type="number"
      min="0"
      step="1"
      inputmode="numeric"
      aria-label="Maximum price"
      @change="normalizeProductFinderPriceInputs"
    >
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from '#imports'

const props = defineProps<{
  currency: string
  defaultMaximum: number
}>()

const priceRange = defineModel<[number, number]>({ required: true })
const { t } = useI18n()
const minimumPriceInput = ref<number | string>(priceRange.value[0])
const maximumPriceInput = ref<number | string>(priceRange.value[1])
const priceRangeStep = 10
const priceSliderMaximum = computed(() => Math.max(props.defaultMaximum, priceRange.value[1], priceRangeStep))
const priceTrackBackground = computed(() => {
  const start = priceRange.value[0] / priceSliderMaximum.value * 100
  const end = priceRange.value[1] / priceSliderMaximum.value * 100
  const trackColor = 'var(--tz-border-subtle, #d8e0e5)'
  return 'linear-gradient(to right, ' + trackColor + ' ' + start + '%, #059669 ' + start + '%, #059669 ' + end + '%, ' + trackColor + ' ' + end + '%)'
})

watch(priceRange, ([minimum, maximum]) => {
  minimumPriceInput.value = minimum
  maximumPriceInput.value = maximum
})

function normalizeProductFinderPriceInputs() {
  const rawMinimum = Number(minimumPriceInput.value)
  const rawMaximum = Number(maximumPriceInput.value)
  const minimum = Number.isFinite(rawMinimum) ? Math.max(0, Math.round(rawMinimum)) : 0
  const maximum = Number.isFinite(rawMaximum) ? Math.max(0, Math.round(rawMaximum)) : props.defaultMaximum
  priceRange.value = [Math.min(minimum, maximum), Math.max(minimum, maximum)]
}

function updateMinimumPriceFromSlider(event: Event) {
  const input = event.target as HTMLInputElement
  const maximum = priceRange.value[1]
  const minimum = Math.min(input.valueAsNumber, maximum)
  input.valueAsNumber = minimum
  priceRange.value = [minimum, maximum]
}

function updateMaximumPriceFromSlider(event: Event) {
  const input = event.target as HTMLInputElement
  const minimum = priceRange.value[0]
  const maximum = Math.max(input.valueAsNumber, minimum)
  input.valueAsNumber = maximum
  priceRange.value = [minimum, maximum]
}
</script>

<style scoped>
.product-finder-price-range {
  display: grid;
  grid-template-columns: auto minmax(4rem, 6rem) minmax(8rem, 1fr) minmax(4rem, 6rem);
  align-items: center;
  gap: 0.55rem;
  margin-top: 0.75rem;
}

.product-finder-price-range__label {
  display: inline-flex;
  align-items: baseline;
  gap: 0.35rem;
  color: var(--tz-text-primary, #18212b);
  font-size: 0.78rem;
  font-weight: 760;
  letter-spacing: 0.06em;
  text-transform: uppercase;
  white-space: nowrap;
}

.product-finder-price-range__label strong {
  color: #047857;
  font-size: 0.72rem;
  letter-spacing: 0.03em;
}

.product-finder-price-range__number {
  box-sizing: border-box;
  width: 100%;
  min-width: 0;
  min-height: 2.25rem;
  padding: 0.25rem 0.45rem;
  border: 1px solid rgba(20, 32, 43, 0.16);
  border-radius: 0.55rem;
  background: var(--tz-surface-subtle, #f8fafb);
  color: var(--tz-text-primary, #18212b);
  font: inherit;
  font-size: 0.82rem;
  text-align: center;
}

.product-finder-price-range__track {
  position: relative;
  display: flex;
  height: 1.5rem;
  min-width: 0;
  align-items: center;
  border-radius: 999px;
  background: var(--tz-border-subtle, #d8e0e5);
}

.product-finder-price-range__slider {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 1.5rem;
  margin: 0;
  appearance: none;
  background: transparent;
  pointer-events: none;
}

.product-finder-price-range__slider::-webkit-slider-thumb {
  width: 1rem;
  height: 1rem;
  appearance: none;
  border: 2px solid #fff;
  border-radius: 50%;
  background: #059669;
  box-shadow: 0 1px 4px rgba(15, 23, 42, 0.28);
  cursor: pointer;
  pointer-events: auto;
}

.product-finder-price-range__slider::-moz-range-thumb {
  width: 0.75rem;
  height: 0.75rem;
  border: 2px solid #fff;
  border-radius: 50%;
  background: #059669;
  box-shadow: 0 1px 4px rgba(15, 23, 42, 0.28);
  cursor: pointer;
  pointer-events: auto;
}

@media (max-width: 600px) {
  .product-finder-price-range {
    grid-template-columns: auto minmax(3.5rem, 4rem) minmax(2rem, 1fr) minmax(3.5rem, 4rem);
    gap: 0.3rem;
  }

  .product-finder-price-range__label {
    gap: 0.2rem;
    font-size: 0.7rem;
  }

  .product-finder-price-range__label strong {
    font-size: 0.66rem;
  }

  .product-finder-price-range__number {
    min-height: 2.1rem;
    padding-inline: 0.25rem;
    font-size: 0.76rem;
  }
}
</style>
