<template>
  <section class="account-sidebar" :aria-label="t('accountSidebar.ariaLabel', 'Account sidebar')">
    <header class="account-sidebar__hero">
      <div class="account-sidebar__identity">
        <MembershipTierMemberAvatar
          v-if="isAuthenticated"
          :avatar="String(auth.user.value?.avatar || '')"
          :display-name="displayName"
          :level-name="String(levelName || '')"
          :size="60"
        />
        <div class="account-sidebar__hero-main">
          <p class="account-sidebar__kicker">
            {{ t('accountSidebar.kicker', 'Account Hub') }}
          </p>
          <div class="account-sidebar__hero-title-row">
            <h2>
              {{ isAuthenticated ? displayName : t('accountSidebar.guestTitle', 'Sign in to continue') }}
            </h2>
            <button v-if="isAuthenticated" type="button" class="account-sidebar__logout" @click="logout">
              <Icon name="lucide:log-out" />
              {{ t('user.logout', 'Logout') }}
            </button>
          </div>
          <button
            v-if="isAuthenticated"
            type="button"
            class="account-sidebar__choose-avatar"
            @click="avatarPickerOpen = true"
          >
            {{ chooseAvatarLabel }}
          </button>
        </div>
      </div>
    </header>

    <AccountLoginPrompt
      v-if="!isAuthenticated"
      @login="openAuthForm('login')"
      @register="openAuthForm('register')"
    />

    <template v-else>
      <nav class="account-sidebar__tabs" role="tablist" :aria-label="t('accountSidebar.tabs.ariaLabel', 'Account sections')">
        <button
          v-for="tab in tabs"
          :key="tab.id"
          type="button"
          class="account-sidebar__tab"
          :class="{ 'account-sidebar__tab--active': activeTab === tab.id }"
          role="tab"
          :aria-selected="activeTab === tab.id"
          @click="activeTab = tab.id"
        >
          <Icon :name="tab.icon" />
          <span>{{ t(tab.labelKey, tab.label) }}</span>
        </button>
      </nav>

      <div class="account-sidebar__content">
        <LazyAccountPointsTab
          v-if="openedAccountTabIds.has('points')"
          v-show="activeTab === 'points'"
          :level-name="String(localizedLevelName || '—')"
          :points="pointsNumber"
          :tier-info="tierInfo"
          :level-discounts="levelDiscounts"
          :loading="membershipLoading"
          :check-in-loading="checkInLoading"
          :check-in-status="checkInStatus"
          :check-in-reward="checkInReward"
          @refresh="refreshData"
          @check-in="handleCurrentUserDailyCheckIn"
          @close="closeSidebar"
        />

        <LazyAccountOrdersTab
          v-if="openedAccountTabIds.has('orders')"
          v-show="activeTab === 'orders'"
          :active="activeTab === 'orders'"
          @close="closeSidebar"
        />

        <LazyAccountWishlistTab
          v-if="openedAccountTabIds.has('wishlist')"
          v-show="activeTab === 'wishlist'"
          :active="activeTab === 'wishlist'"
          @close="closeSidebar"
        />

        <LazyAccountCartTab
          v-if="openedAccountTabIds.has('cart')"
          v-show="activeTab === 'cart'"
          @close="closeSidebar"
        />

      </div>
    </template>

    <MemberAvatarPresetPicker
      v-if="avatarPickerOpen"
      v-model="avatarPickerOpen"
      :avatar="String(auth.user.value?.avatar || '')"
      :display-name="displayName"
      :level-name="String(levelName || '')"
    />

    <LazyAuthModal
      v-if="showAuthModal"
      v-model="showAuthModal"
      :default-mode="authMode"
      embedded
      @mode-change="authMode = $event"
      @success="handleAuthSuccess"
    />
  </section>
</template>

<script setup lang="ts">
import { computed, inject, onMounted, ref, watch } from 'vue'
import { useI18n } from '#imports'
import AccountLoginPrompt from '~/components/account/AccountLoginPrompt.vue'
import MembershipTierMemberAvatar from '~/components/MembershipTierMemberAvatar.vue'
import MemberAvatarPresetPicker from '~/components/MemberAvatarPresetPicker.vue'
import { useAuth } from '~/composables/useAuth'
import { ApiRequestError } from '~/composables/useApiRequest'
import { useMembership } from '~/composables/useMembership'
import { usePageMessages } from '~/composables/usePageMessages'
import { useWishlist } from '~/composables/useWishlist'

type AccountTabId = 'points' | 'orders' | 'wishlist' | 'cart'

