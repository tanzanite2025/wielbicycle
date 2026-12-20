<template>
	<div
		:ref="setHeaderRootElementAndInitializeClientNavigation"
		class="fixed top-0 left-0 w-full z-[900] site-header-root"
	>
		<div
			class="site-header-surface relative w-full rounded-none px-4 py-2 md:px-0 md:py-0"
		>
			<!-- 桌面端：全宽单层横向导航（1280px+） -->
			<div v-if="!isMobileViewport" class="flex flex-col items-stretch">
				<div class="site-header-mainbar desktop-header-grid w-full grid items-center gap-4 px-4 lg:px-8 py-0 min-h-[64px]">

					<!-- Logo -->
					<div class="flex items-center justify-start">
						<NuxtLink v-if="hasSiteLogo" :to="localePath('/')" class="site-header-brand site-header-brand--desktop site-header-brand--image" :aria-label="brandHomeLabel">
							<!-- Original asset dimensions are metadata; the header uses a fixed display box. -->
							<StorefrontImage
								v-if="hasSiteLogo"
								:src="siteLogo"
								alt=""
								class="site-header-brand__image"
								preset="logo"
								loading="eager"
								decoding="async"
								@error="handleSiteLogoError"
							/>
						</NuxtLink>
					</div>

					<!-- Nav (Centered) -->
					<nav class="flex items-center justify-center gap-5 lg:gap-8 xl:gap-10 relative" data-header-mega-nav>
						<!-- Vertical Divider Left -->
						<div class="hidden"></div>

						<button
						v-for="section in headerPrimaryMegaNavSections"
							:key="section.id"
							type="button"
							class="site-header-menu-laser"
							:class="{ 'site-header-menu-laser--active': currentMegaNavId === section.id }"
							:aria-controls="megaPanelId"
							:aria-expanded="activeMegaNavId === section.id"
							aria-haspopup="dialog"
							@pointerenter="warmPrimaryNavigationSectionOnIntent(section.id)"
							@focus="warmPrimaryNavigationSectionOnIntent(section.id)"
							@click.stop="toggleMegaNav(section.id)"
							@keydown.enter.prevent="toggleMegaNav(section.id)"
							@keydown.space.prevent="toggleMegaNav(section.id)"
							@keydown.down.prevent="openMegaNav(section.id)"
						>
							<span class="site-header-menu-laser__text">{{ t(section.labelKey, section.labelFallback) }}</span>
							<Icon
								name="lucide:chevron-down"
								class="site-header-menu-laser__icon"
								:class="{ 'rotate-180 text-[#059669]': activeMegaNavId === section.id }"
							/>
						</button>

						<!-- Vertical Divider Right -->
						<div class="hidden"></div>
					</nav>

					<!-- Right Actions -->
					<div class="site-header-actions flex items-center justify-end">
						<!-- Search -->
						<div class="site-header-action-cell site-header-action-cell--search">
							<button
								ref="desktopContentNavigationTriggerRef"
								type="button"
								class="site-header-action-button site-header-search-trigger"
								@click.stop="toggleContentNavigationTransition"
								:aria-label="contentNavigationTriggerLabel"
								:aria-expanded="contentNavigationTransitionOpen"
							>
								<Icon name="lucide:search" class="site-header-search-trigger__icon" />
							</button>
							<div
								v-if="!contentNavigationTransitionOpen"
								class="site-header-search-hint"
								role="tooltip"
							>
								<span class="site-header-search-hint__title">{{ contentNavigationTriggerLabel }}</span>
								<span class="site-header-search-hint__body">{{ contentNavigationTriggerBody }}</span>
							</div>
						</div>

						<!-- Language -->
						<div class="site-header-action-cell site-header-language-wrapper relative" data-lang-wrapper>
							<button
								ref="desktopLanguageTriggerRef"
								class="site-header-action-button site-header-language-trigger tz-text-secondary transition-colors"
								@click.stop="toggleDropdown"
								@keydown="onButtonKeydown"
								:id="buttonId"
								:aria-controls="dropdownId"
								aria-haspopup="dialog"
								:aria-expanded="isOpen"
								:aria-label="languagePickerTriggerLabel"
							>
								<span v-if="currentLocaleFlagSrc" class="inline-flex h-5 w-5 items-center justify-center" aria-hidden="true">
										<img :src="currentLocaleFlagSrc" alt="" width="20" height="20" class="block h-5 w-5" />
								</span>
								<Icon v-else name="lucide:languages" class="h-5 w-5" aria-hidden="true" />
								<span class="text-[14px] font-bold uppercase leading-none">{{ currentLocaleLabel }}</span>
							</button>

						</div>

					</div>

				</div>

				<SiteHeaderBreadcrumbs
					:breadcrumbs="breadcrumbs"
					:visible="!isStorefrontProductDetailBreadcrumbRoute"
					:navigation-label="t('breadcrumbs.label', 'Breadcrumb')"
					:mobile="false"
					:active-sub-navigation-id="activeBreadcrumbSubNavId"
					:last-expandable-breadcrumb-id="lastExpandableBreadcrumbId"
					:menu-style="breadcrumbSubNavMenuStyle"
					:home-path="localePath('/')"
					@toggle-sub-navigation="toggleBreadcrumbSubNav"
					@navigate-sub-navigation="navigateBreadcrumbSubNav"
				/>
			</div>

				<!-- 移动端和平板：品牌工具栏、主导航、面包屑三行独立布局 -->
			<div v-else class="flex flex-col gap-0">
				<div class="site-header-mobile-surface -mx-4 -mt-2 flex flex-col px-4 pt-2 pb-0">

				<!-- 第一行：左侧用户中心，居中 Logo，右侧搜索与语言；Tools 由移动端底栏提供。 -->
				<div ref="mobileTopbarRef" class="site-header-mobile-topbar grid grid-cols-3 items-center px-1">
					<div class="site-header-mobile-account-slot flex items-center justify-start gap-1">
						<button
							ref="mobileSiteNavigationTriggerRef"
							type="button"
							class="site-header-action-button site-header-mobile-site-navigation-trigger tz-text-secondary transition-colors"
							:aria-label="mobileSiteNavigationLabel"
							:title="mobileSiteNavigationLabel"
							:aria-controls="mobileSiteNavigationDialogId"
							:aria-expanded="mobileSiteNavigationOpen"
							aria-haspopup="dialog"
							@pointerenter="preloadMobileStorefrontSiteNavigationDialog"
							@focus="preloadMobileStorefrontSiteNavigationDialog"
							@click.prevent.stop="toggleMobileSiteNavigation"
						>
							<Icon name="lucide:menu" class="site-header-mobile-site-navigation-trigger__icon" aria-hidden="true" />
						</button>
						<button
							type="button"
							class="site-header-action-button site-header-mobile-account-trigger tz-text-secondary transition-colors"
							:aria-label="mobileUserCenterLabel"
							:title="mobileUserCenterLabel"
							@click.prevent.stop="openAccountSidebarFromMobileHeader"
						>
							<Icon name="lucide:user-round-check" class="site-header-mobile-account-trigger__icon" aria-hidden="true" />
						</button>
					</div>

					<div class="site-header-mobile-brand-slot flex min-w-0 items-center justify-center">
						<NuxtLink v-if="hasSiteLogo" :to="localePath('/')" class="site-header-brand site-header-brand--mobile site-header-brand--image" :aria-label="brandHomeLabel">
							<StorefrontImage
								v-if="hasSiteLogo"
								:src="siteLogo"
								alt=""
								class="site-header-brand__image"
								preset="logo"
								sizes="128px"
								densities="1x 2x"
								loading="eager"
								decoding="async"
								@error="handleSiteLogoError"
							/>
						</NuxtLink>
					</div>

					<!-- 工具图标固定在右侧三分之一区域内右对齐。 -->
					<div class="site-header-actions site-header-actions--mobile">
						<!-- Search (Icon) -->
						<div class="site-header-action-cell site-header-action-cell--search">
							<button
								ref="mobileContentNavigationTriggerRef"
								type="button"
								class="site-header-action-button site-header-search-trigger site-header-search-trigger--mobile"
								@click.stop="toggleContentNavigationTransition"
								:aria-label="contentNavigationTriggerLabel"
								:aria-expanded="contentNavigationTransitionOpen"
							>
								<Icon name="lucide:search" class="site-header-search-trigger__icon" />
							</button>
						</div>

						<!-- Language Switcher (Text + Icon) -->
						<div class="site-header-action-cell site-header-language-wrapper relative" data-lang-wrapper>
							<button
								ref="mobileLanguageTriggerRef"
								class="site-header-action-button site-header-language-trigger tz-text-secondary transition-colors"
								@click.stop="toggleDropdown"
								@keydown="onButtonKeydown"
								:id="buttonId"
								:aria-controls="dropdownId"
								aria-haspopup="dialog"
								:aria-expanded="isOpen"
								:aria-label="languagePickerTriggerLabel"
							>
								<span v-if="currentLocaleFlagSrc" class="inline-flex h-5 w-5 items-center justify-center" aria-hidden="true">
										<img :src="currentLocaleFlagSrc" alt="" width="20" height="20" class="block h-5 w-5" />
								</span>
								<Icon v-else name="lucide:languages" class="h-5 w-5" aria-hidden="true" />
								<span class="site-header-language-label--mobile text-[14px] font-bold uppercase leading-none">{{ currentLocaleLabel }}</span>
							</button>
						</div>

					</div>
				</div>

				</div>

				<SiteHeaderBreadcrumbs
					:breadcrumbs="breadcrumbs"
					:visible="!isStorefrontProductDetailBreadcrumbRoute"
					:navigation-label="t('breadcrumbs.label', 'Breadcrumb')"
					:mobile="true"
					:active-sub-navigation-id="activeBreadcrumbSubNavId"
					:last-expandable-breadcrumb-id="lastExpandableBreadcrumbId"
					:menu-style="breadcrumbSubNavMenuStyle"
					:home-path="localePath('/')"
					@toggle-sub-navigation="toggleBreadcrumbSubNav"
					@navigate-sub-navigation="navigateBreadcrumbSubNav"
				/>

			</div>
		</div>

		<teleport to="body" :disabled="!isMobileViewport">
			<HeaderMegaMenu
				v-if="activeMegaNavSection"
				:section="activeMegaNavSection"
				:panel-id="megaPanelId"
				@close="closeMegaNav"
				@navigate="handleMegaNavNavigate"
				@open-wheelset-rim-and-hub-filter="openHeaderWheelsetRimAndHubFilterDialog"
			/>
		</teleport>

		<LazyMobileStorefrontSiteNavigationDialog
			v-if="mobileSiteNavigationEverOpened"
			:open="mobileSiteNavigationOpen"
			:dialog-id="mobileSiteNavigationDialogId"
			@close="closeMobileSiteNavigation"
			@navigate="handleMobileSiteNavigationNavigate"
			@open-product-filter="openHeaderWheelsetRimAndHubFilterDialog"
		/>

		<!-- One shared language picker serves both header layouts. -->
		<teleport to="body">
			<div
				v-if="isOpen"
				class="language-dropdown-layer"
				:style="isDesktopLanguageLayout ? languageDropdownStyle : undefined"
				@click.self="closeLanguage('user')"
			>
					<section
						ref="languageDropdownSurfaceRef"
						class="language-dropdown-surface tz-mobile-dialog-surface"
						role="dialog"
						:aria-modal="isDesktopLanguageLayout ? undefined : 'true'"
						:id="dropdownId"
						:aria-label="languagePickerTitle"
						:aria-labelledby="languagePickerTitleId"
						@click.stop
					>
						<header class="language-dropdown-header">
							<h2
								:id="languagePickerTitleId"
								class="language-dropdown-header__title"
							>
								{{ languagePickerTitle }}
							</h2>
							<button
								type="button"
								class="language-dropdown-header__close tz-global-close-btn"
								:aria-label="languagePickerCloseLabel"
								@click.stop="closeLanguage('user')"
							>
								<Icon name="lucide:x" aria-hidden="true" />
							</button>
						</header>

						<div
							class="language-dropdown-options"
							role="listbox"
							:id="languagePickerOptionsId"
							:aria-labelledby="languagePickerTitleId"
							:aria-label="languagePickerOptionsLabel"
							tabindex="0"
							@keydown="onListKeydown"
						>
							<button
								v-for="(locale, index) in availableLocales"
								:key="locale.code"
								class="w-full py-2.5 px-3 bg-transparent border-none tz-text-primary text-sm text-center cursor-pointer transition-all duration-200 inline-flex items-center justify-center gap-2 hover:tz-surface-subtle"
								:class="{ 'tz-surface-subtle font-medium': locale.code === currentLocale.code }"
								role="option"
								:aria-selected="locale.code === currentLocale.code"
								:tabindex="-1"
								:ref="setOptionRefAt(index)"
								@click="switchLanguage(locale.code)"
							>
								<span class="w-[1.2em] inline-block" aria-hidden="true">
									<img :src="flagSrc(locale)" alt="" width="20" height="20" class="w-[1.2em] h-[1.2em] block" />
								</span>
								<span :lang="locale.iso || locale.code.replace('_', '-')">{{ locale.name }}</span>
							</button>
						</div>
					</section>
				</div>
		</teleport>

		<teleport to="body">
			<div
				v-if="isMobileViewport && activeBreadcrumbSubNavId"
				class="breadcrumb-subnav-backdrop"
				aria-hidden="true"
			/>
		</teleport>

		<GlobalContentNavigationTransitionOverlay
			:open="contentNavigationTransitionOpen"
			:desktop-anchor="desktopContentNavigationTriggerRef"
			:mobile-anchor="mobileContentNavigationTriggerRef"
			@close="closeContentNavigationTransition"
			@select="handleContentNavigationOption"
			@contact-service="openPurchaseInquiryContactService"
		/>
		<LazyQuickBuyContactServiceModal
			v-if="purchaseInquiryContactServiceOpen"
			@close="purchaseInquiryContactServiceOpen = false"
		/>
		<HeaderWheelsetRimAndHubFilterDialog
			v-if="headerWheelsetRimAndHubFilterMounted"
			:open="headerWheelsetRimAndHubFilterOpen"
			@close="closeHeaderWheelsetRimAndHubFilterDialog"
			@submit="handleHeaderWheelsetRimAndHubFilterSubmit"
		/>
		<LazyFaqGlobalAllFaqsSearchOverlay
			v-if="globalFaqSearchMounted"
			:open="globalFaqSearchOpen"
			@close="closeGlobalFaqSearch"
		/>

		<!-- LeverAndPoint 弹窗 -->
		<teleport to="body">
			<transition
				enter-active-class="transition-opacity duration-300 ease-out"
				leave-active-class="transition-opacity duration-200 ease-in"
				enter-from-class="opacity-0"
				leave-to-class="opacity-0"
			>
				<div
					v-if="shareOpen"
					class="fixed inset-0 z-[9999] flex items-center justify-center p-0 md:p-4 pointer-events-none tz-mobile-safe-modal-mask tz-mobile-dialog-mask"
				>
					<!-- 不透明背景遮罩 -->
					<div
						class="absolute inset-0 bg-slate-900/20 backdrop-blur-sm pointer-events-auto"
						@click="closeShare"
					></div>
					<!-- 弹窗内容：自下而上的 slide-up 动画，与其它弹窗保持一致 -->
					<Transition name="slide-up" appear>
						<div
							class="relative w-full max-w-[1400px] h-[90vh] md:h-[700px] max-h-[85vh] flex pointer-events-auto leverandpoint-modal-shell tz-mobile-dialog-surface"
							aria-modal="true"
							role="dialog"
							aria-label="Membership"
						>
							<LazyLeverAndPoint
								v-if="shareOpen"
								@close="closeShare"
							/>
						</div>
					</Transition>
				</div>
			</transition>
		</teleport>
	</div>
