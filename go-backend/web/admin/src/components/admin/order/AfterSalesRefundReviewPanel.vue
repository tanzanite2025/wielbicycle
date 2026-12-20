<template>
  <section v-if="isRefundReviewCase" class="space-y-3 border-t border-dashed pt-5">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div>
        <h3 class="text-sm font-black uppercase text-foreground">{{ t('afterSales.refundReview.title') }}</h3>
        <p class="mt-1 text-[14px] text-muted-foreground">
          {{ t('afterSales.refundReview.description') }}
        </p>
      </div>
      <span class="status-mark" :class="refundReviewStatusClass">
        {{ refundReviewStatusLabel }}
      </span>
    </div>

    <div v-if="!canEditRefundReview && !canDecideRefundReview && !refundReview" class="rounded-lg border border-dashed p-4 text-sm text-muted-foreground">
      {{ t('afterSales.refundReview.unavailable') }}
    </div>

    <div v-else class="space-y-4 rounded-lg border bg-muted/15 p-4">
      <div class="grid gap-4 sm:grid-cols-[minmax(0,1fr)_140px]">
        <label class="block space-y-1.5">
          <span class="field-label">{{ t('afterSales.refundReview.proposedAmount') }}</span>
          <Input
            v-model="refundForm.amount"
            type="number"
            min="0"
            step="1"
            :max="refundMaximumAmountMinor || undefined"
            :disabled="!canEditRefundReview || refundSubmitting"
          />
          <span class="text-[14px] text-muted-foreground">
            {{ t('afterSales.refundReview.maximumAmount', { amount: formatMoney(record?.refund_review_maximum_amount_minor, record?.refund_review_currency) }) }}
          </span>
        </label>
        <div class="space-y-1.5">
          <span class="field-label">{{ t('afterSales.refundReview.currency') }}</span>
          <div class="currency-box font-mono">
            {{ record?.refund_review_currency || '-' }}
          </div>
        </div>
      </div>

      <label v-if="canEditRefundReview" class="block space-y-1.5">
        <span class="field-label">{{ t('afterSales.refundReview.requestNotes') }}</span>
        <Textarea
          v-model="refundForm.requestNotes"
          rows="3"
          maxlength="2000"
          :disabled="refundSubmitting"
          :placeholder="t('afterSales.refundReview.requestNotesPlaceholder')"
        />
      </label>
      <div v-else class="rounded-md border border-dashed p-3 text-[14px] text-muted-foreground">
        <span class="font-bold text-foreground">{{ t('afterSales.refundReview.requestNotes') }}:</span> {{ refundReview?.request_notes || '-' }}
      </div>

      <div v-if="refundReview" class="grid gap-3 text-[14px] sm:grid-cols-2">
        <div class="rounded-md border border-dashed p-3">
          <span class="field-label">{{ t('afterSales.refundReview.createdBy') }}</span>
          <p class="mt-1 font-bold">{{ refundReview.creator_name || operatorFallback(refundReview.created_by) }}</p>
        </div>
        <div class="rounded-md border border-dashed p-3">
          <span class="field-label">{{ t('afterSales.refundReview.reviewedBy') }}</span>
          <p class="mt-1 font-bold">{{ refundReview.reviewer_name || operatorFallback(refundReview.reviewed_by_id) }}</p>
        </div>
      </div>

      <div v-if="canEditRefundReview" class="flex justify-end">
        <Button type="button" :disabled="refundSubmitting || !canSaveRefundReview" @click="saveRefundReview">
          <Save :class="['size-4', refundSubmitting ? 'animate-pulse' : '']" />
          {{ refundSubmitting ? t('afterSales.refundReview.saving') : refundReview ? t('afterSales.refundReview.updateDraft') : t('afterSales.refundReview.submitDraft') }}
        </Button>
      </div>

      <div v-if="canDecideRefundReview" class="space-y-3 border-t border-dashed pt-4">
        <label class="block space-y-1.5">
          <span class="field-label">{{ t('afterSales.refundReview.decisionNotes') }}</span>
          <Textarea
            v-model="refundForm.decisionNotes"
            rows="3"
            maxlength="2000"
            :disabled="refundSubmitting"
            :placeholder="t('afterSales.refundReview.decisionNotesPlaceholder')"
          />
        </label>
        <div class="flex flex-wrap justify-end gap-2">
          <Button type="button" variant="outline" :disabled="refundSubmitting || !canDecide" @click="decideRefundReview('rejected')">
            <X class="size-4" />
            {{ t('afterSales.refundReview.reject') }}
          </Button>
          <Button type="button" variant="outline" :disabled="refundSubmitting || !canDecide" @click="decideRefundReview('cancelled')">
            {{ t('afterSales.refundReview.cancel') }}
          </Button>
          <Button type="button" :disabled="refundSubmitting || !canDecide" @click="decideRefundReview('approved')">
            <Check class="size-4" />
            {{ t('afterSales.refundReview.approve') }}
          </Button>
        </div>
      </div>

      <div v-if="canCreatePendingRefund" class="space-y-3 border-t border-dashed pt-4">
        <div class="rounded-md border border-dashed bg-background/70 p-3 text-[14px] text-muted-foreground">
          {{ t('afterSales.refundReview.pendingAmount', { amount: formatMoney(refundReview?.proposed_amount_minor, refundReview?.currency) }) }}
        </div>
        <label class="flex items-start gap-2 rounded-md border border-dashed p-3 text-[14px] font-bold text-muted-foreground">
          <input v-model="refundForm.draftConfirmed" type="checkbox" class="mt-0.5 size-4 accent-primary" :disabled="refundSubmitting" />
          {{ t('afterSales.refundReview.confirmPending') }}
        </label>
        <div class="flex justify-end">
          <Button type="button" :disabled="refundSubmitting || !refundForm.draftConfirmed" @click="createPendingRefund">
            <FilePlus2 :class="['size-4', refundSubmitting ? 'animate-pulse' : '']" />
            {{ refundSubmitting ? t('afterSales.refundReview.creating') : t('afterSales.refundReview.createPending') }}
          </Button>
        </div>
      </div>

      <div v-else-if="refundReview?.linked_refund_id" class="rounded-md border border-dashed bg-background/70 p-3 text-[14px] text-muted-foreground">
        <span class="font-bold text-foreground">{{ t('afterSales.refundReview.pendingRefund') }}:</span> #{{ refundReview.linked_refund_id }}. {{ t('afterSales.refundReview.paymentChannelNextStep') }}
      </div>

      <div v-if="refundReview && !canDecideRefundReview" class="rounded-md border border-dashed p-3 text-[14px] text-muted-foreground">
        <span class="font-bold text-foreground">{{ t('afterSales.refundReview.decisionExplanation') }}:</span> {{ refundReview.decision_notes || t('afterSales.refundReview.notEntered') }}
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, reactive, watch } from 'vue'
import { Check, FilePlus2, Save, X } from '@lucide/vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import type { AfterSalesCase, AfterSalesRefundReview } from '@/api/afterSales'
import { useAdminI18n } from '@/i18n'
import { isAfterSalesRefundType } from '@/lib/afterSalesPresentation'
import { formatMinorMoney } from '@/lib/dashboardPresentation'