const { t, locale } = useI18n()
const accountMembershipMessages = usePageMessages('resourcesMembershipMyInfo')
const auth = useAuth()
const { items: wishlistItems, loadWishlist } = useWishlist()
const {
  levelName,
  points,
  tierInfo,
  levelDiscounts,
  tierConfigsLoading,
  initMembership,
  refreshData,
  checkInCurrentUserForDailyPoints,
  doLogout,
} = useMembership()

const sidePanel = inject<{ closeLeft?: () => void }>('sidePanel', {})
const showAuthModal = ref(false)
const authMode = ref<'login' | 'register'>('login')
const avatarPickerOpen = ref(false)
const activeTab = ref<AccountTabId>('points')
const openedAccountTabIds = ref(new Set<AccountTabId>(['points']))
const localizedLevelName = computed(() => {
  const currentLevelName = String(levelName.value || '—')
  if (currentLevelName === '—') return currentLevelName

  const levelKey = currentLevelName.toLowerCase().trim().replace(/\s+/g, '-')
  return t(`resourcesMembershipMyInfo.levels.rows.${levelKey}`, currentLevelName)
})
type CheckInStatus = 'idle' | 'success' | 'already' | 'error'
const checkInLoading = ref(false)
const checkInStatus = ref<CheckInStatus>('idle')
const checkInReward = ref(0)

watch(activeTab, (activeAccountTabId) => {
  openedAccountTabIds.value.add(activeAccountTabId)
})

const tabs: Array<{ id: AccountTabId; icon: string; labelKey: string; label: string }> = [
  { id: 'cart', icon: 'lucide:shopping-cart', labelKey: 'accountSidebar.tabs.cart', label: 'Cart' },
  { id: 'points', icon: 'lucide:gem', labelKey: 'accountSidebar.tabs.points', label: 'Points' },
  { id: 'orders', icon: 'lucide:receipt-text', labelKey: 'accountSidebar.tabs.orders', label: 'Orders' },
  { id: 'wishlist', icon: 'lucide:heart', labelKey: 'accountSidebar.tabs.wishlist', label: 'Wishlist' },
]

const isAuthenticated = computed(() => auth.isAuthenticated.value)
const pointsNumber = computed(() => Number(points.value || 0))
const membershipLoading = computed(() => tierConfigsLoading.value || auth.loading.value)
const chooseAvatarLabel = computed(() => t('accountSidebar.actions.chooseAvatar', 'Choose avatar'))

const displayName = computed(() => {
  const user = auth.user.value
  const profile = user?.profile
  return profile?.fullName || user?.display_name || user?.username || user?.email || t('accountSidebar.memberTitle', 'My account')
})

const closeSidebar = () => {
  sidePanel.closeLeft?.()
}

const openAuthForm = (mode: 'login' | 'register') => {
  authMode.value = mode
  showAuthModal.value = true
}

const handleAuthSuccess = async () => {
  showAuthModal.value = false
  await refreshData()
  await loadWishlist()
}

const handleCurrentUserDailyCheckIn = async () => {
  if (checkInLoading.value) return

  checkInLoading.value = true
  checkInStatus.value = 'idle'
  checkInReward.value = 0

  try {
    checkInReward.value = await checkInCurrentUserForDailyPoints()
    checkInStatus.value = 'success'
    await refreshData()
  } catch (error) {
    const payloadError = error instanceof ApiRequestError && error.payload && typeof error.payload !== 'string'
      ? String(error.payload.error || '')
      : ''
    const message = `${payloadError} ${error instanceof Error ? error.message : error}`.toLowerCase()
    checkInStatus.value = message.includes('already checked in') ? 'already' : 'error'
  } finally {
    checkInLoading.value = false
  }
}

const logout = async () => {
  await doLogout()
  activeTab.value = 'points'
  checkInStatus.value = 'idle'
  checkInReward.value = 0
}

const initialiseAccountPanel = async () => {
  await Promise.allSettled([
    initMembership(),
    accountMembershipMessages.loadPageMessages(locale.value),
  ])
  if (auth.isAuthenticated.value) {
    await loadWishlist()
  }
}

onMounted(() => {
  initialiseAccountPanel()
})

watch(locale, (nextLocale) => {
  void accountMembershipMessages.loadPageMessages(nextLocale)
})

watch(
  () => auth.isAuthenticated.value,
  async (logged) => {
    if (logged) {
      await refreshData()
      await loadWishlist()
    }
  },
)
</script>

<style scoped>
.account-sidebar {
  display: flex;
  width: 100%;
  height: 100%;
  min-height: 0;
  flex-direction: column;
  gap: 0.9rem;
  overflow: hidden;
  padding: 0.35rem 0.15rem 0.75rem;
  color: var(--tz-text-primary);
}