</template>

<script setup lang="ts">
import { ref, computed, defineAsyncComponent, onMounted, onBeforeUnmount, onServerPrefetch, nextTick, unref, watch, type ComponentPublicInstance } from 'vue'
import { useThrottleFn } from '@vueuse/core'
import { useHead, useI18n, useLocalePath, useRequestHeaders, useRoute, useRouter, useState } from '#imports'
import { useSiteSettings } from '~/composables/usePublicSettings'
import { useOverlayBackStack, type OverlayCloseReason } from '~/composables/useOverlayBackStack'
import { useSidePanelState } from '~/composables/useSidePanelState'
import { usePagesSearchOverlayState } from '~/composables/usePagesSearchOverlayState'
import { useShopSearchNavigation } from '~/composables/useShopSearchNavigation'
import type { ShopSearchPayload } from '~/composables/useShopSearchSheet'
import { usePrimaryMegaNavState } from '~/composables/usePrimaryMegaNavState'
import { useSiteHeaderLanguagePicker } from '~/composables/useSiteHeaderLanguagePicker'
import { useSiteHeaderBreadcrumbs } from '~/composables/useSiteHeaderBreadcrumbs'
import { createSiteHeaderPrimaryNavigationSections } from '~/utils/siteHeaderPrimaryNavigationSections'
import GlobalContentNavigationTransitionOverlay from '~/components/GlobalContentNavigationTransitionOverlay.vue'
import HeaderMegaMenu from '~/components/HeaderMegaMenu.vue'
import SiteHeaderBreadcrumbs from '~/components/SiteHeaderBreadcrumbs.vue'
import { useStorefrontFooterNavigationSections } from '~/composables/useStorefrontFooterNavigationSections'
import { preloadHeaderPrimaryNavigationShopComponents } from '~/utils/headerPrimaryNavigationShopComponentPreloading'
import { scheduleStorefrontPrimaryNavigationResourceWarmup } from '~/utils/scheduleStorefrontPrimaryNavigationResourceWarmup'
import { warmStorefrontPrimaryNavigationMessagesWithBoundedNamespaceWait } from '~/utils/warmStorefrontPrimaryNavigationMessagesWithBoundedNamespaceWait'
import {
  findPrimaryMegaNavSectionByPath,
  normalizePrimaryMegaNavPath,
  type PrimaryMegaNavId,
  type PrimaryMegaNavSection,
} from '~/utils/primaryMegaNav'
import {
  getPageSubNavigationForPath,
  pageSubNavigationEntries,
  type PageSubNavigationEntry,
} from '~/utils/pageSubNavigation'
import { pageMessageNamespaces, usePageMessages } from '~/composables/usePageMessages'
import { useProductCategories } from '~/composables/useProductCategories'
import { isStorefrontMobileUserAgent } from '~/utils/storefrontLoadingPolicy'
import localeManifest from '~/i18n/locales.manifest'
import {
  SITE_HEADER_TOGGLE_MEGA_NAV_EVENT,
  SITE_HEADER_WARM_MEGA_NAV_EVENT,
  isPrimaryMegaNavSectionId,
  type SiteHeaderMegaNavigationEventDetail,
} from '~/utils/siteHeaderMegaNavigationEvents'

// Header brand logo is controlled only by the public site settings API.
const { siteSettings } = useSiteSettings()
const siteLogo = computed(() => (siteSettings.value.siteLogo || '').toString().trim())
const siteLogoFailed = ref(false)
const hasSiteLogo = computed(() => Boolean(siteLogo.value && !siteLogoFailed.value))

const handleSiteLogoError = () => {
	siteLogoFailed.value = true
}

