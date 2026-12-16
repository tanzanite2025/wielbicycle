import { carbonRimSystemCategorySlug } from './carbonRimRequiredSystemCategorySelection'
import { carbonSpokesSystemCategorySlug } from './carbonSpokesRequiredSystemCategorySelection'

export const isProtectedSystemProductCategory = (slug: string): boolean => (
  [
    'wheelset',
    'wheel-components',
    'tire',
    'spokes',
    'spoke-nipples',
    carbonSpokesSystemCategorySlug,
    'hub',
    carbonRimSystemCategorySlug,
  ].includes(slug)
)
