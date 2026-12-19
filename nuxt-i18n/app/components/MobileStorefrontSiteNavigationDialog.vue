<template>
  <Teleport to="body">
    <div
      class="sidebar-backdrop fixed inset-0 bg-slate-900/20 backdrop-blur-sm z-[9998]"
      data-mobile-page-scroll-lock="true"
      :class="{ 'sidebar-backdrop--open': panelIsOpen }"
      :aria-hidden="!panelIsOpen"
      @click="emit('close')"
    />

    <aside
      class="fixed left-0 top-0 sidepanel-shell pointer-events-none z-[9999]"
      :aria-label="navigationTitle"
      :aria-hidden="!panelIsOpen"
    >
      <section
        ref="dialogElement"
        :id="dialogId"
        class="sidebar-panel relative w-[85vw] md:w-[45vw] h-full flex border tz-border-subtle rounded-none md:rounded-2xl shadow-md pointer-events-auto transition-transform duration-[280ms] ease-in-out"
        :class="panelIsOpen ? 'translate-x-0' : '-translate-x-full'"
        role="dialog"
        aria-modal="true"
        :aria-labelledby="dialogTitleId"
        tabindex="-1"
        @click.stop
        @keydown="handleDialogKeydown"
      >
        <div
          class="w-full h-full min-h-0 box-border m-0 relative flex flex-col overflow-hidden px-2 pb-0 md:px-4 md:pb-4 rounded-none md:rounded-2xl"
        >
          <h2 :id="dialogTitleId" class="sr-only">
            {{ navigationTitle }}
          </h2>

          <div
            class="mobile-storefront-site-navigation-dialog__navigation-controls"
            :class="{ 'mobile-storefront-site-navigation-dialog__navigation-controls--section-open': activeNavigationPage }"
            role="group"
            :aria-label="navigationTitle"
          >
            <button
              v-if="activeNavigationPage"
              ref="backButtonElement"
              class="mobile-storefront-site-navigation-dialog__back-button"
              type="button"
              @click="returnToPreviousNavigationPage"
            >
              <Icon name="lucide:arrow-left" aria-hidden="true" />
              <span>{{ backButtonLabel }}</span>
            </button>

            <button
              ref="closeButtonElement"
              class="mobile-storefront-site-navigation-dialog__close-button"
              :class="{ 'mobile-storefront-site-navigation-dialog__close-button--section-open': activeNavigationPage }"
              type="button"
              :aria-label="t('common.close', 'Close')"
              @click="emit('close')"
            >
              <Icon name="lucide:x" aria-hidden="true" />
            </button>
          </div>

          <div
            ref="navigationScrollContainer"
            class="min-h-0 flex-1 overflow-y-auto overscroll-contain"
          >
            <Transition
              name="mobile-storefront-navigation-page"
              mode="out-in"
              @after-enter="focusNavigationPageEntry"
            >
              <nav
                v-if="!activeNavigationPage"
                key="navigation-categories"
                class="mobile-storefront-site-navigation-dialog__section-list"
                :aria-label="navigationTitle"
              >
                <template v-for="section in navigationSections" :key="section.id">
                  <button
                    v-if="sectionHasSubpages(section)"
                    :id="sectionButtonId(section.id)"
                    type="button"
                    class="mobile-storefront-site-navigation-dialog__section-button"
                    @click="openNavigationSection(section.id)"
                  >
                    <span>{{ t(section.titleKey, section.fallback || section.id) }}</span>
                    <Icon name="lucide:plus" aria-hidden="true" />
                  </button>
                  <NuxtLink
                    v-else-if="section.titleLinkTo"
                    :to="localePath(section.titleLinkTo)"
                    class="mobile-storefront-site-navigation-dialog__section-link"
                    @click="emit('navigate')"
                  >
                    <span>{{ t(section.titleKey, section.fallback || section.id) }}</span>
                    <Icon name="lucide:arrow-right" aria-hidden="true" />
                  </NuxtLink>
                </template>
              </nav>

              <section
                v-else
                :key="activeNavigationPage.id"
                class="mobile-storefront-site-navigation-dialog__page"
                :aria-label="activeNavigationPageTitle"
              >
                <h2 class="sr-only">{{ activeNavigationPageTitle }}</h2>

                <template v-if="isShopRootPage">
                  <div
                    v-if="!shopNavigationComponents || shopNavigationTranslationsLoadedLocale !== String(locale || 'en')"
                    class="mobile-storefront-site-navigation-dialog__shop-state"
                    :aria-busy="!shopNavigationComponentsLoadFailed"
                  >
                    <p :role="shopNavigationComponentsLoadFailed ? 'alert' : 'status'">
                      {{ shopNavigationComponentsLoadFailed
                        ? t('header.primaryNavigation.loadFailed', 'The shop menu could not be loaded. Please try again.')
                        : t('header.primaryNavigation.loading', 'Loading menu…') }}
                    </p>
                    <button
                      v-if="shopNavigationComponentsLoadFailed"
                      type="button"
                      @click="loadShopNavigationComponents"
                    >
                      {{ t('common.retry', 'Retry') }}
                    </button>
                  </div>

                  <template v-else>
                    <div
                      :id="mobileShopTabListId"
                      class="mobile-storefront-site-navigation-dialog__shop-tabs"
                      role="tablist"
                      :aria-label="activeNavigationPageTitle"
                    >
                      <button
                        :id="mobileShopTabId('featured')"
                        type="button"
                        role="tab"
                        class="mobile-storefront-site-navigation-dialog__shop-tab"
                        :class="{ 'mobile-storefront-site-navigation-dialog__shop-tab--active': activeMobileShopTab === 'featured' }"
                        :tabindex="activeMobileShopTab === 'featured' ? 0 : -1"
                        :aria-selected="activeMobileShopTab === 'featured'"
                        :aria-controls="mobileShopPanelId('featured')"
                        @click="activeMobileShopTab = 'featured'"
                        @keydown="handleMobileShopTabKeydown($event, 'featured')"
                      >
                        {{ t('home.mainProductCategories.eyebrow', 'Featured') }}
                      </button>
                      <button
                        :id="mobileShopTabId('categories')"
                        type="button"
                        role="tab"
                        class="mobile-storefront-site-navigation-dialog__shop-tab"
                        :class="{ 'mobile-storefront-site-navigation-dialog__shop-tab--active': activeMobileShopTab === 'categories' }"
                        :tabindex="activeMobileShopTab === 'categories' ? 0 : -1"
                        :aria-selected="activeMobileShopTab === 'categories'"
                        :aria-controls="mobileShopPanelId('categories')"
                        @click="activeMobileShopTab = 'categories'"
                        @keydown="handleMobileShopTabKeydown($event, 'categories')"
                      >
                        {{ t('shopCategoryMenu.ariaLabel', 'Categories') }}
                      </button>
                    </div>

                    <div
                      :id="mobileShopPanelId('featured')"
                      class="mobile-storefront-site-navigation-dialog__shop-panel"
                      role="tabpanel"
                      :aria-labelledby="mobileShopTabId('featured')"
                      :hidden="activeMobileShopTab !== 'featured'"
                      :tabindex="activeMobileShopTab === 'featured' ? 0 : undefined"
                    >
                      <Suspense v-if="activeMobileShopTab === 'featured'">
                        <component
                          :is="shopNavigationComponents.homeMainProductCategories"
                          section-anchor-id="mobile-storefront-navigation-main-product-categories"
                          :show-heading="false"
                          :show-eyebrow="false"
                          :show-shop-all-link="false"
                        />
                        <template #fallback>
                          <p role="status">{{ t('header.primaryNavigation.loading', 'Loading menu…') }}</p>
                        </template>
                      </Suspense>
                    </div>

                    <div
                      :id="mobileShopPanelId('categories')"
                      class="mobile-storefront-site-navigation-dialog__shop-panel"
                      role="tabpanel"
                      :aria-labelledby="mobileShopTabId('categories')"
                      :hidden="activeMobileShopTab !== 'categories'"
                      :tabindex="activeMobileShopTab === 'categories' ? 0 : undefined"
                    >
                      <component
                        v-if="activeMobileShopTab === 'categories'"
                        :is="shopNavigationComponents.homeRideCategoryStrip"
                        section-anchor-id="mobile-storefront-navigation-product-categories"
                        :category-group-columns="1"
                        category-group-id-prefix="mobile-storefront-navigation-product-category"
                        show-category-data-states
                        @navigate="emit('navigate')"
                        @open-product-filter="emit('open-product-filter')"
                      />
                    </div>
                  </template>
                </template>

                <PrimaryToolNavigationCards
                  v-else-if="isToolsRootPage"
                  :cards="primaryToolsNavigationCards"
                  compact
                  @navigate="emit('navigate')"
                />

                <FooterMenus
                  v-else-if="activeNavigationMenu"
                  :menus="[activeNavigationMenu]"
                  mobile-navigation-drilldown
                  hide-section-titles
                  :wait-for-translations="false"
                  :id-prefix="`${dialogId}-navigation-page-${navigationPageStack.length}`"
                  @navigate="emit('navigate')"
                  @open-submenu="openNavigationSubmenu"
                />
              </section>
            </Transition>
          </div>
        </div>
      </section>
    </aside>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, nextTick, ref, shallowRef, watch } from 'vue'