watch(siteLogo, () => {
	siteLogoFailed.value = false
})

const headerRootRef = ref<HTMLElement | null>(null)
const mobileTopbarRef = ref<HTMLElement | null>(null)
const mobileSiteNavigationTriggerRef = ref<HTMLButtonElement | null>(null)
const desktopContentNavigationTriggerRef = ref<HTMLElement | null>(null)
const mobileContentNavigationTriggerRef = ref<HTMLElement | null>(null)
const desktopLanguageTriggerRef = ref<HTMLElement | null>(null)
const mobileLanguageTriggerRef = ref<HTMLElement | null>(null)
const languageDropdownSurfaceRef = ref<HTMLElement | null>(null)
// Keep the SSR layout branch stable after hydration so the header DOM does not
// swap once the client knows the real viewport width.
const isMobileViewport = useState(
  'site-header-is-mobile-viewport',
  () => isStorefrontMobileUserAgent(useRequestHeaders(['user-agent'])['user-agent']),
)
// Preserve a mobile device layout while keeping desktop browser windows
// responsive when they are resized below the header breakpoint.
const isMobileDevice = isMobileViewport.value
const isDesktopLanguageLayout = computed(() => !isMobileViewport.value)
const isCompactViewport = ref(isMobileViewport.value)
useHead({
  htmlAttrs: {
    class: computed(() => isMobileViewport.value ? 'site-header-mobile-device-layout' : undefined),
  },
})
let headerResizeObserver: ResizeObserver | null = null
let headerMetricsFrame: number | null = null
const appliedHeaderMetrics = new Map<string, string>()
let cancelPrimaryNavigationResourceWarmup: (() => void) | null = null
let primaryNavigationBackgroundWarmupStarted = false
let primaryNavigationBackgroundWarmupGeneration = 0
let primaryNavigationResourcesDisposed = false
let headerClientNavigationInitialized = false

const megaPanelId = 'header-primary-mega-menu'
const mobileSiteNavigationDialogId = 'mobile-storefront-site-navigation-dialog'
const { activePrimaryMegaNavSectionId: activeMegaNavId } = usePrimaryMegaNavState()
const { routeMenuSections: storefrontFooterNavigationSections } = useStorefrontFooterNavigationSections()
const { submit: submitProductSearchToResultsPage } = useShopSearchNavigation()
const { openLeft: openAccountSidebar } = useSidePanelState()
const mobileSiteNavigationOpen = ref(false)
const mobileSiteNavigationEverOpened = ref(false)
const activeBreadcrumbSubNavId = ref<string | null>(null)
const breadcrumbSubNavMobileTop = ref('8.5rem')
const contentNavigationTransitionOpen = ref(false)
const purchaseInquiryContactServiceOpen = ref(false)
const HeaderWheelsetRimAndHubFilterDialog = defineAsyncComponent(() => import('~/components/HeaderWheelsetRimAndHubFilterDialog.vue'))
const headerWheelsetRimAndHubFilterMounted = ref(false)
const headerWheelsetRimAndHubFilterOpen = ref(false)
const globalFaqSearchMounted = ref(false)
const globalFaqSearchOpen = ref(false)
const { openPagesSearch } = usePagesSearchOverlayState()
const overlayBackStack = useOverlayBackStack()
const breadcrumbSubNavMenuStyle = computed(() => ({
  '--breadcrumb-subnav-mobile-top': breadcrumbSubNavMobileTop.value,
}))

const closeMegaNavState = () => {
  activeMegaNavId.value = null
}

const closeMegaNav = () => {
  void overlayBackStack.close('header-mega-nav')
  closeMegaNavState()
}

const handleMegaNavNavigate = () => {
  // Clear the menu history state without navigating back before NuxtLink pushes its target.
  void overlayBackStack.close('header-mega-nav', 'navigate')
}

const headerPrimaryMegaNavSections = computed<PrimaryMegaNavSection[]>(() => (
  createSiteHeaderPrimaryNavigationSections(storefrontFooterNavigationSections.value)
))

const activeMegaNavSection = computed<PrimaryMegaNavSection | null>(() => {
  if (!activeMegaNavId.value) return null
  return headerPrimaryMegaNavSections.value.find(section => section.id === activeMegaNavId.value) || null
})

const mobileUserCenterLabel = computed(() => t('dockMenu.userCenter', 'User center') as string)
const mobileSiteNavigationLabel = computed(() => (
  t('header.mobilePrimaryNavigation.ariaLabel', 'Open site navigation') as string
))

let mobileSiteNavigationDialogModule: Promise<unknown> | null = null

const preloadMobileStorefrontSiteNavigationDialog = () => {
  if (mobileSiteNavigationDialogModule) return mobileSiteNavigationDialogModule

  mobileSiteNavigationDialogModule = import('~/components/MobileStorefrontSiteNavigationDialog.vue')
    .catch(() => {
      mobileSiteNavigationDialogModule = null
    })

  return mobileSiteNavigationDialogModule
}

const closeMobileSiteNavigationState = (reason?: OverlayCloseReason) => {
  mobileSiteNavigationOpen.value = false
  if (reason === 'navigate' || reason === 'replace') return
  void nextTick(() => mobileSiteNavigationTriggerRef.value?.focus())
}

const closeMobileSiteNavigation = (reason: OverlayCloseReason = 'user') => {
  void overlayBackStack.close('mobile-storefront-site-navigation', reason)
  closeMobileSiteNavigationState(reason)
}

const openMobileSiteNavigation = () => {
  isOpen.value = false
  closeMegaNav()
  mobileSiteNavigationEverOpened.value = true
  mobileSiteNavigationOpen.value = true
  void preloadMobileStorefrontSiteNavigationDialog()
  overlayBackStack.open(
    'mobile-storefront-site-navigation',
    closeMobileSiteNavigationState,
  )
}

const toggleMobileSiteNavigation = () => {
  if (mobileSiteNavigationOpen.value) {
    closeMobileSiteNavigation()
    return
  }

  openMobileSiteNavigation()
}

const handleMobileSiteNavigationNavigate = () => {
  closeMobileSiteNavigation('navigate')
}

const openAccountSidebarFromMobileHeader = () => {
  openAccountSidebar()
}

const openMegaNav = (id: PrimaryMegaNavId) => {
  scheduleHeaderOffsetUpdate()
  activeMegaNavId.value = id
  warmPrimaryNavigationSectionOnIntent(id)
  isOpen.value = false
  nextTick(scheduleHeaderOffsetUpdate)
  overlayBackStack.open('header-mega-nav', closeMegaNavState)
}

const toggleMegaNav = (id: PrimaryMegaNavId) => {
  if (activeMegaNavId.value === id) {
    closeMegaNav()
    return
  }

  openMegaNav(id)
}

const getSiteHeaderMegaNavigationSectionIdFromEvent = (event: Event): PrimaryMegaNavId | null => {
  const detail = (event as CustomEvent<SiteHeaderMegaNavigationEventDetail>).detail
  return isPrimaryMegaNavSectionId(detail?.sectionId) ? detail.sectionId : null
}

const handleExternalSiteHeaderMegaNavigationWarmEvent = (event: Event) => {
  const sectionId = getSiteHeaderMegaNavigationSectionIdFromEvent(event)
  if (sectionId) warmPrimaryNavigationSectionOnIntent(sectionId)
}

const handleExternalSiteHeaderMegaNavigationToggleEvent = (event: Event) => {
  const sectionId = getSiteHeaderMegaNavigationSectionIdFromEvent(event)
  if (sectionId) toggleMegaNav(sectionId)
}

const updateHeaderOffset = () => {
  if (typeof window === 'undefined') return

  const el = headerRootRef.value
  if (!el) return

  // Read all geometry before changing root styles, keeping this work to one frame.
  const rect = el.getBoundingClientRect()
  const offset = Math.max(0, Math.ceil(rect.bottom))
  const mobileTopbarElement = mobileTopbarRef.value || el.querySelector<HTMLElement>('.site-header-mobile-topbar')
  const mobileTopbarRect = mobileTopbarElement?.getBoundingClientRect()
  const mobileLanguageTop = Math.max(0, Math.ceil(mobileTopbarRect?.bottom ?? rect.bottom))

  isCompactViewport.value = window.innerWidth < 1280

  const metrics = [
    // Overlay geometry may be measured after mount; document-flow spacers must not use it.
    ['--site-header-overlay-offset', `${offset}px`],
    ['--site-header-mobile-topbar-bottom', `${mobileLanguageTop}px`],
  ] as const

  for (const [name, value] of metrics) {
    if (appliedHeaderMetrics.get(name) === value) continue
    document.documentElement.style.setProperty(name, value)
    appliedHeaderMetrics.set(name, value)
  }
}

const scheduleHeaderOffsetUpdate = () => {
  if (typeof window === 'undefined' || headerMetricsFrame !== null) return

  headerMetricsFrame = window.requestAnimationFrame(() => {
    headerMetricsFrame = null
    updateHeaderOffset()
  })
}

const throttledUpdateHeaderOffset = useThrottleFn(scheduleHeaderOffsetUpdate, 150)

// Share button (Membership panel)
const shareOpen = ref(false)

const closeShareState = () => {
  shareOpen.value = false
}

const closeShare = () => {
  void overlayBackStack.close('header-share')
  closeShareState()
}

const toggleShare = () => {
	isOpen.value = false
  if (shareOpen.value) {
    closeShare()
    return
  }

  shareOpen.value = true
  overlayBackStack.open('header-share', closeShareState)
}

type ContentNavigationOptionId = 'products' | 'faq' | 'pages' | 'blog'

const closeContentNavigationTransitionState = () => {
	contentNavigationTransitionOpen.value = false
}

const closeContentNavigationTransition = (
	reason: 'user' | 'navigate' | 'replace' = 'user',
) => {
	void overlayBackStack.close('global-content-navigation-transition', reason)
	closeContentNavigationTransitionState()
}

