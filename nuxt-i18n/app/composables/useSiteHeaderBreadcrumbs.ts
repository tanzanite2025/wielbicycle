import { computed, type ComputedRef, type Ref } from 'vue'
import { useI18n, useLocalePath, useRoute, useRouter } from '#imports'
import type { ProductCategory } from '~/composables/useProductCategories'
import {
  groupBreadcrumbRoutePathsAtLevel,
  normalizeBreadcrumbRouteSegments,
  resolveBreadcrumbSubNavigationOwner,
  resolveBreadcrumbSiblingTarget,
} from '~/utils/breadcrumbRouteNavigation'
import {
  getPageSubNavigationBreadcrumbMatch,
  pageSubNavigationChildPath,
  pageSubNavigationEntries,
  type PageSubNavigationEntry,
  type PageSubNavigationTab,
} from '~/utils/pageSubNavigation'
import {
  normalizePrimaryMegaNavPath,
  type PrimaryMegaNavCard,
  type PrimaryMegaNavSection,
} from '~/utils/primaryMegaNav'

export interface BreadcrumbItem {
  id: string
  label: string
  to?: string
  subNavigation?: BreadcrumbSubNavigation
}

interface BreadcrumbSubNavigationItem {
  id: string
  label: string
  to: string
  active: boolean
}

interface BreadcrumbSubNavigation {
  ariaLabel: string
  tabs: BreadcrumbSubNavigationItem[]
}

interface SiteHeaderBreadcrumbsOptions {
  primaryNavigationSections: ComputedRef<PrimaryMegaNavSection[]>
  pageNavigationMessagesVersion: Ref<number>
  productCategories: ComputedRef<ProductCategory[]>
  getLocaleCodes: () => string[]
  translateNavigationLabel: (key: string | undefined, fallback: string) => string
}

