export interface ShippingSupportContent {
  overview: string
  delivery_issues: string
  updated_at: string
}

export interface ShippingSupportContentResponse {
  content: ShippingSupportContent
  locale: string
  requested_locale: string
  fallback: boolean
  tabs?: Record<'overview' | 'delivery_issues', { locale: string; fallback: boolean }>
}