const openContentNavigationTransition = () => {
	isOpen.value = false
	contentNavigationTransitionOpen.value = true
	overlayBackStack.open(
		'global-content-navigation-transition',
		closeContentNavigationTransitionState,
	)
}

const openPurchaseInquiryContactService = () => {
	closeContentNavigationTransition('replace')
	purchaseInquiryContactServiceOpen.value = true
}

const toggleContentNavigationTransition = () => {
	if (contentNavigationTransitionOpen.value) {
		closeContentNavigationTransition()
		return
	}

	openContentNavigationTransition()
}

const closeGlobalFaqSearchState = () => {
	globalFaqSearchOpen.value = false
}

const closeGlobalFaqSearch = (
	reason: 'user' | 'navigate' | 'replace' = 'user',
) => {
	void overlayBackStack.close('global-all-faqs-search', reason)
	closeGlobalFaqSearchState()
}

const openGlobalFaqSearch = () => {
	globalFaqSearchMounted.value = true
	globalFaqSearchOpen.value = true
	overlayBackStack.open(
		'global-all-faqs-search',
		closeGlobalFaqSearchState,
	)
}

const closeHeaderWheelsetRimAndHubFilterState = () => {
	headerWheelsetRimAndHubFilterOpen.value = false
}

const closeHeaderWheelsetRimAndHubFilterDialog = (
	reason: 'user' | 'navigate' | 'replace' = 'user',
) => {
	void overlayBackStack.close('header-wheelset-rim-and-hub-filter', reason)
	closeHeaderWheelsetRimAndHubFilterState()
}

const openHeaderWheelsetRimAndHubFilterDialog = () => {
	headerWheelsetRimAndHubFilterMounted.value = true
	headerWheelsetRimAndHubFilterOpen.value = true
	overlayBackStack.open(
		'header-wheelset-rim-and-hub-filter',
		closeHeaderWheelsetRimAndHubFilterState,
	)
}

const handleOpenGlobalProductSearchEvent = () => {
  openHeaderWheelsetRimAndHubFilterDialog()
}

onMounted(() => {
  window.addEventListener('ui:open-global-product-search', handleOpenGlobalProductSearchEvent)
})

const handleHeaderWheelsetRimAndHubFilterSubmit = async (payload: ShopSearchPayload) => {
	closeHeaderWheelsetRimAndHubFilterDialog('navigate')
	await submitProductSearchToResultsPage(payload, { useRouteQueryForResults: true })
}

// Language Switcher
const { locale, locales, setLocale, t, te } = useI18n() as any
const brandHomeLabel = computed(() => t('breadcrumbs.home', 'Home') as string)
const localePath = useLocalePath()
const router = useRouter()
const route = useRoute()
const {
  categories: breadcrumbProductCategories,
  loadCategories: loadBreadcrumbProductCategories,
} = useProductCategories()

const loadProductCategoriesForCurrentBreadcrumbRoute = async (path: string) => {
  const normalizedPath = normalizeBreadcrumbPath(path)
  if (normalizedPath.startsWith('/shop/')) {
    await loadBreadcrumbProductCategories()
  }
}

const pageNavigationLabelKeys = Array.from(new Set(
  [
    ...pageSubNavigationEntries.flatMap(entry => entry.tabs).map(tab => tab.labelKey),
    ...headerPrimaryMegaNavSections.value.flatMap(section => section.cards).map(card => card.labelKey),
  ]
    .filter((labelKey): labelKey is string => Boolean(labelKey))
    .filter(labelKey => pageMessageNamespaces.includes(labelKey.split('.')[0] || '')),
))
const pageNavigationMessageNamespaces = Array.from(new Set(
  pageNavigationLabelKeys.map(labelKey => labelKey.split('.')[0] || ''),
))
const pageNavigationMessageHandles = new Map(
  pageNavigationMessageNamespaces.map(namespace => [namespace, usePageMessages(namespace)]),
)
const pageNavigationMessagesVersion = ref(0)
// Serialize only navigation labels here. Header hydration does not wait for
// async page dictionaries or duplicate them in its payload snapshot.
const serverRenderedPageNavigationLabels = useState<{ locale: string; labels: Record<string, string> }>(
  'site-header-server-rendered-page-navigation-labels', () => ({ locale: '', labels: {} }),
)

const contentNavigationTriggerLabel = computed(() => (
	t(
		'header.globalNavigationTransition.trigger',
		'Open content navigation',
	)
))
const contentNavigationTriggerBody = computed(() => (
	t(
		'header.globalNavigationTransition.triggerBody',
		'Choose Products, FAQ, Pages, or Blog.',
	)
))

const handleContentNavigationOption = (option: ContentNavigationOptionId) => {
	if (option === 'blog') {
		closeContentNavigationTransition('navigate')
		void router.push(localePath('/resources/blog'))
		return
	}

	if (option === 'faq') {
		closeContentNavigationTransition('navigate')
		openGlobalFaqSearch()
		return
	}

	if (option === 'pages') {
		closeContentNavigationTransition('navigate')
		openPagesSearch()
		return
	}

  if (option !== 'products') return

  closeContentNavigationTransition('navigate')
  openHeaderWheelsetRimAndHubFilterDialog()
}

const getLocaleCodes = () => {
  return (unref(locales) || [])
    .map((item: any) => (typeof item === 'string' ? item : item?.code))
    .filter(Boolean)
}

const allLocaleCodesForHeaderNavigation = computed(() => {
  return Array.from(new Set([
    ...localeManifest.map(entry => entry.code),
    ...getLocaleCodes(),
  ]))
})

const getAllLocaleCodes = () => allLocaleCodesForHeaderNavigation.value

const getPageNavigationMessageNamespacesForEntry = (
  entry: PageSubNavigationEntry | null,
) => {
  if (!entry) return []

  return Array.from(new Set(
    entry.tabs
      .map(tab => tab.labelKey?.split('.')[0] || '')
      .filter(namespace => pageNavigationMessageHandles.has(namespace)),
  ))
}

const normalizeNavPath = (path: string) => normalizePrimaryMegaNavPath(path, getAllLocaleCodes())

const getPageNavigationMessageNamespacesForSection = (
  sectionId: PrimaryMegaNavId,
) => {
  const section = headerPrimaryMegaNavSections.value.find(item => item.id === sectionId)
  if (!section) return []

  return Array.from(new Set(
    [
      ...section.cards.map(card => card.labelKey.split('.')[0] || '')
        .filter(namespace => pageNavigationMessageHandles.has(namespace)),
      ...pageSubNavigationEntries
        .filter(entry => section.routePrefixes.some(prefix => (
          normalizeNavPath(entry.path) === normalizeNavPath(prefix) ||
          normalizeNavPath(entry.path).startsWith(`${normalizeNavPath(prefix)}/`)
        )))
        .flatMap(entry => getPageNavigationMessageNamespacesForEntry(entry)),
    ],
  ))
}

const loadPageNavigationMessages = async (namespaces: string[]) => {
  const requestedLocale = String(unref(locale) || 'en')
  await Promise.all(
    namespaces.map(namespace => (
      pageNavigationMessageHandles.get(namespace)?.loadPageMessages(requestedLocale)
    )),
  )
  pageNavigationMessagesVersion.value += 1
}

function warmPrimaryNavigationSectionOnIntent(sectionId: PrimaryMegaNavId): void {
  // A failed translation must never prevent the synchronous menu shell/links.
  void loadPageNavigationMessages(getPageNavigationMessageNamespacesForSection(sectionId)).catch(() => {})
  if (sectionId === 'products') void preloadHeaderPrimaryNavigationShopComponents().catch(() => {})
}

async function warmPrimaryNavigationResourcesInBackground(): Promise<void> {
  if (isMobileViewport.value) return

  primaryNavigationBackgroundWarmupStarted = true
  const warmupGeneration = ++primaryNavigationBackgroundWarmupGeneration
  // A stalled download must not hold every later menu's translations hostage.
  // A superseded locale generation cannot resume, even after A -> B -> A.
  void preloadHeaderPrimaryNavigationShopComponents().catch(() => {})
  await warmStorefrontPrimaryNavigationMessagesWithBoundedNamespaceWait(
    pageNavigationMessageNamespaces,
    namespace => loadPageNavigationMessages([namespace]),
    () => !primaryNavigationResourcesDisposed && warmupGeneration === primaryNavigationBackgroundWarmupGeneration,
  )
}

const loadCurrentPageNavigationMessages = async () => {
  const entry = getPageSubNavigationForPath(route.path || '/', getAllLocaleCodes())
  const section = findPrimaryMegaNavSectionByPath(route.path || '/', headerPrimaryMegaNavSections.value, getAllLocaleCodes())
  const cardMessageNamespaces = (isMobileViewport.value ? [] : section?.cards || [])
    .map(card => card.labelKey.split('.')[0] || '')
    .filter(namespace => pageNavigationMessageHandles.has(namespace))
  await loadPageNavigationMessages(Array.from(new Set([
    ...getPageNavigationMessageNamespacesForEntry(entry),
    ...cardMessageNamespaces,
  ])))
}

onServerPrefetch(async () => {
  await loadProductCategoriesForCurrentBreadcrumbRoute(route.path || '/').catch(() => {})
  await loadCurrentPageNavigationMessages().catch(() => {})
  serverRenderedPageNavigationLabels.value = {
    locale: String(unref(locale) || 'en'),
    labels: Object.fromEntries(pageNavigationLabelKeys.filter(labelKey => te(labelKey))
      .map(labelKey => [labelKey, t(labelKey) as string])),
  }
})

watch(
  [() => route.path, locale],
  ([path]) => {
    void loadProductCategoriesForCurrentBreadcrumbRoute(path).catch(() => {})
    void loadCurrentPageNavigationMessages().catch(() => {})
  },
)