export function useSiteHeaderBreadcrumbs({
  primaryNavigationSections,
  pageNavigationMessagesVersion,
  productCategories,
  getLocaleCodes,
  translateNavigationLabel,
}: SiteHeaderBreadcrumbsOptions) {
  const { t } = useI18n() as any
  const localePath = useLocalePath()
  const route = useRoute()
  const router = useRouter()
  const getAllLocaleCodes = getLocaleCodes
  const headerPrimaryMegaNavSections = primaryNavigationSections
  const breadcrumbProductCategories = productCategories
  const translateNavigationLabelWhenAvailable = translateNavigationLabel
  const normalizeNavPath = (path: string) => normalizePrimaryMegaNavPath(path, getAllLocaleCodes())

  const routePathFromTo = (to: string) => {
    return to.split(/[?#]/)[0] || '/'
  }

  const cardDisplayLabel = (card: PrimaryMegaNavCard) => {
    return translateNavigationLabelWhenAvailable(card.labelKey, card.labelFallback)
  }

  const localizedNavTarget = (to: string) => {
    if (/^https?:\/\//i.test(to)) return to

    const hashIndex = to.indexOf('#')
    const withoutHash = hashIndex >= 0 ? to.slice(0, hashIndex) : to
    const hash = hashIndex >= 0 ? to.slice(hashIndex) : ''
    const queryIndex = withoutHash.indexOf('?')
    const path = queryIndex >= 0 ? withoutHash.slice(0, queryIndex) : withoutHash
    const query = queryIndex >= 0 ? withoutHash.slice(queryIndex) : ''

    return `${localePath(path || '/')}${query}${hash}`
  }

  const createBreadcrumbSubNavigation = (
    ariaLabel: string,
    tabs: Array<{ id: string; label: string; to: string; active?: boolean }>
  ): BreadcrumbSubNavigation | undefined => {
    if (tabs.length < 2) return undefined

    return {
      ariaLabel,
      tabs: tabs.map(tab => ({
        id: tab.id,
        label: tab.label,
        to: localizedNavTarget(tab.to),
        active: Boolean(tab.active),
      })),
    }
  }

  type BreadcrumbRouteRecord = ReturnType<typeof router.getRoutes>[number]
  type BreadcrumbLabelDefinition = { labelKey?: string; fallback: string }

  interface BreadcrumbRouteCandidate {
    path: string
    segments: string[]
    depth: number
    dynamicSegmentCount: number
    order: number
    routeRecord?: BreadcrumbRouteRecord
  }

  interface BreadcrumbRouteFamily {
    id: string
    label: string
    to: string
    rootPath: string
    depth: number
    order: number
  }

  interface BreadcrumbRouteLevelGroup {
    id: string
    segment: string
    path: string
    target: string
    depth: number
    order: number
  }

  const breadcrumbLabelDefinitions: Record<string, BreadcrumbLabelDefinition> = {
    '/resources': { labelKey: 'footer.menus.resources', fallback: 'Resources' },
    '/resources/blog': { labelKey: 'breadcrumbs.blog', fallback: 'Blog' },
    '/company': { labelKey: 'footer.menus.company', fallback: 'Company' },
    '/guides': { labelKey: 'breadcrumbs.guides', fallback: 'Guides' },
    '/tools': { labelKey: 'toolsNavigation.label', fallback: 'Tools' },
    '/resources/membershipandpoints': { labelKey: 'company.nav.membershipPoints', fallback: 'Membership & Points' },
    '/resources/picture-warehouse': { labelKey: 'company.nav.pictureWarehouse', fallback: 'Picture Warehouse' },
    '/policies': { labelKey: 'footer.menus.policies', fallback: 'Policies' },
    '/policies/cookie': { fallback: 'Cookie Policy' },
    '/policies/privacy': { fallback: 'Privacy Policy' },
    '/policies/terms': { fallback: 'Terms of Service' },
    '/shop': { labelKey: 'products.nav.shop', fallback: 'Shop' },
    '/tools/spoke-length-calculator': { labelKey: 'toolsNavigation.spokeLengthCalculatorLabel', fallback: 'Spoke length calculator' },
    '/tools/dynamic-tire-pressure-calculator': { labelKey: 'toolsNavigation.dynamicTirePressureCalculatorLabel', fallback: 'Dynamic tire pressure calculator' },
    '/support': { labelKey: 'footer.menus.support', fallback: 'Support' },
    '/support/refund-cancellation': { labelKey: 'support.nav.refundCancellation', fallback: 'Refunds, returns and cancellations' },
    '/technology': { labelKey: 'footer.menus.technology', fallback: 'Technology' },
  }

  const excludedBreadcrumbRootSegments = new Set(['checkout', 'faq'])
  const excludedBreadcrumbExactPaths = new Set([
    '/policies',
    '/sitemap.xml',
  ])
  const technicalBreadcrumbRootSegments = new Set([
    '__nuxt_error',
    '__sitemap__',
    '__site-config__',
    '_internal',
    '_nuxt',
  ])

  const normalizedLocaleCodesForBreadcrumbNavigation = computed(() => (
    new Set(getAllLocaleCodes().map(code => String(code).toLowerCase()))
  ))

  const isBreadcrumbLocaleSegment = (segment: string) => {
    return normalizedLocaleCodesForBreadcrumbNavigation.value.has(segment.toLowerCase())
  }

  const normalizeBreadcrumbPath = (path: string) => {
    const normalized = normalizeNavPath(path)
    const segments = normalized.split('/').filter(Boolean)

    while (segments[0] && isBreadcrumbLocaleSegment(segments[0])) {
      segments.shift()
    }

    return segments.length ? `/${segments.join('/')}` : '/'
  }

  const getBreadcrumbPathSegments = (path: string) => {
    return normalizeBreadcrumbPath(path).split('/').filter(Boolean)
  }

  const isDynamicBreadcrumbSegment = (segment: string) => {
    return (
      segment.startsWith(':') ||
      segment.startsWith('*') ||
      segment.includes('[') ||
      /^:.+\(.+\)$/.test(segment)
    )
  }

  const isLocaleBreadcrumbRoute = (path: string) => {
    const firstSegment = path.split('/').filter(Boolean)[0] || ''
    return firstSegment ? isBreadcrumbLocaleSegment(firstSegment) : false
  }

  const isBreadcrumbExcludedPath = (path: string) => {
    const normalizedPath = normalizeBreadcrumbPath(path)
    const segments = normalizedPath.split('/').filter(Boolean)
    const rootSegment = segments[0] || ''

    return (
      !rootSegment ||
      excludedBreadcrumbExactPaths.has(normalizedPath) ||
      excludedBreadcrumbRootSegments.has(rootSegment) ||
      technicalBreadcrumbRootSegments.has(rootSegment) ||
      rootSegment.startsWith('_') ||
      rootSegment.endsWith('.xml')
    )
  }

  const fallbackBreadcrumbRouteFamilyLabel = (segment: string) => {
    let decodedSegment = segment
    try {
      decodedSegment = decodeURIComponent(segment)
    } catch {}

    return decodedSegment
      .replace(/[_-]+/g, ' ')
      .split(' ')
      .filter(Boolean)
      .map(part => part.charAt(0).toUpperCase() + part.slice(1))
      .join(' ')
  }

  const resolveBreadcrumbLabelDefinition = (definition: BreadcrumbLabelDefinition) => {
    return translateNavigationLabelWhenAvailable(definition.labelKey, definition.fallback)
  }

  const getBreadcrumbMetaLabel = (meta: Record<string, unknown> | undefined) => {
    if (!meta) return ''

    const labelKey =
      meta.breadcrumbLabelKey ||
      meta.navLabelKey ||
      meta.footerLabelKey
    const labelFallback =
      meta.breadcrumbLabelFallback ||
      meta.navLabelFallback ||
      meta.footerLabelFallback

    if (typeof labelKey === 'string') {
      return translateNavigationLabelWhenAvailable(
        labelKey,
        typeof labelFallback === 'string' ? labelFallback.trim() : '',
      )
    }

    const rawLabel =
      meta.breadcrumb ||
      meta.breadcrumbLabel ||
      meta.navLabel ||
      meta.label ||
      meta.title

    if (typeof rawLabel === 'string') return rawLabel.trim()
    if (rawLabel && typeof rawLabel === 'object') {
      const labels = rawLabel as Record<string, unknown>
      const english = labels.en || labels['en-US'] || labels.default
      if (typeof english === 'string') return english.trim()
    }

    return ''
  }

  const allBreadcrumbRouteCandidatesForCurrentNavigation = computed<BreadcrumbRouteCandidate[]>(() => {
    // Reuse the normalized catalog throughout a breadcrumb render. Refresh on
    // navigation so routes added before a transition are included as well.
    route.path
    const candidates: BreadcrumbRouteCandidate[] = []
    const seen = new Set<string>()
    const routeRecords = router.getRoutes()

    routeRecords.forEach((routeRecord, order) => {
      const rawPath = routeRecord.path || '/'
      const path = normalizeBreadcrumbPath(rawPath)
      const segments = path.split('/').filter(Boolean)
      const dynamic = segments.some(segment => isDynamicBreadcrumbSegment(segment))

      if (
        isLocaleBreadcrumbRoute(rawPath) ||
        !routeRecord.name ||
        routeRecord.redirect ||
        isBreadcrumbExcludedPath(path)
      ) {
        return
      }

      const key = `${path}:${dynamic ? 'dynamic' : 'static'}`
      if (seen.has(key)) return
      seen.add(key)

      candidates.push({
        path,
        segments,
        depth: segments.length,
        dynamicSegmentCount: segments.filter(segment => isDynamicBreadcrumbSegment(segment)).length,
        order,
        routeRecord,
      })
    })

    // Nuxt registers virtual page tabs through constrained dynamic routes.
    // Add their concrete destinations to the same path tree so every breadcrumb
    // depth can discover real siblings instead of depending on a special menu.
    pageSubNavigationEntries.forEach((entry, entryIndex) => {
      entry.tabs.forEach((tab, tabIndex) => {
        const rawPath = tab.to || pageSubNavigationChildPath(entry.path, tab.id)
        const path = normalizeBreadcrumbPath(rawPath)
        const segments = normalizeBreadcrumbRouteSegments(path, getAllLocaleCodes())
        const key = `${path}:static`

        if (seen.has(key) || isBreadcrumbExcludedPath(path)) return
        seen.add(key)
        candidates.push({
          path,
          segments,
          depth: segments.length,
          dynamicSegmentCount: 0,
          order: routeRecords.length + entryIndex * 1000 + tabIndex,
        })
      })
    })

    return candidates
  })

  const staticBreadcrumbRouteCandidatesForCurrentNavigation = computed(() => (
    allBreadcrumbRouteCandidatesForCurrentNavigation.value.filter(candidate => candidate.dynamicSegmentCount === 0)
  ))

  const getBreadcrumbRouteCandidates = (includeDynamic = false): BreadcrumbRouteCandidate[] => (
    includeDynamic
      ? allBreadcrumbRouteCandidatesForCurrentNavigation.value
      : staticBreadcrumbRouteCandidatesForCurrentNavigation.value
  )

  const staticBreadcrumbRouteCandidates = () => getBreadcrumbRouteCandidates(false)

  const getPrimaryMegaNavCardPath = (card: PrimaryMegaNavCard) => {
    return normalizeBreadcrumbPath(routePathFromTo(card.to))
  }

  const primaryMegaNavCardsInDisplayOrder = () => {
    return headerPrimaryMegaNavSections.value.flatMap(section => section.cards)
  }

  const primaryRootSortOrder = () => {
    const order = new Map<string, number>()
    let index = 0

    for (const card of primaryMegaNavCardsInDisplayOrder()) {
      const rootSegment = getBreadcrumbPathSegments(card.to)[0] || ''
      if (rootSegment && !order.has(rootSegment)) order.set(rootSegment, index++)
    }

    for (const section of headerPrimaryMegaNavSections.value) {
      for (const prefix of section.routePrefixes) {
        const rootSegment = getBreadcrumbPathSegments(prefix)[0] || ''
        if (rootSegment && !order.has(rootSegment)) order.set(rootSegment, index++)
      }
    }

    return order
  }

  const getPrimaryCardOrderForPath = (path: string) => {
    const normalizedPath = normalizeBreadcrumbPath(path)
    const index = primaryMegaNavCardsInDisplayOrder()
      .findIndex(card => getPrimaryMegaNavCardPath(card) === normalizedPath)

    return index >= 0 ? index : Number.MAX_SAFE_INTEGER
  }

  const getPrimaryMegaNavCardForPath = (path: string) => {
    const normalizedPath = normalizeBreadcrumbPath(path)

    return primaryMegaNavCardsInDisplayOrder()
      .find(card => getPrimaryMegaNavCardPath(card) === normalizedPath) || null
  }

  const routePatternMatchesBreadcrumbPath = (patternPath: string, targetPath: string) => {
    const patternSegments = getBreadcrumbPathSegments(patternPath)
    const targetSegments = getBreadcrumbPathSegments(targetPath)

    if (patternSegments.length !== targetSegments.length) return false

    return patternSegments.every((segment, index) => (
      isDynamicBreadcrumbSegment(segment) || segment === targetSegments[index]
    ))
  }

  const findBreadcrumbRouteCandidateForPath = (
    path: string,
    includeDynamic = true
  ) => {
    const normalizedPath = normalizeBreadcrumbPath(path)

    return getBreadcrumbRouteCandidates(includeDynamic)
      .filter(candidate => routePatternMatchesBreadcrumbPath(candidate.path, normalizedPath))
      .sort((left, right) => {
        if (left.path === normalizedPath && right.path !== normalizedPath) return -1
        if (right.path === normalizedPath && left.path !== normalizedPath) return 1
        if (left.dynamicSegmentCount !== right.dynamicSegmentCount) {
          return left.dynamicSegmentCount - right.dynamicSegmentCount
        }
        if (left.depth !== right.depth) return right.depth - left.depth
        return left.order - right.order
      })[0] || null
  }

  const getStaticBreadcrumbRouteCandidateForPath = (path: string) => {
    const normalizedPath = normalizeBreadcrumbPath(path)
    return staticBreadcrumbRouteCandidates().find(candidate => candidate.path === normalizedPath) || null
  }

  const getBreadcrumbKnownLabel = (path: string) => {
    const definition = breadcrumbLabelDefinitions[normalizeBreadcrumbPath(path)]
    return definition ? resolveBreadcrumbLabelDefinition(definition) : ''
  }

  const getBreadcrumbProductCategoryLabel = (path: string) => {
    const normalizedPath = normalizeBreadcrumbPath(path)
    if (!normalizedPath.startsWith('/shop/')) return ''

    return breadcrumbProductCategories.value.find(category => (
      normalizeBreadcrumbPath(category.routePath) === normalizedPath
    ))?.name || ''
  }

  const getBreadcrumbRouteFamilyLabel = (segment: string) => {
    const path = `/${segment}`
    const routeCandidate = getStaticBreadcrumbRouteCandidateForPath(path)
    const routeMetaLabel = getBreadcrumbMetaLabel(
      routeCandidate?.routeRecord?.meta as Record<string, unknown> | undefined
    )

    return (
      getBreadcrumbKnownLabel(path) ||
      routeMetaLabel ||
      fallbackBreadcrumbRouteFamilyLabel(segment)
    )
  }

  const getBreadcrumbRouteLabel = (path: string, segment: string) => {
    const normalizedPath = normalizeBreadcrumbPath(path)
    const productCategoryLabel = getBreadcrumbProductCategoryLabel(normalizedPath)
    if (productCategoryLabel) return productCategoryLabel

    const matchingPageTab = getBreadcrumbPageSubNavigationTab(normalizedPath)
    if (matchingPageTab) return pageSubNavigationTabLabel(matchingPageTab.tab)

    const matchingCard = getPrimaryMegaNavCardForPath(normalizedPath)
    if (matchingCard) return cardDisplayLabel(matchingCard)

    const routeCandidate = findBreadcrumbRouteCandidateForPath(normalizedPath)
    const routeMetaLabel = getBreadcrumbMetaLabel(routeCandidate?.routeRecord?.meta as Record<string, unknown> | undefined)
    if (routeMetaLabel) return routeMetaLabel

    if (normalizeBreadcrumbPath(route.path || '/') === normalizedPath) {
      const currentRouteMetaLabel = getBreadcrumbMetaLabel(route.meta as Record<string, unknown> | undefined)
      if (currentRouteMetaLabel) return currentRouteMetaLabel
    }

    return getBreadcrumbKnownLabel(normalizedPath) || fallbackBreadcrumbRouteFamilyLabel(segment)
  }

  const sortBreadcrumbRouteCandidates = (
    left: BreadcrumbRouteCandidate,
    right: BreadcrumbRouteCandidate
  ) => {
    const leftCardOrder = getPrimaryCardOrderForPath(left.path)
    const rightCardOrder = getPrimaryCardOrderForPath(right.path)

    if (leftCardOrder !== rightCardOrder) return leftCardOrder - rightCardOrder
    if (left.depth !== right.depth) return left.depth - right.depth
    if (left.order !== right.order) return left.order - right.order
    return left.path.localeCompare(right.path)
  }

  const getPreferredBreadcrumbLevelCandidate = (
    groupPath: string,
    candidates: BreadcrumbRouteCandidate[]
  ) => {
    const exactCandidate = candidates.find(candidate => candidate.path === groupPath)
    if (exactCandidate && !excludedBreadcrumbExactPaths.has(groupPath)) return exactCandidate

    const primaryCardCandidate = primaryMegaNavCardsInDisplayOrder()
      .map(card => getPrimaryMegaNavCardPath(card))
      .map(cardPath => candidates.find(candidate => candidate.path === cardPath))
      .find((candidate): candidate is BreadcrumbRouteCandidate => Boolean(candidate))

    if (primaryCardCandidate) return primaryCardCandidate

    return [...candidates].sort(sortBreadcrumbRouteCandidates)[0] || null
  }

  const getBreadcrumbRouteLevelGroups = (
    parentSegments: string[],
    depth: number
  ): BreadcrumbRouteLevelGroup[] => {
    const candidates = staticBreadcrumbRouteCandidates()

    return groupBreadcrumbRoutePathsAtLevel(
      parentSegments,
      depth,
      candidates.map(candidate => candidate.path),
      getAllLocaleCodes(),
    )
      .map((group) => {
        const candidatePaths = new Set(group.candidatePaths)
        const groupCandidates = candidates.filter(candidate => candidatePaths.has(candidate.path))
        const preferred = getPreferredBreadcrumbLevelCandidate(group.path, groupCandidates)
        if (!preferred) return null

        return {
          id: group.path,
          segment: group.segment,
          path: group.path,
          target: preferred.path,
          depth,
          order: preferred.order,
        }
      })
      .filter((group): group is BreadcrumbRouteLevelGroup => Boolean(group))
      .sort((left, right) => {
        const leftCardOrder = getPrimaryCardOrderForPath(left.target)
        const rightCardOrder = getPrimaryCardOrderForPath(right.target)

        if (leftCardOrder !== rightCardOrder) return leftCardOrder - rightCardOrder
        if (left.order !== right.order) return left.order - right.order
        return left.path.localeCompare(right.path)
      })
  }

  const getBreadcrumbRouteFamilies = (): BreadcrumbRouteFamily[] => {
    const rootOrder = primaryRootSortOrder()

    return getBreadcrumbRouteLevelGroups([], 1)
      .map(group => ({
        id: group.segment,
        label: getBreadcrumbRouteFamilyLabel(group.segment),
        to: group.target,
        rootPath: group.path,
        depth: group.depth,
        order: rootOrder.get(group.segment) ?? Number.MAX_SAFE_INTEGER,
      }))
      .sort((left, right) => {
        if (left.order !== right.order) return left.order - right.order
        if (left.depth !== right.depth) return left.depth - right.depth
        return left.label.localeCompare(right.label)
      })
  }

  const isSameOrNestedBreadcrumbPath = (currentPath: string, targetPath: string) => {
    const current = normalizeBreadcrumbPath(currentPath)
    const target = normalizeBreadcrumbPath(targetPath)

    return current === target || (current.startsWith(target) && current[target.length] === '/')
  }

  const getBreadcrumbSiblingTarget = (
    breadcrumbPath: string,
    siblingPath: string,
    fallbackPath: string,
  ) => {
    const routeTarget = resolveBreadcrumbSiblingTarget({
      currentPath: route.path || '/',
      breadcrumbPath,
      siblingPath,
      fallbackPath,
      routePatterns: getBreadcrumbRouteCandidates(true).map(candidate => candidate.path),
      localeCodes: getAllLocaleCodes(),
    })

    return localizedNavTarget(routeTarget)
  }

  const getRouteFamilyBreadcrumbSubNavigation = (
    currentRootPath: string
  ): BreadcrumbSubNavigation | undefined => {
    const normalizedRootPath = normalizeBreadcrumbPath(currentRootPath)
    const families = getBreadcrumbRouteFamilies()

    return createBreadcrumbSubNavigation(
      t('breadcrumbs.siteSections', 'Site sections') as string,
      families.map(family => ({
        id: family.id,
        label: family.label,
        to: getBreadcrumbSiblingTarget(normalizedRootPath, family.rootPath, family.to),
        active: isSameOrNestedBreadcrumbPath(normalizedRootPath, family.rootPath),
      }))
    )
  }

  const pageSubNavigationTabLabel = (tab: PageSubNavigationTab) => {
    if (tab.labelKey) {
      const fallback = tab.fallback || tab.label || fallbackBreadcrumbRouteFamilyLabel(tab.id)
      return translateNavigationLabelWhenAvailable(tab.labelKey, fallback)
    }
    return tab.label || tab.fallback || fallbackBreadcrumbRouteFamilyLabel(tab.id)
  }

  const getBreadcrumbPageSubNavigationTab = (
    targetPath: string
  ): { entry: PageSubNavigationEntry; tab: PageSubNavigationTab } | null => {
    const match = getPageSubNavigationBreadcrumbMatch(targetPath, getAllLocaleCodes())
    return match?.kind === 'tab' ? match : null
  }

  const getBreadcrumbPageSubNavigationMenuForExactCurrentRoute = (
    targetPath: string,
    match: NonNullable<ReturnType<typeof getPageSubNavigationBreadcrumbMatch>>,
  ): BreadcrumbSubNavigation | undefined => {
    const normalizedTargetPath = normalizeBreadcrumbPath(targetPath)
    const currentPath = normalizeBreadcrumbPath(route.path || '/')

    const { entry } = match
    const tabs = entry.tabs
      .filter(tab => tab.visibleInNavigation !== false)
      .map(tab => {
        const tabPath = tab.to || pageSubNavigationChildPath(entry.path, tab.id)

        return {
          id: `${entry.path}:${tab.id}`,
          label: pageSubNavigationTabLabel(tab),
          to: getBreadcrumbSiblingTarget(normalizedTargetPath, tabPath, tabPath),
          active: match.kind === 'tab' && isSameOrNestedBreadcrumbPath(currentPath, tabPath),
        }
      })

    return createBreadcrumbSubNavigation(
      t('breadcrumbs.pageSections', 'Page sections') as string,
      tabs
    )
  }

  const getBreadcrumbSiblingSubNavigation = (
    targetPath: string
  ): BreadcrumbSubNavigation | undefined => {
    const normalizedTargetPath = normalizeBreadcrumbPath(targetPath)
    const targetSegments = getBreadcrumbPathSegments(normalizedTargetPath)
    const targetDepth = targetSegments.length
    const currentPath = normalizeBreadcrumbPath(route.path || '/')

    if (targetDepth === 0) return undefined
    const pageMatch = getPageSubNavigationBreadcrumbMatch(normalizedTargetPath, getAllLocaleCodes())
    if (targetDepth === 1) return getRouteFamilyBreadcrumbSubNavigation(normalizedTargetPath)

    const parentSegments = targetSegments.slice(0, -1)
    const siblingGroups = getBreadcrumbRouteLevelGroups(parentSegments, targetDepth)
    const navigationOwner = resolveBreadcrumbSubNavigationOwner({
      breadcrumbPath: normalizedTargetPath,
      currentRoutePath: currentPath,
      siblingPaths: siblingGroups.map(group => group.path),
      hasPageSubNavigation: Boolean(pageMatch),
      localeCodes: getAllLocaleCodes(),
    })

    // Same-depth route peers always own this crumb's dropdown. Page tabs are
    // included in the route tree above, so they follow the same rule as every
    // other level and work for both direct English and prefixed locales.
    if (navigationOwner === 'same-level-route-siblings') {
      const tabs = siblingGroups.map(group => ({
        id: group.id,
        label: getBreadcrumbRouteLabel(group.path, group.segment),
        to: getBreadcrumbSiblingTarget(normalizedTargetPath, group.path, group.target),
        active: isSameOrNestedBreadcrumbPath(currentPath, group.path),
      }))

      return createBreadcrumbSubNavigation(
        t('breadcrumbs.pageSections', 'Page sections') as string,
        tabs
      )
    }

    // Retain child-page navigation only when the route tree has no same-level
    // peers. This keeps standalone tabbed pages navigable without displacing
    // sibling routes such as Tire Guides and Wheelset Guide.
    if (navigationOwner === 'page-sub-navigation' && pageMatch) {
      return getBreadcrumbPageSubNavigationMenuForExactCurrentRoute(normalizedTargetPath, pageMatch)
    }

    return undefined
  }

  const breadcrumbs = computed<BreadcrumbItem[]>(() => {
    pageNavigationMessagesVersion.value

    const items: BreadcrumbItem[] = [{
      id: 'home',
      label: t('breadcrumbs.home', 'Home') as string,
      to: localePath('/'),
    }]

    const currentPath = normalizeBreadcrumbPath(route.path || '/')
    const segments = getBreadcrumbPathSegments(currentPath)
    if (!segments.length) return items

    const pageSubNavigationMatch = getPageSubNavigationBreadcrumbMatch(
      currentPath,
      getAllLocaleCodes(),
    )
    const pageSubNavigationPath = pageSubNavigationMatch
      ? normalizeBreadcrumbPath(pageSubNavigationMatch.entry.path)
      : ''
    const supportPath = '/support'

    if (pageSubNavigationPath === '/support/warranty' && pageSubNavigationMatch) {
      const activeWarrantyTab = pageSubNavigationMatch.kind === 'tab'
        ? pageSubNavigationMatch.tab
        : pageSubNavigationMatch.entry.tabs.find(tab => tab.id === 'warranty')
          || pageSubNavigationMatch.entry.tabs[0]

      if (activeWarrantyTab) {
        const warrantyTabPath = activeWarrantyTab.to
          || pageSubNavigationChildPath('/support/warranty', activeWarrantyTab.id)
        let warrantyTabsNavigation = getBreadcrumbSiblingSubNavigation(warrantyTabPath)

        if (warrantyTabsNavigation && pageSubNavigationMatch.kind === 'canonical') {
          warrantyTabsNavigation = {
            ...warrantyTabsNavigation,
            tabs: warrantyTabsNavigation.tabs.map(tab => ({
              ...tab,
              active: normalizeBreadcrumbPath(tab.to) === normalizeBreadcrumbPath(warrantyTabPath),
            })),
          }
        }

        items.push({
          id: `route:${supportPath}`,
          label: getBreadcrumbRouteFamilyLabel('support'),
          subNavigation: getBreadcrumbSiblingSubNavigation(supportPath),
        })
        items.push({
          id: `route:${warrantyTabPath}`,
          label: pageSubNavigationTabLabel(activeWarrantyTab),
          subNavigation: warrantyTabsNavigation,
        })
        return items
      }
    }

    segments.forEach((segment, index) => {
      const path = `/${segments.slice(0, index + 1).join('/')}`
      const subNavigation = getBreadcrumbSiblingSubNavigation(path)

      items.push({
        id: `route:${path}`,
        label: index === 0
          ? getBreadcrumbRouteFamilyLabel(segment)
          : getBreadcrumbRouteLabel(path, segment),
        subNavigation,
      })
    })

    return items
  })

  const isStorefrontProductDetailBreadcrumbRoute = computed(() => {
    const segments = getBreadcrumbPathSegments(route.path || '/')
    if (segments[0] === 'products') {
      return segments.length === 2
    }
    return false
  })

  const lastExpandableBreadcrumbId = computed(() => {
    for (let index = breadcrumbs.value.length - 1; index >= 0; index--) {
      const crumb = breadcrumbs.value[index]
      if (crumb?.subNavigation?.tabs.length) return crumb.id
    }

    return ''
  })


  return {
    breadcrumbs,
    isStorefrontProductDetailBreadcrumbRoute,
    lastExpandableBreadcrumbId,
    normalizeBreadcrumbPath,
  }
}
