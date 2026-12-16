import type {
  WheelsetSelectionAssistantSource,
  WheelsetSelectionProductQuery,
  WheelsetSelectionRequestDraft,
} from '~/types/wheelsetSelectionAssistant'
import { WHEELSET_SELECTION_REQUEST_MESSAGE_TYPE } from '~/types/wheelsetSelectionAssistant'

interface BicycleModelWheelsetSelectionPayloadInput {
  source: WheelsetSelectionAssistantSource
  modelLabel: string
  rearWheelSize: string
  rearAxleStandards: string[]
  frontWheelSize: string
  frontAxleStandards: string[]
  productQuery: WheelsetSelectionProductQuery
}

export const buildBicycleModelWheelsetSelectionRequestDraft = (
  input: BicycleModelWheelsetSelectionPayloadInput,
): WheelsetSelectionRequestDraft => {
  const answers = {
    bike_model: input.modelLabel,
    rear_wheel_size: input.rearWheelSize,
    rear_axle_standards: input.rearAxleStandards,
    front_wheel_size: input.frontWheelSize,
    front_axle_standards: input.frontAxleStandards,
  }
  const answerLabels = {
    bike_model: input.modelLabel,
    rear_wheel_size: input.rearWheelSize,
    rear_axle_standards: input.rearAxleStandards.join(', '),
    front_wheel_size: input.frontWheelSize,
    front_axle_standards: input.frontAxleStandards.join(', '),
  }
  const message = [
    'Wheelset fit request',
    `Bike model: ${input.modelLabel}`,
    `Rear wheel size: ${input.rearWheelSize}`,
    `Rear axle standards: ${input.rearAxleStandards.join(', ')}`,
    `Front wheel size: ${input.frontWheelSize}`,
    `Front axle standards: ${input.frontAxleStandards.join(', ')}`,
  ].join('\n')

  return {
    message,
    message_type: WHEELSET_SELECTION_REQUEST_MESSAGE_TYPE,
    metadata: {
      kind: WHEELSET_SELECTION_REQUEST_MESSAGE_TYPE,
      version: 1,
      source: input.source,
      completion_status: 'complete',
      known_sections: {},
      answers,
      answer_labels: answerLabels,
      selected_path: [],
      product_query: input.productQuery,
      unknowns: [],
      recommended_next_action: 'support_review',
    },
  }
}