watch(locale, () => {
  if (primaryNavigationBackgroundWarmupStarted) void warmPrimaryNavigationResourcesInBackground()
})

const currentMegaNavId = computed<PrimaryMegaNavId | null>(() => {
  const section = findPrimaryMegaNavSectionByPath(route.path || '/', headerPrimaryMegaNavSections.value, getAllLocaleCodes())

  return section?.id || null
})

const alternateLinksOverride = useState<{ code: string; path: string }[] | null>(
  'alternateLinksOverride',
  () => null
)

const translateNavigationLabelWhenAvailable = (key: string | undefined, fallback: string) => {
  if (!key) return fallback
  if (te(key)) return t(key) as string
  const snapshot = serverRenderedPageNavigationLabels.value
  return snapshot.locale === String(unref(locale) || 'en')
    ? snapshot.labels[key] || fallback
    : fallback
}

const {
  breadcrumbs,
  isStorefrontProductDetailBreadcrumbRoute,
  lastExpandableBreadcrumbId,
  normalizeBreadcrumbPath,
} = useSiteHeaderBreadcrumbs({
  primaryNavigationSections: headerPrimaryMegaNavSections,
  pageNavigationMessagesVersion,
  productCategories: breadcrumbProductCategories,
  getLocaleCodes: getAllLocaleCodes,
  translateNavigationLabel: translateNavigationLabelWhenAvailable,
})

const closeBreadcrumbSubNavState = () => {
  activeBreadcrumbSubNavId.value = null
}

const closeBreadcrumbSubNav = async () => {
  const closePromise = overlayBackStack.close('breadcrumb-subnav')
  closeBreadcrumbSubNavState()
  await closePromise
}

const closeBreadcrumbSubNavForNavigation = async () => {
  const closePromise = overlayBackStack.close('breadcrumb-subnav', 'navigate')
  closeBreadcrumbSubNavState()
  await closePromise
}

const navigateBreadcrumbSubNav = async (to: string) => {
  const targetPath = to || localePath('/')
  const currentFullPath = router.currentRoute.value?.fullPath || route.fullPath || '/'

  try {
    await closeBreadcrumbSubNavForNavigation()
    if (targetPath !== currentFullPath) {
      await router.push(targetPath)
    }
  } catch {
    if (typeof window !== 'undefined') {
      window.location.assign(targetPath)
    }
  }
}

const updateBreadcrumbSubNavPosition = (target: EventTarget | null | undefined) => {
  if (typeof window === 'undefined' || !(target instanceof HTMLElement)) return
  const rect = target.getBoundingClientRect()
  const safeGap = 8
  const nextTop = Math.max(safeGap, Math.min(window.innerHeight - safeGap, rect.bottom + safeGap))
  breadcrumbSubNavMobileTop.value = `${Math.round(nextTop)}px`
}

const toggleBreadcrumbSubNav = (id: string, event?: MouseEvent) => {
  const nextId = activeBreadcrumbSubNavId.value === id ? null : id
  if (!nextId) {
    closeBreadcrumbSubNav()
    return
  }

  if (nextId) {
    updateBreadcrumbSubNavPosition(event?.currentTarget)
  }
  activeBreadcrumbSubNavId.value = nextId
  if (nextId) {
    const section = findPrimaryMegaNavSectionByPath(route.path || '/', headerPrimaryMegaNavSections.value, getAllLocaleCodes())
    if (section) void loadPageNavigationMessages(getPageNavigationMessageNamespacesForSection(section.id))
    isOpen.value = false
    overlayBackStack.open('breadcrumb-subnav', closeBreadcrumbSubNavState)
  }
}

const {
  isOpen,
  languageDropdownStyle,
  closeLanguage,
  currentLocale,
  currentLocaleLabel,
  availableLocales,
  buttonId,
  dropdownId,
  languagePickerTitleId,
  languagePickerOptionsId,
  languagePickerTitle,
  languagePickerTriggerLabel,
  languagePickerCloseLabel,
  languagePickerOptionsLabel,
  setOptionRefAt,
  toggleDropdown,
  onButtonKeydown,
  onListKeydown,
  switchLanguage,
  handleLanguageDropdownViewportChange,
  isLanguageInteractionTarget,
  flagSrc,
  currentLocaleFlagSrc,
} = useSiteHeaderLanguagePicker({
  isDesktopLanguageLayout,
  desktopLanguageTriggerRef,
  mobileLanguageTriggerRef,
  languageDropdownSurfaceRef,
  closeMegaNav,
  closeBreadcrumbSubNav,
})

const isGlobalContentNavigationPanelOrTriggerTarget = (target: EventTarget | null): boolean => (
  target instanceof Element
  && (
    Boolean(desktopContentNavigationTriggerRef.value?.contains(target))
    || Boolean(mobileContentNavigationTriggerRef.value?.contains(target))
    || Boolean(target.closest('.global-content-navigation-transition-overlay__inner'))
  )
)

const handlePointerDownOutside = (event: PointerEvent) => {
  if (isOpen.value && !isLanguageInteractionTarget(event.target)) {
    closeLanguage('user')
  }
  if (contentNavigationTransitionOpen.value && !isGlobalContentNavigationPanelOrTriggerTarget(event.target)) {
    closeContentNavigationTransition('user')
  }
}

const handleClickOutside = (event: MouseEvent) => {
  const target = event.target
  if (!(target instanceof Element)) return
  if (isOpen.value && !isLanguageInteractionTarget(target)) {
    closeLanguage('user')
  }
  if (contentNavigationTransitionOpen.value && !isGlobalContentNavigationPanelOrTriggerTarget(target)) {
    closeContentNavigationTransition('user')
  }
  if (!target.closest('[data-breadcrumb-subnav]')) {
    closeBreadcrumbSubNav()
  }
  if (!target.closest('.site-header-root') && !target.closest('.header-mega')) {
    closeMegaNav()
  }
}

const handleHeaderKeydown = (event: KeyboardEvent) => {
	if (event.key !== 'Escape') return
	closeLanguage('user')
	closeContentNavigationTransition()
	closeHeaderWheelsetRimAndHubFilterDialog()
	closeGlobalFaqSearch()
	closeMegaNav()
	closeMobileSiteNavigation()
	closeBreadcrumbSubNav()
}

const syncHeaderViewportMode = () => {
	if (typeof window === 'undefined') return

	const nextIsMobileViewport =
		isMobileDevice || window.matchMedia('(max-width: 1279px)').matches
	isMobileViewport.value = nextIsMobileViewport
	isCompactViewport.value = nextIsMobileViewport
}

watch(
  () => route.fullPath,
  () => {
    closeMegaNav()
    closeMobileSiteNavigation('navigate')
    closeBreadcrumbSubNav()
    closeHeaderWheelsetRimAndHubFilterDialog('navigate')
    nextTick(scheduleHeaderOffsetUpdate)
  },
)

// Function refs run when this DOM has hydrated. mounted hooks can remain
// queued behind Nuxt's root Suspense while an unrelated page awaits data.
function setHeaderRootElementAndInitializeClientNavigation(element: Element | ComponentPublicInstance | null): void {
  headerRootRef.value = element instanceof HTMLElement ? element : null
  if (headerRootRef.value) void nextTick(initializeHydratedHeaderClientNavigation)
}

function initializeHydratedHeaderClientNavigation(): void {
  if (headerClientNavigationInitialized || primaryNavigationResourcesDisposed) return
  headerClientNavigationInitialized = true
  void loadCurrentPageNavigationMessages().catch(() => {})
  cancelPrimaryNavigationResourceWarmup = scheduleStorefrontPrimaryNavigationResourceWarmup(() => {
    void warmPrimaryNavigationResourcesInBackground()
  })
  document.addEventListener('pointerdown', handlePointerDownOutside, true)
  document.addEventListener('click', handleClickOutside, true)
  document.addEventListener('keydown', handleHeaderKeydown)
  window.addEventListener(SITE_HEADER_WARM_MEGA_NAV_EVENT, handleExternalSiteHeaderMegaNavigationWarmEvent)
  window.addEventListener(SITE_HEADER_TOGGLE_MEGA_NAV_EVENT, handleExternalSiteHeaderMegaNavigationToggleEvent)
  syncHeaderViewportMode()
  window.addEventListener('resize', syncHeaderViewportMode)
  window.addEventListener('resize', handleLanguageDropdownViewportChange)
  window.addEventListener('scroll', handleLanguageDropdownViewportChange, true)

  nextTick(() => {
    if (primaryNavigationResourcesDisposed) return
    scheduleHeaderOffsetUpdate()
    window.addEventListener('resize', throttledUpdateHeaderOffset)
    if ('ResizeObserver' in window) {
      headerResizeObserver = new ResizeObserver(() => {
        throttledUpdateHeaderOffset()
      })
      if (headerRootRef.value) {
        headerResizeObserver.observe(headerRootRef.value)
      }
    }
  })

}

onBeforeUnmount(() => {
  primaryNavigationResourcesDisposed = true
  cancelPrimaryNavigationResourceWarmup?.()
  cancelPrimaryNavigationResourceWarmup = null
  document.removeEventListener('pointerdown', handlePointerDownOutside, true)
  document.removeEventListener('click', handleClickOutside, true)
  document.removeEventListener('keydown', handleHeaderKeydown)

  if (typeof window !== 'undefined') {
    window.removeEventListener('resize', syncHeaderViewportMode)
    window.removeEventListener('ui:open-global-product-search', handleOpenGlobalProductSearchEvent)
    window.removeEventListener('resize', handleLanguageDropdownViewportChange)
    window.removeEventListener('scroll', handleLanguageDropdownViewportChange, true)
    window.removeEventListener('resize', throttledUpdateHeaderOffset)
    window.removeEventListener(SITE_HEADER_WARM_MEGA_NAV_EVENT, handleExternalSiteHeaderMegaNavigationWarmEvent)
    window.removeEventListener(SITE_HEADER_TOGGLE_MEGA_NAV_EVENT, handleExternalSiteHeaderMegaNavigationToggleEvent)
    if (headerMetricsFrame !== null) {
      window.cancelAnimationFrame(headerMetricsFrame)
      headerMetricsFrame = null
    }
  }

  if (headerResizeObserver) {
    headerResizeObserver.disconnect()
    headerResizeObserver = null
  }
})