const props = withDefaults(defineProps<{
  record?: AfterSalesCase | null
  refundSubmitting?: boolean
}>(), {
  record: null,
  refundSubmitting: false,
})

const { t } = useAdminI18n()

const emit = defineEmits<{
  (event: 'save-refund-review', proposedAmount: number, currency: string, requestNotes: string): void
  (event: 'decide-refund-review', status: 'approved' | 'rejected' | 'cancelled', decisionNotes: string): void
  (event: 'create-pending-refund'): void
}>()

const refundForm = reactive({ amount: '', requestNotes: '', decisionNotes: '', draftConfirmed: false })

const refundReview = computed<AfterSalesRefundReview | null>(() => props.record?.refund_review || null)
const isRefundReviewCase = computed(() => isAfterSalesRefundType(props.record?.type))
const refundMaximumAmountMinor = computed(() => Number(props.record?.refund_review_maximum_amount_minor || 0))
const canEditRefundReview = computed(() => (
  isRefundReviewCase.value &&
  props.record?.status === 'resolving' &&
  (!refundReview.value || refundReview.value.status === 'pending')
))
const canDecideRefundReview = computed(() => canEditRefundReview.value && Boolean(refundReview.value))
const canCreatePendingRefund = computed(() => (
  isRefundReviewCase.value &&
  props.record?.status === 'resolving' &&
  refundReview.value?.status === 'approved' &&
  !refundReview.value.linked_refund_id
))
const canDecide = computed(() => Boolean(refundForm.decisionNotes.trim()))
const canSaveRefundReview = computed(() => (
  Number(refundForm.amount) > 0 &&
  Boolean(refundForm.requestNotes.trim()) &&
  Number(refundForm.amount) <= refundMaximumAmountMinor.value
))
const refundReviewStatusLabel = computed(() => {
  const status = refundReview.value?.status || ''
  const knownStatuses = ['pending', 'approved', 'rejected', 'cancelled']
  return knownStatuses.includes(status) ? t(`afterSales.refundReview.${status}`) : t('afterSales.refundReview.notSubmitted')
})
const refundReviewStatusClass = computed(() => ({
  pending: 'status-amber',
  approved: 'status-green',
  rejected: 'status-coral',
  cancelled: 'status-gray',
}[refundReview.value?.status || ''] || 'status-gray'))