import { useI18n, useLocalePath } from '#imports'
import FooterMenus from '~/components/FooterMenus.vue'
import PrimaryToolNavigationCards from '~/components/PrimaryToolNavigationCards.vue'
import { usePageMessages } from '~/composables/usePageMessages'
import { useStorefrontFooterNavigationSections } from '~/composables/useStorefrontFooterNavigationSections'
import { preloadHeaderPrimaryNavigationShopComponents } from '~/utils/headerPrimaryNavigationShopComponentPreloading'
import { primaryMegaNavSections } from '~/utils/primaryMegaNav'
import type { FooterNavigationItem, FooterSection } from '~/utils/footerMenus'

type MobileShopTabId = 'categories' | 'featured'
type MobileNavigationPageKind = 'section' | 'submenu'

interface MobileStorefrontNavigationPage {
  id: string
  kind: MobileNavigationPageKind
  sectionId: string
  titleKey: string
  fallback: string
  links: FooterNavigationItem[]
}

const props = defineProps<{
  open: boolean
  dialogId: string
}>()

const emit = defineEmits<{
  close: []
  navigate: []
  'open-product-filter': []
}>()

const { t, locale } = useI18n()
const localePath = useLocalePath()
const { loadPageMessages: loadHomePageMessages } = usePageMessages('home')
const {
  allFooterNavigationSections,
  loadProductCategories,
} = useStorefrontFooterNavigationSections()
const primaryToolsNavigationCards = primaryMegaNavSections.find(section => section.id === 'tools')?.cards || []
const dialogElement = ref<HTMLElement | null>(null)
const navigationScrollContainer = ref<HTMLElement | null>(null)
const closeButtonElement = ref<HTMLButtonElement | null>(null)
const backButtonElement = ref<HTMLButtonElement | null>(null)
const panelIsOpen = ref(false)
const lastSelectedNavigationSectionId = ref('')
const navigationPageStack = ref<MobileStorefrontNavigationPage[]>([])
const activeMobileShopTab = ref<MobileShopTabId>('featured')
const shopNavigationComponents = shallowRef<Awaited<ReturnType<typeof preloadHeaderPrimaryNavigationShopComponents>> | null>(null)
const shopNavigationComponentsLoadFailed = ref(false)
const shopNavigationTranslationsLoadedLocale = ref('')
const dialogTitleId = computed(() => `${props.dialogId}-title`)
const mobileShopTabListId = computed(() => `${props.dialogId}-shop-tab-list`)
const navigationTitle = computed(() => t('header.mobilePrimaryNavigation.ariaLabel', 'Site navigation') as string)
const navigationSections = computed<FooterSection[]>(() => (
  [...allFooterNavigationSections.value]
    .sort((left, right) => {
      if (left.id === 'shop') return -1
      if (right.id === 'shop') return 1
      return 0
    })
))
const activeNavigationPage = computed(() => navigationPageStack.value.at(-1) || null)
const activeNavigationPageTitle = computed(() => (
  activeNavigationPage.value
    ? t(activeNavigationPage.value.titleKey, activeNavigationPage.value.fallback) as string
    : navigationTitle.value
))
const backButtonLabel = computed(() => {
  if (navigationPageStack.value.length <= 1) {
    return t('header.mobilePrimaryNavigation.back', 'Back to categories') as string
  }

  const parentPage = navigationPageStack.value.at(-2)
  if (!parentPage) return t('header.mobilePrimaryNavigation.back', 'Back to categories') as string

  return t('header.mobilePrimaryNavigation.backToSection', {
    section: t(parentPage.titleKey, parentPage.fallback),
  }) as string
})
const activeNavigationMenu = computed<FooterSection | null>(() => {
  const page = activeNavigationPage.value
  if (!page) return null

  if (page.kind === 'section') {
    return navigationSections.value.find(section => section.id === page.sectionId) || null
  }

  return {
    id: page.id,
    titleKey: page.titleKey,
    fallback: page.fallback,
    links: page.links,
  }
})
const isShopRootPage = computed(() => (
  activeNavigationPage.value?.kind === 'section' && activeNavigationPage.value.sectionId === 'shop'
))
const isToolsRootPage = computed(() => (
  activeNavigationPage.value?.kind === 'section' && activeNavigationPage.value.sectionId === 'tools'
))