</script>

<style scoped>
.header-mobile-nav-text {
  font-size: 14px !important;
}

.site-header-brand {
	display: inline-flex;
	min-width: 0;
	align-items: center;
	justify-content: flex-start;
	color: inherit;
	line-height: 1;
	text-decoration: none;
	transition:
		background-color 0.18s ease,
		border-color 0.18s ease,
		box-shadow 0.18s ease;
}

.site-header-brand--image {
	justify-content: center;
	border: 0;
	border-radius: 0;
	background: transparent;
	padding: 0;
	box-shadow: none;
}

.site-header-brand--image:hover,
.site-header-brand--image:focus-visible {
	border: 0;
	background: transparent;
	box-shadow: none;
}

.site-header-brand:focus-visible {
	outline: 2px solid rgba(5, 150, 105, 0.68);
	outline-offset: 4px;
}

.site-header-brand__image {
	display: block;
	max-width: 100%;
	object-fit: contain;
}

.site-header-brand--desktop {
	width: min(100%, 13rem);
	height: 3.4rem;
	max-width: 100%;
	--tz-image-loading-surface: transparent;
}

.site-header-brand--desktop .site-header-brand__image {
	width: 100%;
	height: 100%;
	max-width: 100%;
	max-height: 100%;
	background: transparent !important;
	object-fit: cover;
	object-position: center 56%;
}

.site-header-brand--mobile {
	width: clamp(6rem, 34vw, 8.25rem);
	max-width: 100%;
	justify-content: center;
}

.site-header-brand--mobile .site-header-brand__image {
	width: 100%;
	height: 2.625rem;
	max-height: 2.625rem;
	object-fit: cover;
	object-position: center 56%;
}

