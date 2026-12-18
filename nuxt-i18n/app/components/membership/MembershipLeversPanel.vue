<template>
  <section class="company-section membership-section membership-levers">
    <div class="membership-details">
      <div class="tier-table">
        <h4>{{ t('resourcesMembershipLevers.levels.title', 'Membership Levels') }}</h4>
        <div v-if="tierConfigs?.length" class="table-wrapper">
          <table>
            <thead>
              <tr>
                <th>{{ t('resourcesMembershipLevers.levels.header.level', 'Level') }}</th>
                <th>{{ t('resourcesMembershipLevers.levels.header.pointsRequired', 'Points Required') }}</th>
                <th>{{ t('resourcesMembershipLevers.levels.header.discountRate', 'Discount Rate') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="tier in tierConfigs" :key="tier.id ?? tier.key">
                <td>{{ displayTierName(tier) }}</td>
                <td>{{ tier.min }}{{ tier.max !== null ? `–${tier.max}` : '+' }}</td>
                <td>{{ tier.discount }}%</td>
              </tr>
            </tbody>
          </table>
        </div>
        <p v-else role="status">
          {{ tierConfigs ? notConfiguredText : membershipConfigStatusText(tierConfigsLoading) }}
        </p>
      </div>

      <div class="points-rules">
        <h4>{{ t('resourcesMembershipLevers.points.title', 'Points Rules') }}</h4>
        <div v-if="loyaltyRules" class="rule-list">
          <div v-for="rule in pointRuleItems" :key="rule.key" class="rule-item">
            <div class="rule-title">{{ rule.title }}</div>
            <div class="rule-desc">{{ rule.description }}</div>
          </div>
        </div>
        <p v-else role="status">{{ membershipConfigStatusText(loyaltyRulesLoading) }}</p>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from '#imports'
import { usePageMessages } from '~/composables/usePageMessages'
import {
  usePublicMembershipLevelConfigurations,
  usePublicMembershipPointsRules,
  type PublicMembershipLevelConfiguration,
} from '~/composables/usePublicMembershipLevelsAndPointsRules'

const { tierConfigs, tierConfigsLoading, loadPublicMembershipLevelConfigurations } = usePublicMembershipLevelConfigurations()
const { loyaltyRules, loyaltyRulesLoading, loadPublicMembershipPointsRules } = usePublicMembershipPointsRules()
const publicMembershipRequestsStarted = ref(false)

onMounted(() => {
  void loadPublicMembershipLevelConfigurations()
  void loadPublicMembershipPointsRules()
  publicMembershipRequestsStarted.value = true
})

const { locale, t, te } = useI18n()
const { loadPageMessages } = usePageMessages('resourcesMembershipLevers')

await loadPageMessages(locale.value)

watch(locale, (nextLocale) => {
  void loadPageMessages(nextLocale)
})

const normalizeLevelKey = (value: string) =>
  value.toLowerCase().trim().replace(/\s+/g, '-')

const displayTierName = (tier: PublicMembershipLevelConfiguration) =>
  t(`resourcesMembershipLevers.levels.rows.${normalizeLevelKey(tier.key)}`, tier.name)

const hasRuleNumber = (value: number | null | undefined): value is number =>
  typeof value === 'number' && Number.isFinite(value)

const formatRuleNumber = (value: number) =>
  Number.isInteger(value) ? String(value) : value.toFixed(2).replace(/\.?0+$/, '')

const translateWithFallback = (
  key: string,
  params: Record<string, string | number>,
  fallback: string,
) => te(key) ? t(key, params) : fallback

const formatPoints = (value: number) => {
  const points = formatRuleNumber(value)
  return value === 1
    ? translateWithFallback(
        'resourcesMembershipLevers.points.pointValueSingular',
        { points },
        `${points} Point`,
      )
    : translateWithFallback(
        'resourcesMembershipLevers.points.pointsValue',
        { points },
        `${points} Points`,
      )
}

const notConfiguredText = computed(() =>
  t('resourcesMembershipLevers.points.notConfigured', 'Not configured'),
)

const membershipConfigStatusText = (loading: boolean) => !publicMembershipRequestsStarted.value || loading
  ? t('common.loading', 'Loading…')
  : t('resourcesMembershipLevers.configurationUnavailable', 'Membership configuration is temporarily unavailable.')

const pointsBaseCurrency = computed(() =>
  loyaltyRules.value?.points_base_currency || 'USD',
)

const purchaseEarnRuleDescription = computed(() => {
  const pointsPerUnit = loyaltyRules.value?.purchase_earn_points_per_currency_unit
  if (!hasRuleNumber(pointsPerUnit)) return notConfiguredText.value
  if (loyaltyRules.value?.enabled === false || pointsPerUnit <= 0) {
    return t(
      'resourcesMembershipLevers.points.purchaseEarnDisabled',
      'Purchase earning is not enabled',
    )
  }

  return translateWithFallback(
    'resourcesMembershipLevers.points.purchaseEarnRule',
    {
      points: formatPoints(pointsPerUnit),
      currency: pointsBaseCurrency.value,
    },
    `${formatPoints(pointsPerUnit)} per 1 ${pointsBaseCurrency.value} of product amount after discounts, awarded after order completion`,
  )
})

const checkInRuleDescription = computed(() => {
  const base = loyaltyRules.value?.checkin_base_points
  if (!hasRuleNumber(base)) return notConfiguredText.value
  const max = loyaltyRules.value?.checkin_max_points
  const bonus = loyaltyRules.value?.checkin_streak_bonus_points
  const interval = loyaltyRules.value?.checkin_streak_interval_days
  const hasStreakBonus = hasRuleNumber(bonus) && hasRuleNumber(interval) && bonus > 0 && interval > 0
  const checkInEnabled = loyaltyRules.value?.checkin_enabled ?? (base > 0 || (hasStreakBonus && hasRuleNumber(max) && max > 0))
  if (loyaltyRules.value?.enabled === false || !checkInEnabled) {
    return t(
      'resourcesMembershipLevers.points.checkinDisabled',
      'Daily check-in points are not enabled',
    )
  }

  const parts: string[] = []
  if (base > 0) {
    parts.push(translateWithFallback(
      'resourcesMembershipLevers.points.checkinBaseRule',
      { base: formatPoints(base) },
      `${formatPoints(base)} per check-in`,
    ))
  }

  if (hasRuleNumber(max) && max > base) {
    parts.push(translateWithFallback(
      'resourcesMembershipLevers.points.checkinMaxRule',
      { max: formatPoints(max) },
      `up to ${formatPoints(max)}`,
    ))
  }

  if (hasStreakBonus && (!hasRuleNumber(max) || max > base)) {
    parts.push(translateWithFallback(
      'resourcesMembershipLevers.points.checkinStreakRule',
      { bonus: formatPoints(bonus), interval: formatRuleNumber(interval) },
      `+${formatPoints(bonus)} every ${formatRuleNumber(interval)} consecutive days`,
    ))
  }

  return parts.join('; ')
})

const pointRuleItems = computed(() => [
  {
    key: 'purchase',
    title: t('resourcesMembershipLevers.points.purchaseEarn', 'Order completion'),
    description: purchaseEarnRuleDescription.value,
  },
  {
    key: 'checkin',
    title: t('resourcesMembershipLevers.points.checkin', 'Daily check-in'),
    description: checkInRuleDescription.value,
  },
])
</script>
