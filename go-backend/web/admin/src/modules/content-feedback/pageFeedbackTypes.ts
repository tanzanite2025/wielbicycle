import { translateAdmin, type AdminLocale } from '@/i18n'
import type {
  PageFeedbackItem,
  PageFeedbackPagination,
  PageFeedbackRiskLevel,
  PageFeedbackStatus,
  PageFeedbackStatusFilter,
} from '@/api/pageFeedback'

export const pageFeedbackStatuses: readonly PageFeedbackStatus[] = ['pending', 'approved', 'rejected', 'hidden']

export interface PageFeedbackFiltersState {
  status: PageFeedbackStatusFilter
  pagePath: string
  threadKey: string
  search: string
}

export const createDefaultPageFeedbackFilters = (): PageFeedbackFiltersState => ({
  status: 'pending',
  pagePath: '',
  threadKey: '',
  search: '',
})

export const displayPageFeedbackTitle = (item: Pick<PageFeedbackItem, 'page_title' | 'page_path' | 'thread_key'>): string => (
  item.page_title || item.page_path || item.thread_key || translateAdmin('pageFeedback.unknownPage')
)

export const displayPageFeedbackPath = (item: Pick<PageFeedbackItem, 'page_path' | 'thread_key'>): string => {
  if (item.page_path) return item.page_path
  return item.thread_key
    ? translateAdmin('pageFeedback.threadReference', { key: item.thread_key })
    : translateAdmin('pageFeedback.unknownPage')
}

export const displaySourceHashPreview = (value?: string | null): string => {
  const normalized = value?.trim()
  return normalized ? `#${normalized}` : translateAdmin('pageFeedback.sourceNotRecorded')
}

export const formatPageFeedbackDate = (value: string | null | undefined, locale: AdminLocale): string => {
  if (!value) return '-'
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? '-' : date.toLocaleString(locale)
}

export const pageFeedbackStatusLabel = (value: PageFeedbackStatusFilter): string =>
  translateAdmin(`pageFeedback.status.${value}`, {}, value)

export const pageFeedbackStatusBadgeVariant = (
  value: PageFeedbackStatus,
): 'default' | 'secondary' | 'destructive' | 'outline' => {
  if (value === 'approved') return 'default'
  if (value === 'rejected') return 'destructive'
  if (value === 'hidden') return 'outline'
  return 'secondary'
}

export const pageFeedbackRiskLabel = (value: PageFeedbackRiskLevel): string =>
  translateAdmin(`pageFeedback.risk.level.${value}`, {}, value)

export const pageFeedbackRiskTone = (
  value: PageFeedbackRiskLevel,
): 'green' | 'amber' | 'coral' => {
  if (value === 'critical') return 'coral'
  if (value === 'warning') return 'amber'
  return 'green'
}

export type {
  PageFeedbackItem,
  PageFeedbackPagination,
  PageFeedbackRiskLevel,
  PageFeedbackStatus,
  PageFeedbackStatusFilter,
}