const formatMoney = (amount?: number | string | null, currency?: string | null): string => (
  amount != null && currency ? formatMinorMoney(amount, currency) : '-'
)
const operatorFallback = (id?: string | number | null): string => Number(id || 0) > 0
  ? t('afterSales.refundReview.operatorAccount', { userId: id || 0 })
  : t('afterSales.refundReview.operatorNotProcessed')

const resetForm = (): void => {
  refundForm.amount = props.record?.refund_review?.proposed_amount_minor
    ? String(props.record.refund_review.proposed_amount_minor)
    : props.record?.refund_review_maximum_amount_minor
      ? String(props.record.refund_review_maximum_amount_minor)
      : ''
  refundForm.requestNotes = props.record?.refund_review?.request_notes || ''
  refundForm.decisionNotes = ''
  refundForm.draftConfirmed = false
}

const saveRefundReview = (): void => {
  if (!canSaveRefundReview.value) return
  emit(
    'save-refund-review',
    Number(refundForm.amount),
    props.record?.refund_review_currency || '',
    refundForm.requestNotes.trim(),
  )
}

const decideRefundReview = (status: 'approved' | 'rejected' | 'cancelled'): void => {
  if (!canDecide.value) return
  emit('decide-refund-review', status, refundForm.decisionNotes.trim())
}

const createPendingRefund = (): void => {
  if (!canCreatePendingRefund.value || !refundForm.draftConfirmed) return
  emit('create-pending-refund')
}

watch(
  () => [props.record?.id, props.record?.status, props.record?.refund_review?.status, props.record?.refund_review?.proposed_amount_minor],
  () => resetForm(),
  { immediate: true },
)
</script>

<style scoped>
.field-label {
  display: block;
  color: hsl(var(--muted-foreground) / 0.7);
  font-size: 14px;
  font-weight: 900;
  letter-spacing: 0.12em;
  text-transform: uppercase;
}

.currency-box {
  display: flex;
  height: 2.5rem;
  align-items: center;
  border: 1px dashed hsl(var(--border) / 0.8);
  border-radius: 0.375rem;
  padding: 0 0.75rem;
  font-size: 0.875rem;
  font-weight: 700;
}

.status-mark {
  display: inline-flex;
  align-items: center;
  border-radius: 999px;
  padding: 0.25rem 0.55rem;
  font-size: 14px;
  font-weight: 800;
  white-space: nowrap;
}

.status-gray { background: rgb(148 163 184 / 0.12); color: rgb(71 85 105); }
.status-green { background: rgb(16 185 129 / 0.12); color: rgb(4 120 87); }
.status-amber { background: rgb(245 158 11 / 0.14); color: rgb(180 83 9); }
.status-coral { background: rgb(244 63 94 / 0.12); color: rgb(190 24 93); }
</style>
