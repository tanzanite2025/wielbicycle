export const WHEELSET_SELECTION_REQUEST_MESSAGE_TYPE = 'wheelset_selection_request' as const

export type WheelsetSelectionRequestMessageType = typeof WHEELSET_SELECTION_REQUEST_MESSAGE_TYPE

export type WheelsetSelectionAssistantSource =
  | 'guides/wheelset-buyers'
  | 'quick-buy/wheelset-selection-assistant'
  | 'chat'
  | string

export type WheelsetSelectionKnownSectionKey = 'hub' | 'rim' | 'spoke' | 'nipple'

export type WheelsetSelectionCompletionStatus = 'draft' | 'partial' | 'complete'

export type WheelsetSelectionRecommendedNextAction =
  | 'support_review'
  | 'quick_buy_direct_select'
  | 'product_match'
  | 'ai_recommendation'

export type WheelsetSelectionAnswerValue = string | number | boolean | string[] | Record<string, string> | null

export type WheelsetSelectionAnswers = Record<string, WheelsetSelectionAnswerValue>

export type WheelsetSelectionKnownSections = Partial<Record<WheelsetSelectionKnownSectionKey, boolean>>

export interface WheelsetSelectionProductQuery {
  category_slug: string
  keyword?: string
  spec_filters: Record<string, string[]>
}

export interface WheelsetSelectionPathEntry {
  node_key: string
  option_key: string
  label: string
  next_node_key: string
}

export interface WheelsetSelectionRequestMetadata {
  kind: WheelsetSelectionRequestMessageType
  version: 1
  source: WheelsetSelectionAssistantSource
  flow_slug?: string
  flow_version?: number
  completion_status: WheelsetSelectionCompletionStatus
  known_sections: WheelsetSelectionKnownSections
  answers: WheelsetSelectionAnswers
  answer_labels?: Record<string, string>
  selected_path?: WheelsetSelectionPathEntry[]
  product_query?: WheelsetSelectionProductQuery
  unknowns: string[]
  recommended_next_action: WheelsetSelectionRecommendedNextAction
}

export interface WheelsetSelectionRequestDraft {
  message: string
  message_type: WheelsetSelectionRequestMessageType
  metadata: WheelsetSelectionRequestMetadata
}
