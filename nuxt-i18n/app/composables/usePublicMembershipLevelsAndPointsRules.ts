import { ref } from 'vue'
import { useApiRequest } from '~/composables/useApiRequest'
import { isExpectedOptionalConfigMiss, logUnexpectedApiError } from '~/utils/storefrontApiFailures'

export interface PublicMembershipLevelConfiguration {
  id?: number
  key: string
  name: string
  min: number
  max: number | null
  discount: string
}

interface PublicMembershipPointsRules {
  enabled: boolean
  checkin_enabled: boolean | null
  points_base_currency: string
  purchase_earn_points_per_currency_unit: number | null
  checkin_base_points: number | null
  checkin_streak_interval_days: number | null
  checkin_streak_bonus_points: number | null
  checkin_max_points: number | null
}

type MembershipConfigurationRecord = Record<string, unknown>
type MembershipLevelResponse = MembershipConfigurationRecord[] | { tiers?: MembershipConfigurationRecord[] }
type MembershipPointsRulesResponse = MembershipConfigurationRecord & { data?: MembershipConfigurationRecord }

const parseConfiguredNumber = (value: unknown) => {
  if (typeof value !== 'number' && (typeof value !== 'string' || !value.trim())) return null
  const parsedValue = Number(value)
  return Number.isFinite(parsedValue) ? parsedValue : null
}

export const normalizeMembershipDiscountPercentage = (value: unknown): string | null => {
  if (typeof value !== 'number' && typeof value !== 'string') return null
  const decimal = String(value).trim()
  if (!/^\d+(?:\.\d+)?$/.test(decimal) || Number(decimal) > 100) return null
  return decimal.includes('.') ? decimal.replace(/0+$/, '').replace(/\.$/, '') : decimal
}

const normalizeMembershipLevelConfiguration = (tier: MembershipConfigurationRecord): PublicMembershipLevelConfiguration | null => {
  const name = String(tier?.name ?? tier?.label ?? tier?.key ?? '')
  const keySource = String(tier?.key ?? (name || tier?.id || ''))
  const configuredMaxPoints = tier?.max_points ?? tier?.max
  const maxPoints = parseConfiguredNumber(configuredMaxPoints)
  const id = parseConfiguredNumber(tier?.id)
  const minPoints = parseConfiguredNumber(tier?.min_points ?? tier?.min)
  const discount = normalizeMembershipDiscountPercentage(tier?.discount_rate_decimal)
  if (!keySource || minPoints === null || !Number.isSafeInteger(minPoints) || minPoints < 0 || discount === null) return null
  if (configuredMaxPoints != null && (maxPoints === null || !Number.isSafeInteger(maxPoints))) return null
  if (maxPoints !== null && maxPoints !== -1 && maxPoints < minPoints) return null

  return {
    id: id !== null && id > 0 ? id : undefined,
    key: keySource.toLowerCase().replace(/\s+/g, '-'),
    name: name || keySource.toUpperCase(),
    min: minPoints,
    max: maxPoints === -1 ? null : maxPoints,
    discount,
  }
}

const normalizeMembershipPointsRules = (raw: MembershipConfigurationRecord | null): PublicMembershipPointsRules | null => {
  if (!raw || typeof raw !== 'object' || Array.isArray(raw)) return null
  const purchaseEarnPoints = parseConfiguredNumber(raw.purchase_earn_points_per_currency_unit)
  const checkInBasePoints = parseConfiguredNumber(raw.checkin_base_points)
  if (purchaseEarnPoints === null && checkInBasePoints === null) return null

  return {
    enabled: raw.enabled !== false,
    checkin_enabled: typeof raw.checkin_enabled === 'boolean' ? raw.checkin_enabled : null,
    points_base_currency: String(raw.points_base_currency || raw.base_currency || 'USD').trim().toUpperCase() || 'USD',
    purchase_earn_points_per_currency_unit: purchaseEarnPoints,
    checkin_base_points: checkInBasePoints,
    checkin_streak_interval_days: parseConfiguredNumber(raw.checkin_streak_interval_days),
    checkin_streak_bonus_points: parseConfiguredNumber(raw.checkin_streak_bonus_points),
    checkin_max_points: parseConfiguredNumber(raw.checkin_max_points),
  }
}

export function usePublicMembershipLevelConfigurations() {
  const { request } = useApiRequest()
  const tierConfigs = ref<PublicMembershipLevelConfiguration[] | null>(null)
  const tierConfigsLoading = ref(false)
  let pendingMembershipLevelConfigurations: Promise<void> | undefined

  const loadPublicMembershipLevelConfigurations = () => {
    if (pendingMembershipLevelConfigurations) return pendingMembershipLevelConfigurations

    tierConfigsLoading.value = true
    pendingMembershipLevelConfigurations = request<MembershipLevelResponse | null>(
      '/marketing/loyalty/levels',
      { credentials: 'omit', cache: 'no-store' },
    ).then((response) => {
      const levels = Array.isArray(response) ? response : response?.tiers
      if (!Array.isArray(levels)) return
      const configuredLevels = levels.map(normalizeMembershipLevelConfiguration)
      if (configuredLevels.every(level => level !== null)) tierConfigs.value = configuredLevels
    }).catch((error) => {
      logUnexpectedApiError('Failed to load public membership levels:', error, isExpectedOptionalConfigMiss)
    }).finally(() => {
      pendingMembershipLevelConfigurations = undefined
      tierConfigsLoading.value = false
    })

    return pendingMembershipLevelConfigurations
  }

  return { tierConfigs, tierConfigsLoading, loadPublicMembershipLevelConfigurations }
}

export function usePublicMembershipPointsRules() {
  const { request } = useApiRequest()
  const loyaltyRules = ref<PublicMembershipPointsRules | null>(null)
  const loyaltyRulesLoading = ref(false)

  const loadPublicMembershipPointsRules = async () => {
    loyaltyRulesLoading.value = true
    try {
      const response = await request<MembershipPointsRulesResponse | null>(
        '/marketing/loyalty/rules',
        { credentials: 'omit', cache: 'no-store' },
      )
      loyaltyRules.value = normalizeMembershipPointsRules(response?.data ?? response) ?? loyaltyRules.value
    } catch (error) {
      logUnexpectedApiError('Failed to load public membership points rules:', error, isExpectedOptionalConfigMiss)
    } finally {
      loyaltyRulesLoading.value = false
    }
  }

  return { loyaltyRules, loyaltyRulesLoading, loadPublicMembershipPointsRules }
}
