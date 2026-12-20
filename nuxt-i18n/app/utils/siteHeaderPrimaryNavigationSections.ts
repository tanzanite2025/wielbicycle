import type { FooterNavigationItem, FooterSection } from '~/utils/footerMenus'
import {
	primaryMegaNavSections,
	type PrimaryMegaNavCard,
	type PrimaryMegaNavCardSize,
	type PrimaryMegaNavId,
	type PrimaryMegaNavSection,
} from '~/utils/primaryMegaNav'

const primaryMegaNavCardPresentationByPathSegment: Readonly<Record<string, {
	id: string
	icon: string
	size: PrimaryMegaNavCardSize
	showChildrenInMegaMenu?: boolean
}>> = {
	'refund-cancellation': { id: 'refund-cancellation', icon: 'lucide:life-buoy', size: 'standard' },
	shipping: { id: 'shipping', icon: 'lucide:truck', size: 'standard' },
	warranty: {
		id: 'warranty-coverage',
		icon: 'lucide:shield-check',
		size: 'standard',
		showChildrenInMegaMenu: false,
	},
	'accidental-damage': { id: 'accidental-damage', icon: 'lucide:shield-alert', size: 'standard' },
	'submit-warranty': { id: 'submit-warranty', icon: 'lucide:clipboard-check', size: 'standard' },
	'warranty-check': { id: 'warranty-check', icon: 'lucide:badge-check', size: 'standard' },
	faqs: { id: 'faqs', icon: 'lucide:circle-help', size: 'wide' },
	payment: { id: 'payment', icon: 'lucide:credit-card', size: 'standard' },
}

const primaryMegaNavSectionOrder: readonly PrimaryMegaNavId[] = [
	'technology',
	'resources',
	'support',
	'company',
	'tools',
	'guides',
]

const createPrimaryMegaNavCardFromFooterLink = (
	footerLink: FooterNavigationItem,
	sectionId: PrimaryMegaNavId,
): PrimaryMegaNavCard | null => {
	if (!footerLink.to?.trim()) return null

	const path = footerLink.to.split(/[?#]/)[0] || '/'
	const pathSegment = path.split('/').filter(Boolean).at(-1) || sectionId
	const presentation = primaryMegaNavCardPresentationByPathSegment[pathSegment]
	const routePresentation = footerLink.primaryMegaNavCard

	return {
		id: routePresentation?.id || presentation?.id || `${sectionId}-${pathSegment}`,
		labelKey: footerLink.labelKey || '',
		labelFallback: footerLink.fallback || footerLink.to,
		...(routePresentation?.title ? { title: routePresentation.title } : {}),
		...(routePresentation?.discoverChildPages === false ? { discoverChildPages: false } : {}),
		...(routePresentation?.childLabelNamespace
			? { childLabelNamespace: routePresentation.childLabelNamespace }
			: {}),
		description: routePresentation?.description || '',
		...(footerLink.badgeKey ? { badgeKey: footerLink.badgeKey } : {}),
		...(footerLink.badgeFallback ? { badgeFallback: footerLink.badgeFallback } : {}),
		...(routePresentation?.showChildrenInMegaMenu === false || presentation?.showChildrenInMegaMenu === false
			? { showChildrenInMegaMenu: false }
			: {}),
		to: footerLink.to,
		icon: routePresentation?.icon || presentation?.icon || 'lucide:circle-help',
		size: routePresentation?.size || presentation?.size || 'standard',
		accent: routePresentation?.accent || 'emerald',
	}
}

const createPrimaryMegaNavSectionFromFooterSection = (
	footerSection: FooterSection,
): PrimaryMegaNavSection | null => {
	const sectionId = primaryMegaNavSectionOrder.find(id => id === footerSection.id)
	if (!sectionId) return null

	const sectionPresentation = primaryMegaNavSections.find(section => section.id === sectionId)
	if (!sectionPresentation) return null

	const routeLinks = footerSection.titleLinkTo
		? [{
				...footerSection.titleLink,
				to: footerSection.titleLinkTo,
				labelKey: footerSection.titleLink?.labelKey || footerSection.titleKey,
				fallback: footerSection.titleLink?.fallback || footerSection.fallback,
			}, ...footerSection.links]
		: footerSection.links
	const cards = routeLinks
		.map(link => createPrimaryMegaNavCardFromFooterLink(link, sectionId))
		.filter((card): card is PrimaryMegaNavCard => card !== null)

	return {
		...sectionPresentation,
		labelKey: footerSection.titleKey || sectionPresentation.labelKey,
		labelFallback: footerSection.fallback || sectionPresentation.labelFallback,
		routePrefixes: [`/${sectionId}`],
		cards,
	}
}

export const createSiteHeaderPrimaryNavigationSections = (
	footerSections: readonly FooterSection[],
): PrimaryMegaNavSection[] => {
	const productsSection = primaryMegaNavSections.find(section => section.id === 'products')
	if (!productsSection) return []

	const sectionsFromFooterRoutes = footerSections
		.map(createPrimaryMegaNavSectionFromFooterSection)
		.filter((section): section is PrimaryMegaNavSection => section !== null)
		.sort((left, right) => (
			primaryMegaNavSectionOrder.indexOf(left.id) - primaryMegaNavSectionOrder.indexOf(right.id)
		))

	return [productsSection, ...sectionsFromFooterRoutes]
}