.account-sidebar__hero {
  display: flex;
  flex: 0 0 auto;
  align-items: flex-start;
  justify-content: space-between;
  gap: 0.85rem;
  border-radius: 1.55rem;
  border: 1px solid var(--tz-border-subtle);
  background: var(--tz-card-surface);
  box-shadow: 0 18px 44px -26px rgb(15 23 42 / 0.14);
  padding: 1rem;
}

.account-sidebar__hero-main {
  width: auto;
  flex: 1 1 auto;
  min-width: 0;
}

.account-sidebar__identity {
  display: flex;
  min-width: 0;
  align-items: center;
  gap: 0.9rem;
}

.account-sidebar__hero-title-row {
  display: flex;
  align-items: center;
  gap: 0.65rem;
}

.account-sidebar__kicker {
  margin: 0 0 0.35rem;
  color: #059669;
  font-size: var(--tz-type-micro-label);
  font-weight: 900;
  letter-spacing: 0.18em;
  text-transform: uppercase;
}

.account-sidebar__hero h2 {
  flex: 1 1 auto;
  min-width: 0;
  margin: 0;
  overflow: hidden;
  color: var(--tz-text-primary);
  font-size: clamp(1.12rem, 3.5vw, 1.55rem);
  font-weight: 900;
  line-height: 1.08;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.account-sidebar__hero p:last-child {
  margin: 0.45rem 0 0;
  color: var(--tz-text-secondary);
  font-size: 14px;
  line-height: 1.45;
}

.account-sidebar__choose-avatar {
  margin-top: 0.55rem;
  border-radius: 999px;
  background: var(--tz-surface-subtle);
  color: var(--tz-text-secondary);
  padding: 0.35rem 0.7rem;
  font-size: var(--tz-type-micro-label);
  font-weight: 800;
}

.account-sidebar__choose-avatar:hover {
  background: var(--tz-site-accent);
  color: #ffffff;
}

.account-sidebar__logout {
  display: inline-flex;
  min-height: 2rem;
  flex: 0 0 auto;
  align-items: center;
  gap: 0.35rem;
  border-radius: 999px;
  border: 1px solid var(--tz-border-subtle);
  background: var(--tz-surface-subtle);
  color: var(--tz-text-secondary);
  padding: 0 0.7rem;
  font-size: var(--tz-type-micro-label);
  font-weight: 800;
  white-space: nowrap;
}

.account-sidebar__logout :deep(svg) {
  width: 0.86rem;
  height: 0.86rem;
}

.account-sidebar__tabs {
  display: grid;
  flex: 0 0 auto;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 0.42rem;
  border-radius: 1.25rem;
  border: 1px solid var(--tz-border-subtle);
  background: var(--tz-input-surface);
  padding: 0.35rem;
}

.account-sidebar__tab {
  display: inline-flex;
  min-width: 0;
  min-height: 2.35rem;
  align-items: center;
  justify-content: center;
  gap: 0.35rem;
  border-radius: 0.95rem;
  color: var(--tz-text-secondary);
  font-size: var(--tz-type-micro-label);
  font-weight: 850;
  transition: background 0.18s ease, color 0.18s ease, transform 0.18s ease;
}

.account-sidebar__tab :deep(svg) {
  width: 0.95rem;
  height: 0.95rem;
  flex: 0 0 auto;
}

.account-sidebar__tab span {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.account-sidebar__tab--active {
  background: var(--tz-site-accent);
  color: #ffffff;
  transform: translateY(-1px);
}

.account-sidebar__content {
  flex: 1 1 auto;
  min-height: 0;
  overflow-y: auto;
  padding-right: 0.15rem;
}

.account-sidebar__content::-webkit-scrollbar {
  width: 0.32rem;
}

.account-sidebar__content::-webkit-scrollbar-thumb {
  border-radius: 999px;
  background: rgba(160, 160, 160, 0.5);
}

@media (min-width: 768px) {
  .account-sidebar {
    padding-inline: 0.25rem;
  }
}

@media (max-width: 520px) {
  .account-sidebar__hero {
    flex-direction: column;
  }

  .account-sidebar__logout {
    align-self: flex-start;
  }

  .account-sidebar__tabs {
    display: flex;
    justify-content: flex-start;
    overflow-x: auto;
    scrollbar-width: none;
  }

  .account-sidebar__tabs::-webkit-scrollbar {
    display: none;
  }

  .account-sidebar__tab {
    min-width: 7rem;
    flex: 0 0 auto;
  }
}
</style>