const sectionButtonId = (sectionId: string) => `${props.dialogId}-section-button-${sectionId}`
const mobileShopTabId = (tabId: MobileShopTabId) => `${props.dialogId}-shop-tab-${tabId}`
const mobileShopPanelId = (tabId: MobileShopTabId) => `${props.dialogId}-shop-panel-${tabId}`

function sectionHasSubpages(section: FooterSection): boolean {
  return section.links.length > 0 || section.id === 'shop'
}

function openNavigationSection(sectionId: string): void {
  const section = navigationSections.value.find(candidate => candidate.id === sectionId)
  if (!section || !sectionHasSubpages(section)) return

  lastSelectedNavigationSectionId.value = sectionId
  navigationPageStack.value.push({
    id: `section-${section.id}`,
    kind: 'section',
    sectionId: section.id,
    titleKey: section.titleKey,
    fallback: section.fallback || section.id,
    links: section.links,
  })
  navigationScrollContainer.value?.scrollTo({ top: 0 })
  void nextTick(() => backButtonElement.value?.focus())
}

function openNavigationSubmenu(item: FooterNavigationItem): void {
  const activePage = activeNavigationPage.value
  if (!activePage || !item.children?.length) return

  const childPageIndex = navigationPageStack.value.length
  const childPageTitle = item.fallback || item.labelKey || activePage.fallback
  navigationPageStack.value.push({
    id: `${activePage.id}-submenu-${childPageIndex}`,
    kind: 'submenu',
    sectionId: activePage.sectionId,
    titleKey: item.labelKey || activePage.titleKey,
    fallback: childPageTitle,
    links: item.children,
  })
  navigationScrollContainer.value?.scrollTo({ top: 0 })
  void nextTick(() => backButtonElement.value?.focus())
}