@media (min-width: 1280px) {
	.site-header-root {
		width: 100%;
		max-width: none;
		transform: none;
	}

	.site-header-mainbar {
		position: relative;
		height: var(--tz-site-header-desktop-mainbar-height);
		min-height: var(--tz-site-header-desktop-mainbar-height);
		box-sizing: border-box;
    background: var(--tz-input-surface);
		border-bottom: 1px solid rgba(20, 32, 43, 0.12);
		box-shadow: 0 12px 28px -16px rgba(20, 32, 43, 0.26);
	}

	.desktop-header-grid {
		--site-header-desktop-side-column-width: clamp(10rem, 14vw, 17.5rem);
		display: grid !important;
		/* Equal side columns keep the navigation centered on the whole header. */
		grid-template-columns:
			minmax(0, var(--site-header-desktop-side-column-width))
			minmax(0, 1fr)
			minmax(0, var(--site-header-desktop-side-column-width));
		align-items: center;
		gap: clamp(0.5rem, 1vw, 1rem);
	}

	.desktop-header-grid > nav[data-header-mega-nav] {
		position: static;
		min-width: 0;
		z-index: 1;
		transform: none;
		gap: clamp(0.25rem, 0.9vw, 1.25rem);
	}

	.desktop-header-grid > nav[data-header-mega-nav] > .site-header-menu-laser {
		min-width: 0;
		flex: 0 1 auto;
		padding-inline: clamp(0.5rem, 0.6vw, 0.75rem);
		font-size: clamp(0.875rem, 1.15vw, 1.125rem);
	}

	.desktop-header-grid .site-header-menu-laser__text {
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.desktop-header-grid > :first-child,
	.desktop-header-grid > .site-header-actions {
		position: relative;
		z-index: 2;
	}

	.desktop-header-grid > .site-header-actions {
		margin-left: auto;
	}

}

.site-header-root .site-header-top-icon-button--plain {
	border: 0 !important;
	background: transparent !important;
	background-image: none !important;
	box-shadow: none !important;
}

.site-header-root .site-header-top-icon-button--plain:hover,
.site-header-root .site-header-top-icon-button--plain:focus-visible,
.site-header-root .site-header-top-icon-button--plain[aria-expanded='true'] {
	background: transparent !important;
	background-image: none !important;
	box-shadow: none !important;
}

.site-header-actions {
	--site-header-action-width: 4.5rem;
	--site-header-action-height: 2.25rem;
	--site-header-action-icon-size: 1.375rem;
	display: flex;
	align-items: center;
	gap: 0.38rem !important;
}

.site-header-action-cell {
	display: inline-flex;
	flex: 0 0 var(--site-header-action-width);
	width: var(--site-header-action-width);
	min-width: 0;
	height: var(--site-header-action-height);
	align-items: center;
	justify-content: center;
	margin: 0;
}

.site-header-action-cell--search {
	position: relative;
	overflow: visible;
}

@media (min-width: 1280px) {
	.site-header-action-cell--search {
		flex-basis: var(--site-header-action-width);
		width: var(--site-header-action-width);
	}
}

@media (min-width: 1024px) {
	.site-header-action-cell--search {
		flex-basis: var(--site-header-action-width);
		width: var(--site-header-action-width);
	}
}

@media (min-width: 1280px) {
	.site-header-action-cell--search {
		flex-basis: var(--site-header-action-width);
		width: var(--site-header-action-width);
	}
}

.site-header-language-wrapper {
	margin: 0;
}

.site-header-action-button {
	position: relative;
	box-sizing: border-box;
	display: inline-flex;
	overflow: hidden;
	width: 100% !important;
	min-width: 0 !important;
	height: 100% !important;
	min-height: 0 !important;
	align-items: center;
	justify-content: center;
	margin: 0 !important;
	border: 0 !important;
	border-radius: 9999px;
	background: transparent !important;
	background-image: none !important;
	color: var(--tz-text-primary);
	padding: 0 0.5rem !important;
	letter-spacing: 0;
	line-height: 1;
	box-shadow: none !important;
	transition:
		background 0.18s ease,
		border-color 0.18s ease,
		color 0.18s ease,
		transform 0.18s ease;
}

.site-header-action-button:hover,
.site-header-action-button:focus-visible,
.site-header-action-button[aria-expanded='true'] {
	border: 0 !important;
	background: transparent !important;
	background-image: none !important;
	box-shadow: none !important;
	color: var(--tz-text-primary);
}

.site-header-action-button:focus-visible {
	outline: none !important;
}

.site-header-language-trigger {
	gap: 0.34rem !important;
	border: 0 !important;
	background: transparent !important;
	background-image: none !important;
	box-shadow: none !important;
	color: var(--tz-text-secondary);
	padding-inline: 0.42rem !important;
}

.site-header-language-trigger:hover,
.site-header-language-trigger:focus-visible,
.site-header-language-trigger[aria-expanded='true'] {
	border: 0 !important;
	background: transparent !important;
	background-image: none !important;
	box-shadow: none !important;
	color: var(--tz-text-primary);
}

.site-header-language-trigger > span:first-child {
	width: var(--site-header-action-icon-size) !important;
	height: var(--site-header-action-icon-size) !important;
	flex: 0 0 var(--site-header-action-icon-size) !important;
}

.site-header-language-trigger img {
	display: block;
	width: var(--site-header-action-icon-size) !important;
	height: var(--site-header-action-icon-size) !important;
	flex: 0 0 var(--site-header-action-icon-size) !important;
}

.site-header-language-trigger .iconify,
.site-header-language-trigger svg {
	width: var(--site-header-action-icon-size) !important;
	height: var(--site-header-action-icon-size) !important;
	flex: 0 0 var(--site-header-action-icon-size) !important;
}

.site-header-membership-trigger {
	padding: 0 !important;
}

.site-header-membership-trigger:hover,
.site-header-membership-trigger:focus-visible,
.site-header-membership-trigger[aria-expanded='true'] {
	border: 0 !important;
	background: transparent !important;
	background-image: none !important;
	box-shadow: none !important;
	color: #059669;
}

.site-header-membership-trigger svg {
	width: var(--site-header-action-icon-size) !important;
	height: var(--site-header-action-icon-size) !important;
	flex: 0 0 var(--site-header-action-icon-size) !important;
}

.site-header-search-trigger {
	gap: 0 !important;
	justify-content: center;
	border: 0 !important;
	background: transparent !important;
	background-image: none !important;
	box-shadow: none !important;
	color: var(--tz-text-primary);
	padding: 0 !important;
	font-size: 14px;
	font-weight: 720;
}

.site-header-search-trigger:hover,
.site-header-search-trigger:focus-visible {
	border: 0 !important;
	background: transparent !important;
	background-image: none !important;
	box-shadow: none !important;
	color: var(--tz-text-primary);
}

.site-header-search-trigger__icon {
	width: var(--site-header-action-icon-size);
	height: var(--site-header-action-icon-size);
	flex: 0 0 var(--site-header-action-icon-size);
	margin: 0;
	animation: site-header-search-nudge 30s ease-in-out infinite;
}

.site-header-search-trigger[aria-expanded='true'] .site-header-search-trigger__icon {
	color: var(--tz-site-accent, #059669);
}

.site-header-search-trigger__label {
	display: none;
	min-width: 0;
	align-items: center;
	overflow: hidden;
	padding: 0;
	text-overflow: ellipsis;
	text-transform: none;
	white-space: nowrap;
}

.site-header-search-trigger--mobile {
	width: 100%;
	min-width: 0;
	height: var(--site-header-action-height);
	justify-content: center;
	padding: 0 !important;
	gap: 0 !important;
}

.site-header-search-trigger--mobile .site-header-search-trigger__label {
	display: none;
	min-width: 0;
	overflow: hidden;
	text-overflow: ellipsis;
	white-space: nowrap;
}

.site-header-search-hint {
	position: absolute;
	top: calc(100% + 0.55rem);
	left: 50%;
	z-index: 1250;
	display: grid;
	width: max-content;
	max-width: min(18rem, 72vw);
	transform: translate(-50%, -0.2rem);
	gap: 0.25rem;
	padding: 0.72rem 0.86rem;
	border: 1px solid rgba(20, 32, 43, 0.14);
	border-radius: 10px;
	background: #ffffff;
	box-shadow: 0 12px 34px rgba(20, 32, 43, 0.16);
	opacity: 0;
	pointer-events: none;
	transition: opacity 0.18s ease, transform 0.18s ease;
	animation: site-header-search-hint-cycle 30s ease-in-out infinite;
}

.site-header-search-hint::before {
	content: '';
	position: absolute;
	top: -5px;
	left: 50%;
	width: 9px;
	height: 9px;
	transform: translateX(-50%) rotate(45deg);
	border-top: 1px solid rgba(20, 32, 43, 0.14);
	border-left: 1px solid rgba(20, 32, 43, 0.14);
	background: #ffffff;
}

.site-header-search-hint__title {
	color: var(--tz-text-primary);
	font-size: 14px;
	font-weight: 720;
	line-height: 1.25;
	white-space: nowrap;
}

.site-header-search-hint__body {
	color: var(--tz-text-secondary);
	font-size: 14px;
	font-weight: 500;
	line-height: 1.35;
}

.site-header-action-cell--search:hover .site-header-search-hint,
.site-header-action-cell--search:focus-within .site-header-search-hint {
	transform: translate(-50%, 0);
	animation: none;
	opacity: 1;
}

.site-header-search-hint--mobile {
	top: calc(100% + 0.42rem);
	left: 50%;
	max-width: min(16rem, 78vw);
}

.site-header-actions--mobile {
	--site-header-action-height: 2.75rem;
	--site-header-action-icon-size: 1.5rem;
	display: flex;
	width: 100%;
	max-width: 100%;
	align-items: center;
	justify-content: flex-end;
	margin-left: 0;
	gap: clamp(0.75rem, 4vw, 1rem) !important;
	box-sizing: border-box;
	padding-inline-end: max(0.25rem, env(safe-area-inset-right));
}

.site-header-actions--mobile .site-header-action-cell,
.site-header-actions--mobile .site-header-language-wrapper {
	width: var(--site-header-action-height);
	min-width: var(--site-header-action-height);
	flex: 0 0 var(--site-header-action-height);
}

.site-header-actions--mobile .site-header-action-button {
	width: 100% !important;
	min-width: 100% !important;
	max-width: 100%;
	padding-inline: 0 !important;
}

.site-header-actions--mobile .site-header-search-trigger--mobile {
	width: var(--site-header-action-height);
}

@keyframes site-header-search-nudge {
	0%,
	84%,
	100% {
		transform: translateY(0) scale(1);
	}

	87% {
		transform: translateY(-1px) scale(1.06);
	}

	90% {
		transform: translateY(0) scale(1);
	}

	93% {
		transform: translateY(-1px) scale(1.04);
	}
}

@keyframes site-header-search-hint-cycle {
	0%,
	72%,
	100% {
		opacity: 0;
		transform: translate(-50%, -0.2rem);
	}

	76%,
	88% {
		opacity: 1;
		transform: translate(-50%, 0);
	}
}

@media (prefers-reduced-motion: reduce) {
	.site-header-search-trigger__icon,
	.site-header-search-hint {
		animation: none;
	}
}

.site-header-menu-laser {
	position: relative;
	display: inline-flex;
	align-items: center;
	justify-content: center;
	gap: 0.375rem;
	border: 0;
	border-radius: 9999px;
	background: transparent;
	padding: 0.5rem 0.75rem 0.75rem;
	color: var(--tz-text-primary);
	font-size: 1.125rem;
	font-weight: 800;
	letter-spacing: 0;
	line-height: 1;
	transition: color 0.3s ease;
}

.site-header-menu-laser::after {
	position: absolute;
	bottom: 0.25rem;
	left: 50%;
	width: 0;
	height: 2px;
	content: '';
	transform: translateX(-50%);
	border-radius: 9999px;
	background: #059669;
	box-shadow: 0 0 10px #059669;
	transition:
		width 0.35s cubic-bezier(0.4, 0, 0.2, 1),
		opacity 0.3s ease;
	opacity: 0;
}

.site-header-menu-laser__text {
  display: inline-block;
  transform-origin: center;
  transition:
    color 0.3s ease,
    transform 0.3s cubic-bezier(0.34, 1.56, 0.64, 1);
  text-transform: uppercase;
  white-space: nowrap;
}

.site-header-menu-laser__icon {
	width: 0.875rem;
	height: 0.875rem;
	flex-shrink: 0;
	transition:
		color 0.3s ease,
		transform 0.2s ease;
}

.site-header-menu-laser:hover,
.site-header-menu-laser:focus-visible,
.site-header-menu-laser[aria-expanded='true'] {
	color: var(--tz-text-primary);
}

.site-header-menu-laser:hover::after,
.site-header-menu-laser:focus-visible::after,
.site-header-menu-laser[aria-expanded='true']::after,
.site-header-menu-laser--active::after {
	width: calc(100% - 1.5rem);
	opacity: 1;
}

.site-header-menu-laser:hover .site-header-menu-laser__text,
.site-header-menu-laser:focus-visible .site-header-menu-laser__text,
.site-header-menu-laser[aria-expanded='true'] .site-header-menu-laser__text {
	transform: scale(1.08);
	color: var(--tz-text-primary);
}

.site-header-menu-laser--active {
	color: #059669;
	font-weight: 900;
}

.site-header-menu-laser--active .site-header-menu-laser__text {
	color: #059669;
}

.site-header-menu-laser:focus-visible {
	outline: 1px solid rgb(16 185 129 / 0.55);
	outline-offset: 0.16rem;
}

.site-header-mobile-account-slot {
	min-width: 0;
}

.site-header-mobile-site-navigation-trigger,
.site-header-mobile-account-trigger {
	display: inline-flex;
	width: var(--site-header-action-height, 2.25rem) !important;
	min-width: var(--site-header-action-height, 2.25rem) !important;
	height: var(--site-header-action-height, 2.25rem) !important;
	align-items: center;
	justify-content: center;
	padding: 0;
}

.site-header-mobile-site-navigation-trigger,
.site-header-mobile-account-trigger,
.site-header-search-trigger--mobile {
	min-width: 2.75rem !important;
	width: 2.75rem !important;
	height: 2.75rem !important;
}

.site-header-mobile-site-navigation-trigger__icon,
.site-header-mobile-account-trigger__icon {
	width: var(--site-header-action-icon-size, 1.5rem);
	height: var(--site-header-action-icon-size, 1.5rem);
	flex: 0 0 var(--site-header-action-icon-size, 1.5rem);
	stroke-width: 2.35;
}

.site-header-search-trigger--mobile .site-header-search-trigger__icon {
	stroke-width: 2.35;
}

.site-header-mobile-site-navigation-trigger:hover,
.site-header-mobile-site-navigation-trigger:focus-visible,
.site-header-mobile-account-trigger:hover,
.site-header-mobile-account-trigger:focus-visible {
	color: var(--tz-text-primary);
}

.language-dropdown-layer {
	position: fixed;
	z-index: 1200;
	width: min(24rem, calc(100vw - 1.5rem));
	pointer-events: none;
}

.language-dropdown-surface {
	--language-dropdown-accent-edge: color-mix(
		in srgb,
		var(--tz-site-accent, #059669) 74%,
		transparent
	);
	position: relative;
	display: flex;
	flex-direction: column;
	width: 100%;
	max-height: min(70vh, 34rem);
	overflow: hidden;
	padding: 0.75rem;
	border: 1px solid var(--language-dropdown-accent-edge);
	border-radius: 0.9rem;
	background: #ffffff !important;
	box-shadow:
		0 20px 54px rgba(20, 32, 43, 0.16),
		0 0 0 4px rgba(5, 150, 105, 0.08);
	pointer-events: auto;
}

.language-dropdown-header {
	display: none;
}

.language-dropdown-header__title {
	margin: 0;
	color: var(--tz-text-primary);
	font-size: 1rem;
	font-weight: 800;
	line-height: 1.2;
}

.language-dropdown-header__close {
	flex: 0 0 auto;
}

.language-dropdown-options {
	display: grid;
	grid-template-columns: repeat(2, minmax(0, 1fr));
	gap: 0.5rem;
	min-height: 0;
	overflow-y: auto;
	scrollbar-width: thin;
}

.language-dropdown-surface::after {
	position: absolute;
	top: -0.5rem;
	left: var(--language-dropdown-arrow-left, 50%);
	width: 1rem;
	height: 1rem;
	border-top: 1px solid var(--language-dropdown-accent-edge);
	border-left: 1px solid var(--language-dropdown-accent-edge);
	background: #ffffff;
	content: "";
	transform: translateX(-50%) rotate(45deg);
}

.language-dropdown-options > [role='option'] {
	position: relative;
	z-index: 1;
	min-height: 2.75rem;
	border: 0 !important;
	border-radius: 0.75rem;
	background: #f4f7f8;
	color: var(--tz-text-primary);
	font-size: 14px;
	font-weight: 700;
	line-height: 1.25;
	padding: 0.6rem 0.65rem !important;
}

.language-dropdown-options > [role='option']:hover,
.language-dropdown-options > [role='option']:focus-visible,
.language-dropdown-options > [role='option'][aria-selected='true'] {
	background: var(--tz-surface-muted, #e7edef);
	color: var(--tz-text-primary);
}

@media (max-width: 1279px) {
	.language-dropdown-layer {
		inset: 0;
		box-sizing: border-box;
		padding:
			calc(var(--tz-safe-area-top, 0px) + 0.75rem)
			calc(var(--tz-safe-area-right, 0px) + 0.75rem)
			calc(var(--tz-safe-area-bottom, 0px) + 0.75rem)
			calc(var(--tz-safe-area-left, 0px) + 0.75rem);
		width: 100%;
		background: rgba(15, 23, 42, 0.48);
		display: flex;
		align-items: center;
		justify-content: center;
		pointer-events: auto;
	}

	.language-dropdown-surface {
		width: min(24rem, 100%) !important;
		height: auto !important;
		max-height: min(100%, var(--tz-mobile-dialog-max-height, calc(100dvh - 1.5rem))) !important;
		padding: 0.75rem !important;
		border-radius: 1rem !important;
		background: #ffffff !important;
		box-shadow: 0 18px 42px rgba(20, 32, 43, 0.24);
		pointer-events: auto;
	}

	.language-dropdown-header {
		display: flex;
		min-height: 2.75rem;
		align-items: center;
		justify-content: space-between;
		gap: 0.75rem;
		padding: 0 0.25rem 0.75rem;
	}

	.language-dropdown-options {
		flex: 1 1 auto;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		row-gap: 0.375rem;
		column-gap: 0.5rem;
		align-content: start;
		padding: 0.125rem;
	}

	.language-dropdown-surface::after {
		display: none;
	}

	.language-dropdown-options > [role='option'] {
		min-height: 2.5rem;
		padding-block: 0.5rem !important;
	}
}

.breadcrumb-subnav-backdrop {
	position: fixed;
	inset: 0;
	z-index: 899;
	background: rgba(15, 23, 42, 0.38);
	backdrop-filter: blur(2px);
}

@media (max-width: 1279px) {
	.site-header-root {
		height: var(--tz-site-header-mobile-stack-height);
		max-height: var(--tz-site-header-mobile-stack-height);
	}

	.site-header-surface {
		padding: 0 !important;
	}

	.site-header-language-trigger {
		height: var(--site-header-action-height);
		min-width: 0;
		gap: 0.36rem !important;
		padding-inline: 0.3rem !important;
	}

	.site-header-language-label--mobile {
		display: none;
	}

	.site-header-search-trigger {
		margin: 0 !important;
	}

	.site-header-search-trigger__icon {
		margin-right: 0;
	}

	.site-header-search-hint--mobile {
		display: none !important;
		animation: none !important;
	}

	.site-header-language-wrapper {
		margin: 0;
	}

	.site-header-membership-trigger {
		margin-left: 0;
	}

	.site-header-mobile-surface {
		width: 100%;
		margin: 0;
		padding-right: 0;
		padding-left: 0;
		padding-top: 0;
		height: var(--tz-site-header-mobile-topbar-height);
		min-height: var(--tz-site-header-mobile-topbar-height);
		box-sizing: border-box;
		background: var(--tz-surface-subtle);
		border-bottom: 0;
		box-shadow: none;
	}

	.site-header-mobile-topbar {
		--site-header-action-height: 2.75rem;
		--site-header-action-icon-size: 1.5rem;
		grid-template-columns: minmax(0, 1fr) auto minmax(0, 1fr);
		height: var(--tz-site-header-mobile-topbar-height);
		min-height: var(--tz-site-header-mobile-topbar-height);
		box-sizing: border-box;
		padding-right: max(0.75rem, env(safe-area-inset-right));
		padding-left: max(0.75rem, env(safe-area-inset-left));
		padding-top: 0;
		padding-bottom: 0;
		border-bottom: 0;
	}

	.site-header-mobile-account-slot {
		gap: 0.5rem;
	}

	.site-header-actions--mobile {
		gap: clamp(0.875rem, 4.5vw, 1rem) !important;
		padding-inline-end: 0;
	}

	.site-header-brand--mobile {
		--tz-image-loading-surface: transparent;
		background: transparent !important;
	}

	.site-header-brand--mobile :deep(.tz-storefront-image),
	.site-header-brand--mobile .site-header-brand__image {
		width: 100%;
		height: 2.625rem;
		max-width: 100%;
		max-height: 2.625rem;
		background: transparent !important;
		object-fit: cover;
		object-position: center 56%;
	}

	.site-header-actions--mobile .site-header-action-button,
	.site-header-actions--mobile .site-header-language-trigger,
	.site-header-actions--mobile .site-header-search-trigger {
		color: var(--tz-text-primary) !important;
	}

	.site-header-actions--mobile .site-header-action-button:hover,
	.site-header-actions--mobile .site-header-action-button:focus-visible,
	.site-header-actions--mobile .site-header-action-button[aria-expanded='true'],
	.site-header-actions--mobile .site-header-language-trigger:hover,
	.site-header-actions--mobile .site-header-language-trigger:focus-visible,
	.site-header-actions--mobile .site-header-language-trigger[aria-expanded='true'],
	.site-header-actions--mobile .site-header-search-trigger:hover,
	.site-header-actions--mobile .site-header-search-trigger:focus-visible {
		color: var(--tz-text-primary) !important;
	}


}

/* iPad / small tablets: prevent desktop language switcher from overflowing header pill */
@media (min-width: 768px) and (max-width: 1100px) {
	.site-header-root {
		width: 100%;
	}

	.desktop-header-grid {
		display: grid !important;
		grid-template-columns: 168px minmax(0, 1fr) 152px;
		gap: 0.5rem;
		align-items: center;
	}

	.desktop-header-grid > :first-child {
		min-width: 0;
	}

	.desktop-header-grid > nav {
		position: static;
		min-width: 0;
		width: 100%;
		transform: none;
		justify-content: space-between;
		gap: 0;
	}

	.site-header-menu-laser {
		flex: 1 1 0;
		min-width: 0;
		padding-inline: 0.35rem;
	}

	.desktop-lang-switcher {
		width: 106px;
		padding-inline: 0.5rem;
	}
}

/* tablet-768: 768x1024 等宽度段，限制 SiteHeader 高度为 130px */
@media (min-width: 768px) and (max-width: 819px) {
	.site-header-root {
		max-height: 130px;
	}
}

/* LeverAndPoint 弹窗使用的自下而上滑入动画（与 CartDrawer/QuickBuy/Wishlist 保持一致） */
.slide-up-enter-active,
.slide-up-leave-active {
	transition: transform 0.3s ease-out, opacity 0.3s ease-out;
}

.slide-up-enter-from,
.slide-up-leave-to {
	transform: translateY(100%);
	opacity: 0;
}

.slide-up-enter-to,
.slide-up-leave-from {
	transform: translateY(0%);
	opacity: 1;
}

@media (max-width: 1279px) {
	.leverandpoint-modal-shell {
		height: min(95vh, calc(var(--tz-mobile-safe-viewport-height, 100vh) - 16px));
		max-height: min(95vh, calc(var(--tz-mobile-safe-viewport-height, 100vh) - 16px));
	}

	@supports (height: 100svh) {
		.leverandpoint-modal-shell {
			height: min(95svh, calc(var(--tz-mobile-safe-viewport-height, 100svh) - 16px));
			max-height: min(95svh, calc(var(--tz-mobile-safe-viewport-height, 100svh) - 16px));
		}
	}

	@supports (height: 100dvh) {
		.leverandpoint-modal-shell {
			height: min(95dvh, calc(var(--tz-mobile-safe-viewport-height, 100dvh) - 16px));
			max-height: min(95dvh, calc(var(--tz-mobile-safe-viewport-height, 100dvh) - 16px));
		}
	}
}

/* tablet-820: 820x1180 等宽度段，限制 SiteHeader 高度为 130px */
@media (min-width: 820px) and (max-width: 1023px) {
	.site-header-root {
		max-height: 130px;
	}
}

/* Light storefront chrome: keep the brand green for active states and focus. */
:global(.tz-light-theme) .site-header-surface {
	background: #ffffff;
	color: var(--tz-text-primary);
}

:global(.tz-light-theme) .site-header-mainbar {
    background: var(--tz-input-surface) !important;
	border-bottom: 1px solid rgba(20, 32, 43, 0.12);
	box-shadow: 0 12px 28px -16px rgba(20, 32, 43, 0.26) !important;
}

:global(.tz-light-theme) .site-header-action-button,
:global(.tz-light-theme) .site-header-language-trigger,
:global(.tz-light-theme) .site-header-menu-laser {
	color: var(--tz-text-secondary);
}

:global(.tz-light-theme) .site-header-action-button:hover,
:global(.tz-light-theme) .site-header-action-button:focus-visible,
:global(.tz-light-theme) .site-header-action-button[aria-expanded='true'],
:global(.tz-light-theme) .site-header-language-trigger:hover,
:global(.tz-light-theme) .site-header-language-trigger:focus-visible,
:global(.tz-light-theme) .site-header-language-trigger[aria-expanded='true'],
:global(.tz-light-theme) .site-header-menu-laser:hover,
:global(.tz-light-theme) .site-header-menu-laser:focus-visible,
:global(.tz-light-theme) .site-header-menu-laser[aria-expanded='true'] {
	color: var(--tz-text-primary);
}

:global(.tz-light-theme) .language-dropdown-surface {
	background: #ffffff !important;
	box-shadow: 0 18px 42px rgba(20, 32, 43, 0.16);
}

:global(.tz-light-theme) .language-dropdown-surface {
	border-color: rgba(20, 32, 43, 0.12);
}

</style>
