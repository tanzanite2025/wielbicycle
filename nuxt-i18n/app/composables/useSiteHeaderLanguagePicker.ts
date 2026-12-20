import { computed, nextTick, onBeforeUnmount, ref, type ComponentPublicInstance, type Ref } from 'vue'
import { useI18n, useLocalePath, useRouter, useState } from '#imports'
import { useOverlayBackStack, type OverlayCloseReason } from '~/composables/useOverlayBackStack'

type LocaleOption = { code: string; name?: string; iso?: string }

type SiteHeaderLanguagePickerOptions = {
  isDesktopLanguageLayout: Ref<boolean>
  desktopLanguageTriggerRef: Ref<HTMLElement | null>
  mobileLanguageTriggerRef: Ref<HTMLElement | null>
  languageDropdownSurfaceRef: Ref<HTMLElement | null>
  closeMegaNav: () => void
  closeBreadcrumbSubNav: () => void | Promise<void>
}

export function useSiteHeaderLanguagePicker({
  isDesktopLanguageLayout,
  desktopLanguageTriggerRef,
  mobileLanguageTriggerRef,
  languageDropdownSurfaceRef,
  closeMegaNav,
  closeBreadcrumbSubNav,
}: SiteHeaderLanguagePickerOptions) {
  const { locale, locales, setLocale, t } = useI18n() as any
  const localePath = useLocalePath()
  const router = useRouter()
  const overlayBackStack = useOverlayBackStack()
  const alternateLinksOverride = useState<{ code: string; path: string }[] | null>(
    'alternateLinksOverride',
    () => null,
  )

  const switchLocalePath = (targetLocale: string) => {
    const currentRoute = router.currentRoute.value
    // 宽松断言交给 vue-i18n 处理具体的 locale 类型，避免 TS 联合类型报错
    return localePath({
      path: currentRoute.path || '/',
      query: currentRoute.query,
      hash: currentRoute.hash,
    }, targetLocale as any)
  }

  const isOpen = ref(false)
  const languageDropdownStyle = ref<Record<string, string>>({
    left: 'max(12px, calc(100vw - min(24rem, calc(100vw - 1.5rem)) - 12px))',
    top: 'calc(var(--site-header-overlay-offset, 0px) + 0.75rem)',
    '--language-dropdown-arrow-left': 'calc(100% - 24px)',
  })
  let languageDropdownPositionFrame: number | null = null

  const cleanupLanguageDropdownPosition = () => {
    if (languageDropdownPositionFrame !== null && typeof window !== 'undefined') {
      window.cancelAnimationFrame(languageDropdownPositionFrame)
      languageDropdownPositionFrame = null
    }
  }

  const closeLanguageState = (_reason?: OverlayCloseReason) => {
    isOpen.value = false
    cleanupLanguageDropdownPosition()
  }

  const closeLanguage = (reason: OverlayCloseReason = 'user') => {
    // Hide the popover immediately; browser history cleanup can finish afterward.
    closeLanguageState()
    void overlayBackStack.close('language', reason)
  }

  const normalizedLocales = computed<LocaleOption[]>(() => {
    const list = locales.value
    if (Array.isArray(list)) {
      return list.map((entry: any) => ({
        code: entry.code,
        name: entry.name,
        iso: entry.iso,
      }))
    }
    return []
  })

  type LocaleCode = typeof locale.value
  const isLocaleCode = (value: string): value is LocaleCode => {
    return normalizedLocales.value.some((item: LocaleOption) => item.code === value)
  }

  const currentLocale = computed<LocaleOption>(() => {
    return (
      normalizedLocales.value.find((l: LocaleOption) => l.code === locale.value) ||
      normalizedLocales.value[0] ||
      { code: locale.value }
    )
  })

  const currentLocaleLabel = computed(() => {
    const entry = currentLocale.value
    const raw = entry.iso?.split('-')[0] || entry.code || ''
    return (raw.replace('_', '-').split('-')[0] || '').slice(0, 2).toUpperCase()
  })

  const availableLocales = computed<LocaleOption[]>(() => {
    return normalizedLocales.value
  })

  const buttonId = 'lang-switcher-button'
  const dropdownId = 'lang-switcher-dropdown'
  const languagePickerTitleId = 'lang-switcher-title'
  const languagePickerOptionsId = 'lang-switcher-options'
  const languagePickerTitle = computed(() => t('header.languagePicker.title', 'Language'))
  const languagePickerTriggerLabel = computed(() => t('header.languagePicker.trigger', 'Switch language'))
  const languagePickerCloseLabel = computed(() => t('header.languagePicker.close', 'Close language picker'))
  const languagePickerOptionsLabel = computed(() => t('header.languagePicker.optionsLabel', 'Choose a language'))

  const optionRefs = ref<HTMLElement[]>([])
  const setOptionRef = (el: Element | ComponentPublicInstance | null, index: number) => {
    const target = (el && '$el' in el)
      ? ((el as ComponentPublicInstance).$el as HTMLElement | null)
      : (el as HTMLElement | null)
    if (!target) return
    optionRefs.value[index] = target
  }

  const setOptionRefAt = (index: number) => {
    return (el: Element | ComponentPublicInstance | null) => setOptionRef(el, index)
  }

  const isVisibleLanguageAnchor = (element: HTMLElement | null) => {
    if (!element) return false

    const rect = element.getBoundingClientRect()
    const styles = getComputedStyle(element)
    return (
      rect.width > 0
      && rect.height > 0
      && styles.display !== 'none'
      && styles.visibility !== 'hidden'
    )
  }

  const getActiveLanguageAnchor = () => {
    if (typeof window === 'undefined') return null

    const domAnchor = document.getElementById(buttonId)
    if (domAnchor instanceof HTMLElement && isVisibleLanguageAnchor(domAnchor)) {
      return domAnchor
    }

    const preferredAnchor = isDesktopLanguageLayout.value
      ? desktopLanguageTriggerRef.value
      : mobileLanguageTriggerRef.value
    const fallbackAnchor = preferredAnchor === desktopLanguageTriggerRef.value
      ? mobileLanguageTriggerRef.value
      : desktopLanguageTriggerRef.value

    if (isVisibleLanguageAnchor(preferredAnchor)) return preferredAnchor
    if (isVisibleLanguageAnchor(fallbackAnchor)) return fallbackAnchor
    return null
  }

  const updateLanguageDropdownPosition = () => {
    if (typeof window === 'undefined' || !isOpen.value) return

    const isDesktopLayout = isDesktopLanguageLayout.value
    if (!isDesktopLayout) {
      languageDropdownStyle.value = {
        '--language-dropdown-arrow-left': '50%',
      }
      return
    }

    const anchor = getActiveLanguageAnchor()
    const panel = languageDropdownSurfaceRef.value
    const viewportWidth = document.documentElement.clientWidth || window.innerWidth
    const viewportPadding = 12
    const gap = 12
    const panelRect = panel?.getBoundingClientRect()
    const panelWidth = panelRect?.width || Math.min(352, viewportWidth - viewportPadding * 2)
    const panelHeight = panelRect?.height || 0

    if (!anchor) {
      const fallbackLeft = Math.max(
        viewportPadding,
        viewportWidth - panelWidth - viewportPadding,
      )
      const fallbackTop = Number.parseFloat(
        getComputedStyle(document.documentElement)
          .getPropertyValue('--site-header-overlay-offset'),
      ) || 0

      languageDropdownStyle.value = {
        left: `${fallbackLeft}px`,
        top: `${fallbackTop + gap}px`,
        '--language-dropdown-arrow-left': `${Math.max(24, panelWidth - 24)}px`,
      }
      return
    }

    const anchorRect = anchor.getBoundingClientRect()
    const maxLeft = Math.max(viewportPadding, viewportWidth - panelWidth - viewportPadding)
    const left = Math.min(
      Math.max(anchorRect.left + anchorRect.width / 2 - panelWidth / 2, viewportPadding),
      maxLeft,
    )
    const maxTop = window.innerHeight - panelHeight - viewportPadding
    const top = Math.min(
      Math.max(anchorRect.bottom + gap, viewportPadding),
      Math.max(viewportPadding, maxTop),
    )
    const arrowLeft = Math.min(
      Math.max(anchorRect.left + anchorRect.width / 2 - left, 24),
      Math.max(24, panelWidth - 24),
    )

    languageDropdownStyle.value = {
      left: `${left}px`,
      top: `${top}px`,
      '--language-dropdown-arrow-left': `${arrowLeft}px`,
    }
  }

  const setInitialLanguageDropdownPosition = () => {
    if (typeof window === 'undefined' || !isDesktopLanguageLayout.value) return

    const anchor = getActiveLanguageAnchor()
    if (!anchor) return

    const viewportWidth = document.documentElement.clientWidth || window.innerWidth
    const viewportPadding = 12
    const gap = 12
    const panelWidth = Math.min(384, viewportWidth - viewportPadding * 2)
    const anchorRect = anchor.getBoundingClientRect()
    const maxLeft = Math.max(viewportPadding, viewportWidth - panelWidth - viewportPadding)
    const left = Math.min(
      Math.max(anchorRect.left + anchorRect.width / 2 - panelWidth / 2, viewportPadding),
      maxLeft,
    )
    const arrowLeft = Math.min(
      Math.max(anchorRect.left + anchorRect.width / 2 - left, 24),
      Math.max(24, panelWidth - 24),
    )

    languageDropdownStyle.value = {
      left: `${left}px`,
      top: `${Math.max(viewportPadding, anchorRect.bottom + gap)}px`,
      '--language-dropdown-arrow-left': `${arrowLeft}px`,
    }
  }

  const scheduleLanguageDropdownPosition = () => {
    if (typeof window === 'undefined') return

    if (languageDropdownPositionFrame !== null) {
      window.cancelAnimationFrame(languageDropdownPositionFrame)
    }

    languageDropdownPositionFrame = window.requestAnimationFrame(() => {
      languageDropdownPositionFrame = null
      updateLanguageDropdownPosition()
    })
  }

  const handleLanguageDropdownViewportChange = () => {
    scheduleLanguageDropdownPosition()
  }

  const toggleDropdown = () => {
    if (isOpen.value) {
      closeLanguage('user')
      return
    }

    isOpen.value = true
    setInitialLanguageDropdownPosition()
    overlayBackStack.open('language', closeLanguageState)
    nextTick(updateLanguageDropdownPosition)
  }

  const onButtonKeydown = (e: KeyboardEvent) => {
    if (e.key === 'Enter' || e.key === ' ') {
      e.preventDefault()
      toggleDropdown()
      if (isOpen.value) {
        nextTick(() => optionRefs.value[0]?.focus())
      }
    } else if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
      e.preventDefault()
      if (!isOpen.value) toggleDropdown()
      nextTick(() => {
        const refs = optionRefs.value.filter(Boolean)
        const index = e.key === 'ArrowUp' ? refs.length - 1 : 0
        refs[index]?.focus()
      })
    } else if (e.key === 'Escape') {
      closeLanguage('user')
      closeMegaNav()
      closeBreadcrumbSubNav()
    }
  }

  const onListKeydown = (e: KeyboardEvent) => {
    if (e.key === 'Escape') {
      e.preventDefault()
      closeLanguage('user')
      closeMegaNav()
      closeBreadcrumbSubNav()
      document.getElementById(buttonId)?.focus()
      return
    }

    const refs = optionRefs.value
    if (!Array.isArray(refs) || !refs.length) return
    const idx = refs.findIndex(el => el === document.activeElement)
    if (e.key === 'ArrowDown') {
      e.preventDefault()
      const nextIndex = idx >= 0 ? (idx + 1) % refs.length : 0
      refs[nextIndex]?.focus()
    } else if (e.key === 'ArrowUp') {
      e.preventDefault()
      const prevIndex = idx >= 0 ? (idx - 1 + refs.length) % refs.length : refs.length - 1
      refs[prevIndex]?.focus()
    } else if (e.key === 'Home') {
      e.preventDefault()
      refs[0]?.focus()
    } else if (e.key === 'End') {
      e.preventDefault()
      refs[refs.length - 1]?.focus()
    }
  }

  const switchLanguage = async (code: string) => {
    try {
      if (!code || !isLocaleCode(code) || code === locale.value) {
        closeLanguage('user')
        return
      }

      const overrideTargetPath = alternateLinksOverride.value?.find((entry: { code: string; path: string }) => entry.code === code)?.path
      const currentRoute = router.currentRoute.value
      const currentFullPath = currentRoute.fullPath || ''
      const fallbackTargetPath = switchLocalePath(code as any)
      // SEO alternate paths omit calculator and tracking state. Language-menu
      // navigation must preserve that state even when a page supplied an override.
      const targetPath = overrideTargetPath
        ? router.resolve({ path: overrideTargetPath, query: currentRoute.query, hash: currentRoute.hash }).fullPath
        : fallbackTargetPath

      // setLocale loads the target messages before changing the active locale.
      // Assigning locale first makes its same-locale guard skip that lazy load.
      await setLocale(code)
      if (targetPath && targetPath !== currentFullPath) {
        try {
          await router.push(targetPath)
        } catch {
          window.location.assign(targetPath)
        }
      }
    } finally {
      closeLanguage('navigate')
      closeMegaNav()
      closeBreadcrumbSubNav()
    }
  }

  const isLanguageInteractionTarget = (target: EventTarget | null) => {
    return (
      target instanceof Element
      && (
        Boolean(target.closest('[data-lang-wrapper]'))
        || Boolean(target.closest('#' + dropdownId))
      )
    )
  }

  const flagFilenameFromISO = (entry: LocaleOption | null | undefined) => {
    try {
      const iso = (entry && entry.iso) ? String(entry.iso) : ''
      const countryCode = (iso.split('-')[1] || '').toUpperCase()
      if (countryCode.length !== 2) return null
      const codepoints = [...countryCode]
        .map(character => 0x1F1E6 + (character.charCodeAt(0) - 65))
        .map(codepoint => codepoint.toString(16))
        .join('-')
      return `${codepoints}.svg`
    } catch {
      return null
    }
  }

  const flagSrc = (entry: LocaleOption | null | undefined) => {
    const file = flagFilenameFromISO(entry)
    if (!file) return ''
    return `/twemoji/svg/${file}`
  }

  const currentLocaleFlagSrc = computed(() => flagSrc(currentLocale.value))

  onBeforeUnmount(() => {
    cleanupLanguageDropdownPosition()
  })

  return {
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
  }
}