function returnToPreviousNavigationPage(): void {
  navigationPageStack.value.pop()
  navigationScrollContainer.value?.scrollTo({ top: 0 })
}

function focusNavigationPageEntry(): void {
  if (activeNavigationPage.value) {
    backButtonElement.value?.focus()
    return
  }

  document.getElementById(sectionButtonId(lastSelectedNavigationSectionId.value))?.focus()
}

async function loadShopNavigationComponents(): Promise<void> {
  const requestedLocale = String(locale.value || 'en')
  if (shopNavigationTranslationsLoadedLocale.value === requestedLocale && shopNavigationComponents.value) return

  shopNavigationComponentsLoadFailed.value = false
  shopNavigationTranslationsLoadedLocale.value = ''

  try {
    await loadHomePageMessages(requestedLocale)
    if (String(locale.value || 'en') !== requestedLocale) return
    shopNavigationTranslationsLoadedLocale.value = requestedLocale
    if (!shopNavigationComponents.value) {
      shopNavigationComponents.value = await preloadHeaderPrimaryNavigationShopComponents()
    }
  } catch {
    if (String(locale.value || 'en') !== requestedLocale) return
    shopNavigationComponentsLoadFailed.value = true
  }
}

function handleMobileShopTabKeydown(event: KeyboardEvent, currentTab: MobileShopTabId): void {
  const isRightToLeft = document.documentElement.dir === 'rtl'
  const nextKey = isRightToLeft ? 'ArrowLeft' : 'ArrowRight'
  const previousKey = isRightToLeft ? 'ArrowRight' : 'ArrowLeft'
  let nextTab: MobileShopTabId

  if (event.key === nextKey || event.key === previousKey) {
    nextTab = currentTab === 'categories' ? 'featured' : 'categories'
  } else if (event.key === 'Home') {
    nextTab = 'featured'
  } else if (event.key === 'End') {
    nextTab = 'categories'
  } else {
    return
  }

  event.preventDefault()
  activeMobileShopTab.value = nextTab
  void nextTick(() => {
    document.getElementById(mobileShopTabId(nextTab))?.focus()
  })
}

