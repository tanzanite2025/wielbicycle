/**
 * 账号的会员等级、积分和签到数据。
 */
import { ref, computed } from 'vue'
import { useAuth } from '~/composables/useAuth'
import {
  normalizeMembershipDiscountPercentage,
  usePublicMembershipLevelConfigurations,
  type PublicMembershipLevelConfiguration,
} from '~/composables/usePublicMembershipLevelsAndPointsRules'
import { isExpectedOptionalConfigMiss, logUnexpectedApiError } from '~/utils/storefrontApiFailures'

type LoyaltyRecord = Record<string, unknown>
type LoyaltyTierRecord = LoyaltyRecord & {
  min?: number | string | null
  max?: number | string | null
}
const toFiniteNumber = (value: unknown, fallback = 0) => {
  const numberValue = Number(value)
  return Number.isFinite(numberValue) ? numberValue : fallback
}

export function useMembership() {
  const auth = useAuth()
  const { tierConfigs, tierConfigsLoading, loadPublicMembershipLevelConfigurations } = usePublicMembershipLevelConfigurations()

  // ========== 用户数据 ==========
  const userData = computed(() => auth.user.value)
  const fetchedLoyalty = ref<{ userID: number; value: LoyaltyRecord | null } | null>(null)
  const loyalty = computed<LoyaltyRecord | null>(() => {
    const currentUserID = Number(userData.value?.id)
    if (fetchedLoyalty.value?.userID === currentUserID && fetchedLoyalty.value.value) {
      return fetchedLoyalty.value.value
    }
    const value = userData.value?.loyalty
    return value && typeof value === 'object' ? value as LoyaltyRecord : null
  })
  const isLogged = computed(() => !!userData.value)
  const points = computed<number>(() => toFiniteNumber(
    loyalty.value?.available_points
      ?? loyalty.value?.current_points
      ?? loyalty.value?.points,
  ))
  const recordedMembershipPoints = computed(() => loyalty.value?.total_points
    ?? loyalty.value?.available_points ?? loyalty.value?.current_points ?? loyalty.value?.points)
  const membershipPoints = computed(() => toFiniteNumber(recordedMembershipPoints.value))
  const profileInfo = computed(() => userData.value?.profile || null)

  // ========== 等级进度 ==========
  const configuredTierForCurrentUser = computed<PublicMembershipLevelConfiguration | null>(() => {
    if (!loyalty.value) return null
    const currentPoints = membershipPoints.value
    if (!tierConfigs.value) return null
    const levelByPoints = tierConfigs.value.find((tier) => {
      const max = tier.max === null ? Number.POSITIVE_INFINITY : tier.max
      return currentPoints >= tier.min && currentPoints <= max
    })
    if (recordedMembershipPoints.value != null) return levelByPoints ?? null
    if (levelByPoints) return levelByPoints

    const levelID = toFiniteNumber(loyalty.value?.member_level_id ?? loyalty.value?.level_id)
    return tierConfigs.value.find(tier => tier.id === levelID) || null
  })

  const levelName = computed<string>(() => {
    const configuredName = configuredTierForCurrentUser.value?.name
    if (configuredName) return configuredName
    if (tierConfigs.value && recordedMembershipPoints.value != null) return '—'
    return String(loyalty.value?.level || '—')
  })
  const topTierImage = computed<string>(() => String(loyalty.value?.top_tier_image || ''))

  const tiers = computed<LoyaltyTierRecord[]>(() => {
    const tierList = loyalty.value?.tiers
    if (!tierConfigs.value) return Array.isArray(tierList) ? tierList as LoyaltyTierRecord[] : []
    return tierConfigs.value.map(tier => ({
      id: tier.id,
      key: tier.key,
      name: tier.name,
      min: tier.min,
      max: tier.max === null ? -1 : tier.max,
      discount_rate_decimal: tier.discount,
    }))
  })

  const tierInfo = computed(() => {
    const pts = membershipPoints.value
    const tiersByThreshold = [...tiers.value].sort((first, second) => toFiniteNumber(first.min) - toFiniteNumber(second.min))
    const current = tiersByThreshold.find((tier) => {
      const minimum = toFiniteNumber(tier.min)
      const maximum = tier.max == null ? -1 : toFiniteNumber(tier.max, -1)
      return pts >= minimum && (maximum === -1 || pts <= maximum)
    }) ?? null
    const next = tiersByThreshold.find(tier => toFiniteNumber(tier.min) > pts) ?? null
    if (!current) return { current, next, pct: 0 }
    if (!next) return { current, next, pct: 100 }

    const start = toFiniteNumber(current.min)
    const end = toFiniteNumber(next.min)
    const pct = Math.floor(((pts - start) / (end - start)) * 100)
    return { current, next, pct }
  })

  // ========== 等级权益 ==========
  const levelDiscounts = computed(() => {
    const discountRate = tierConfigs.value
      ? configuredTierForCurrentUser.value?.discount ?? null
      : normalizeMembershipDiscountPercentage(loyalty.value?.discount_rate_decimal)
    return { discountRate }
  })

  const fetchLoyaltyInfo = async () => {
    const currentUserID = Number(userData.value?.id)
    if (!currentUserID) {
      fetchedLoyalty.value = null
      return
    }

    try {
      const response = await auth.request<any>('/marketing/loyalty/info')
      const rawLoyalty = response?.data && typeof response.data === 'object'
        ? response.data
        : response
      fetchedLoyalty.value = {
        userID: currentUserID,
        value: rawLoyalty && typeof rawLoyalty === 'object' ? rawLoyalty as LoyaltyRecord : null,
      }
    } catch (error) {
      logUnexpectedApiError('Failed to fetch loyalty info:', error, isExpectedOptionalConfigMiss)
      fetchedLoyalty.value = { userID: currentUserID, value: null }
    }
  }

  const checkInCurrentUserForDailyPoints = async (): Promise<number> => {
    const response = await auth.request<any>(
      '/marketing/loyalty/checkin',
      {
        method: 'POST',
        headers: { 'Accept': 'application/json' },
      },
      'Unable to complete daily check-in',
    )
    const payload = response?.data && typeof response.data === 'object'
      ? response.data
      : response
    return toFiniteNumber(payload?.points)
  }

  // ========== 登出 ==========
  const doLogout = async () => {
    try {
      await auth.logout()
    } catch (error) {
      console.error('Membership logout failed:', error)
    }
  }

  // ========== 初始化 ==========
  const initMembership = async () => {
    try {
      await auth.ensureSession()
    } catch (error) {
      console.error('Failed to initialize membership session:', error)
    }

    if (auth.isAuthenticated.value) {
      await Promise.allSettled([loadPublicMembershipLevelConfigurations(), fetchLoyaltyInfo()])
    }
  }

  // ========== 刷新数据 ==========
  const refreshData = () => initMembership()

  return {
    // 用户数据
    userData,
    isLogged,
    levelName,
    topTierImage,
    points,
    profileInfo,
    tiers,
    tierInfo,

    // 等级配置
    tierConfigsLoading,
    levelDiscounts,

    fetchLoyaltyInfo,
    checkInCurrentUserForDailyPoints,

    // 操作
    doLogout,
    initMembership,
    refreshData,

    // auth 透传
    auth
  }
}
