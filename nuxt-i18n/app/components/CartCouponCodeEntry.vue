<template>
  <div class="space-y-2 text-sm">
    <form v-if="!selectedCouponCode" class="flex items-end gap-2" @submit.prevent="applyEnteredCouponCode">
      <label class="min-w-0 flex-1">
        <span class="mb-1 block tz-text-secondary">{{ t('checkout.stepper.review.coupon') }}</span>
        <input v-model="enteredCode" type="text" autocapitalize="characters" spellcheck="false"
          :placeholder="t('checkout.stepper.review.couponPlaceholder')" :disabled="disabled || isApplyingCoupon"
          class="w-full rounded-lg border tz-border-subtle tz-surface-card px-3 py-2 tz-text-primary" />
      </label>
      <button type="submit" :disabled="disabled || isApplyingCoupon || !enteredCode.trim()"
        class="rounded-lg border tz-border-strong px-3 py-2 font-medium disabled:opacity-50">
        {{ t(isApplyingCoupon ? 'checkout.stepper.review.applyingCoupon' : 'checkout.stepper.review.applyCoupon') }}
      </button>
    </form>
    <div v-else class="flex items-center justify-between gap-2">
      <span class="min-w-0 break-words">{{ t('checkout.stepper.review.coupon') }} · {{ selectedCouponCode }}</span>
      <button type="button" :disabled="disabled" class="shrink-0 underline" @click="discount.removeCoupon()">
        {{ t('cartDrawer.actions.remove') }}
      </button>
    </div>
    <p v-if="showDiscount && couponPreview" class="flex justify-between gap-2" role="status">
      <span>{{ t('checkout.stepper.summary.couponDiscount') }}</span>
      <span>−{{ formatMinorMoney(couponPreview.discount_minor, couponPreview.currency) }}</span>
    </p>
    <p v-if="couponError" role="alert" class="text-sm text-red-600">{{ couponError }}</p>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from '#imports'
import type { useCartDiscount } from '~/composables/cart/useCartDiscount'
import { formatMinorMoney } from '~/utils/money'

const props = defineProps<{
  discount: ReturnType<typeof useCartDiscount>
  currency: string
  signedIn: boolean
  disabled: boolean
  showDiscount?: boolean
}>()
const { t } = useI18n()
const { selectedCouponCode, couponPreview, couponError, isApplyingCoupon } = props.discount
const enteredCode = ref('')

async function applyEnteredCouponCode() {
  if (props.disabled || isApplyingCoupon.value) return
  if (!props.signedIn) {
    couponError.value = t('checkout.modal.messages.loginRequired')
    return
  }
  if (await props.discount.applyCoupon(enteredCode.value, props.currency)) enteredCode.value = ''
}
</script>