watch(() => props.open, (nextOpen) => {
  if (!nextOpen) {
    panelIsOpen.value = false
    navigationPageStack.value = []
    return
  }

  navigationPageStack.value = []
  void nextTick(() => {
    panelIsOpen.value = true
    closeButtonElement.value?.focus()
  })
}, { immediate: true })

watch([() => props.open, activeNavigationPage, locale], ([nextOpen, nextPage]) => {
  if (nextOpen && nextPage?.kind === 'section' && nextPage.sectionId === 'shop') {
    void loadShopNavigationComponents()
  }
}, { immediate: true })

if (import.meta.client) {
  void loadProductCategories()
}

function handleDialogKeydown(event: KeyboardEvent): void {
  if (event.key !== 'Tab') return

  const focusableElements = Array.from(
    dialogElement.value?.querySelectorAll<HTMLElement>(
      'a[href], button:not([disabled]), [tabindex]:not([tabindex="-1"])',
    ) || [],
  ).filter(element => element.getClientRects().length > 0)
  const firstFocusableElement = focusableElements[0]
  const lastFocusableElement = focusableElements.at(-1)

  if (event.shiftKey && (
    document.activeElement === firstFocusableElement ||
    document.activeElement === dialogElement.value
  )) {
    event.preventDefault()
    lastFocusableElement?.focus()
  } else if (!event.shiftKey && document.activeElement === lastFocusableElement) {
    event.preventDefault()
    firstFocusableElement?.focus()
  }
}
</script>

<style scoped>
.sidebar-panel {
  background: var(--tz-card-surface);
}

.sidebar-backdrop {
  opacity: 0;
  pointer-events: none;
  transition: opacity 160ms ease-out;
}

.sidebar-backdrop--open {
  opacity: 1;
  pointer-events: auto;
}

.sidepanel-shell {
  height: var(--tz-mobile-safe-viewport-height, 100vh);
}

@supports (height: 100svh) {
  .sidepanel-shell {
    height: var(--tz-mobile-safe-viewport-height, 100svh);
  }
}

@supports (height: 100dvh) {
  .sidepanel-shell {
    height: var(--tz-mobile-safe-viewport-height, 100dvh);
  }
}

@media (max-width: 767px) {
  .sidepanel-shell {
    top: var(--tz-safe-area-top, 0px);
  }

  .sidepanel-shell > .sidebar-panel > div {
    padding-bottom: var(--tz-mobile-modal-safe-padding-bottom, 0.75rem);
  }
}

.mobile-storefront-site-navigation-dialog__navigation-controls {
  position: relative;
  z-index: 2;
  flex: 0 0 auto;
  height: 3rem;
  margin: 0 -0.5rem 0.25rem;
  padding-inline: 0.5rem;
  background: var(--tz-surface-subtle);
}

.mobile-storefront-site-navigation-dialog__back-button,
.mobile-storefront-site-navigation-dialog__close-button {
  position: absolute;
  top: 50%;
  display: inline-flex;
  width: 2.5rem;
  height: 2.5rem;
  align-items: center;
  justify-content: center;
  border: 1px solid var(--tz-border-subtle);
  border-radius: 9999px;
  cursor: pointer;
  transform: translateY(-50%);
  transition: inset-inline-start 240ms ease, opacity 180ms ease, transform 240ms ease;
}

.mobile-storefront-site-navigation-dialog__close-button {
  inset-inline-start: 50%;
  background: #000;
  border-color: #000;
  color: #fff;
  transform: translate(-50%, -50%);
}

.mobile-storefront-site-navigation-dialog__close-button--section-open {
  inset-inline-start: calc(100% - 3rem);
  transform: translateY(-50%);
}

.mobile-storefront-site-navigation-dialog__back-button {
  inset-inline-start: 0.5rem;
  width: auto;
  max-width: calc(100% - 4.5rem);
  justify-content: flex-start;
  gap: 0.45rem;
  padding-inline: 0.25rem;
  border: 0;
  border-radius: 0.5rem;
  background: transparent;
  color: var(--tz-text-secondary);
  font-size: 0.875rem;
  font-weight: 600;
  opacity: 0;
  pointer-events: none;
  transform: translate(-0.5rem, -50%);
}

.mobile-storefront-site-navigation-dialog__back-button span {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.mobile-storefront-site-navigation-dialog__navigation-controls--section-open .mobile-storefront-site-navigation-dialog__back-button {
  opacity: 1;
  pointer-events: auto;
  transform: translate(0, -50%);
}

.mobile-storefront-site-navigation-dialog__back-button:focus-visible,
.mobile-storefront-site-navigation-dialog__close-button:focus-visible,
.mobile-storefront-site-navigation-dialog__section-button:focus-visible {
  outline: 2px solid var(--tz-text-primary);
  outline-offset: 2px;
}

.mobile-storefront-site-navigation-dialog__section-list {
  display: grid;
  gap: 0;
}

.mobile-storefront-site-navigation-dialog__section-button {
  display: flex;
  min-height: 3rem;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  padding: 0.55rem 0.25rem;
  border: 0;
  border-radius: 0;
  background: transparent;
  color: var(--tz-text-primary);
  font-size: 1rem;
  font-weight: 700;
  line-height: 1.25;
  text-align: start;
  transition: color 160ms ease;
}

.mobile-storefront-site-navigation-dialog__section-button :deep(svg),
.mobile-storefront-site-navigation-dialog__section-link :deep(svg) {
  width: 1rem;
  height: 1rem;
  flex: 0 0 auto;
}

.mobile-storefront-site-navigation-dialog__section-link {
  display: flex;
  min-height: 3rem;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  padding: 0.55rem 0.25rem;
  color: var(--tz-text-primary);
  font-size: 1rem;
  font-weight: 700;
  line-height: 1.25;
  text-decoration: none;
}

.mobile-storefront-site-navigation-dialog__section-link:hover {
  color: var(--tz-text-secondary);
}

.mobile-storefront-site-navigation-dialog__section-button:hover {
  color: var(--tz-text-secondary);
}

.mobile-storefront-navigation-page-enter-active,
.mobile-storefront-navigation-page-leave-active {
  transition: opacity 150ms ease, transform 150ms ease;
}

.mobile-storefront-navigation-page-enter-from {
  opacity: 0;
  transform: translateX(0.5rem);
}

.mobile-storefront-navigation-page-leave-to {
  opacity: 0;
  transform: translateX(-0.5rem);
}

.mobile-storefront-site-navigation-dialog__shop-tabs {
  display: flex;
  gap: 0.15rem;
  margin: 0.15rem 0 0.85rem;
  padding: 0.15rem;
  border: 1px solid var(--tz-border-subtle);
  border-radius: 9999px;
  background: var(--tz-surface-subtle);
  overflow-x: auto;
  overscroll-behavior-inline: contain;
  scrollbar-width: none;
  scroll-snap-type: x proximity;
}

.mobile-storefront-site-navigation-dialog__shop-tabs::-webkit-scrollbar {
  display: none;
}

.mobile-storefront-site-navigation-dialog__shop-tab {
  flex: 1 0 max-content;
  min-width: 0;
  min-height: 2.25rem;
  padding: 0.25rem 0.9rem;
  border: 1px solid transparent;
  border-radius: 9999px;
  background: transparent;
  color: var(--tz-text-secondary);
  font-size: 0.875rem;
  font-weight: 700;
  line-height: 1.25;
  text-align: center;
  white-space: nowrap;
  scroll-snap-align: start;
}

.mobile-storefront-site-navigation-dialog__shop-tab--active {
  border-color: var(--tz-border-subtle);
  background: var(--tz-card-surface);
  color: var(--tz-text-accent, #059669);
  box-shadow: 0 2px 8px -4px rgba(20, 32, 43, 0.28);
}

.mobile-storefront-site-navigation-dialog__shop-tab:focus-visible {
  outline: 2px solid var(--tz-site-accent, #059669);
  outline-offset: 1px;
}

.mobile-storefront-site-navigation-dialog__shop-panel {
  min-width: 0;
}

.mobile-storefront-site-navigation-dialog__shop-panel[hidden] {
  display: none;
}

.mobile-storefront-site-navigation-dialog__shop-panel :deep(.page-content-shell) {
  padding-inline: 0;
}

.mobile-storefront-site-navigation-dialog__shop-panel :deep(#mobile-storefront-navigation-product-categories) {
  padding-block: 0;
}

.mobile-storefront-site-navigation-dialog__shop-panel :deep(.home-ride-category-strip__groups) {
  grid-template-columns: minmax(0, 1fr);
}

.mobile-storefront-site-navigation-dialog__shop-panel :deep(.home-main-product-categories) {
  padding-block: 0;
}

.mobile-storefront-site-navigation-dialog__shop-panel :deep(.home-main-product-categories__paged-grid) {
  grid-template-columns: minmax(0, 1fr);
}

.mobile-storefront-site-navigation-dialog__shop-state {
  color: var(--tz-text-secondary);
}

.mobile-storefront-site-navigation-dialog__shop-state p {
  margin: 0.5rem 0;
}

.mobile-storefront-site-navigation-dialog__shop-state button {
  min-height: 2.5rem;
  padding: 0.45rem 0.85rem;
  border: 1px solid var(--tz-border-subtle);
  border-radius: 0.6rem;
  background: var(--tz-card-surface);
  color: var(--tz-text-primary);
  font-weight: 700;
}

@media (prefers-reduced-motion: reduce) {
  .mobile-storefront-site-navigation-dialog__back-button,
  .mobile-storefront-site-navigation-dialog__close-button,
  .mobile-storefront-navigation-page-enter-active,
  .mobile-storefront-navigation-page-leave-active {
    transition-duration: 0.01ms;
  }
}

</style>
