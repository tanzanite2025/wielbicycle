import type { OrderEvidenceItem, OrderEvidenceItemStatus, OrderEvidenceItemType, OrderEvidencePackageStatus } from '@/modules/order/orderEvidenceTypes'
import type { OrderStatusTone } from '@/modules/order/orderTypes'

type EvidenceTranslate = (key: string, params?: Record<string, string | number>, fallback?: string) => string

const translatedEvidenceLabel = (
  translate: EvidenceTranslate | undefined,
  key: string,
  fallback: string,
): string => translate ? translate(key, {}, fallback) : fallback

export const orderEvidencePackageStatusName = (status?: OrderEvidencePackageStatus | null, translate?: EvidenceTranslate): string => {
  switch (String(status || '').toLowerCase()) {
    case 'incomplete':
      return translatedEvidenceLabel(translate, 'orderEvidencePage.incomplete', '待补全')
    case 'ready':
      return translatedEvidenceLabel(translate, 'orderEvidencePage.ready', '可锁定')
    case 'locked':
      return translatedEvidenceLabel(translate, 'orderEvidencePage.locked', '已锁定')
    case 'superseded':
      return translatedEvidenceLabel(translate, 'orderEvidencePage.superseded', '已修订')
    case '':
      return translatedEvidenceLabel(translate, 'orderEvidencePage.table.packageMissing', '未生成')
    default:
      return String(status)
  }
}

export const orderEvidencePackageStatusTone = (status?: OrderEvidencePackageStatus | null): OrderStatusTone => {
  switch (String(status || '').toLowerCase()) {
    case 'ready':
      return 'green'
    case 'locked':
      return 'blue'
    case 'incomplete':
      return 'amber'
    case 'superseded':
      return 'gray'
    default:
      return 'coral'
  }
}

export const orderEvidenceItemTypeName = (type?: OrderEvidenceItemType | null, translate?: EvidenceTranslate): string => {
  switch (String(type || '').toLowerCase()) {
    case 'configuration_confirmation':
      return translatedEvidenceLabel(translate, 'orderEvidencePage.itemType.configurationConfirmation', '配置确认单')
    case 'product_identity':
      return translatedEvidenceLabel(translate, 'orderEvidencePage.itemType.productIdentity', '产品身份')
    case 'outbound_weight_packaging':
      return translatedEvidenceLabel(translate, 'orderEvidencePage.itemType.outboundWeightPackaging', '出库称重 / 包装')
    case 'signed_pod':
      return translatedEvidenceLabel(translate, 'orderEvidencePage.itemType.signedPod', '签收 / POD')
    case 'spoke_qc_tension':
      return translatedEvidenceLabel(translate, 'orderEvidencePage.itemType.spokeTension', '编轮张力表')
    default:
      return String(type || translatedEvidenceLabel(translate, 'orderEvidencePage.detail.evidenceItems', '证据项'))
  }
}

export const orderEvidenceItemStatusName = (status?: OrderEvidenceItemStatus | null, translate?: EvidenceTranslate): string => {
  switch (String(status || '').toLowerCase()) {
    case 'missing':
      return translatedEvidenceLabel(translate, 'orderEvidencePage.itemDialog.missing', '缺失')
    case 'draft':
      return translatedEvidenceLabel(translate, 'orderEvidencePage.itemDialog.draft', '草稿')
    case 'complete':
      return translatedEvidenceLabel(translate, 'orderEvidencePage.itemDialog.complete', '已完成')
    case 'waived':
      return translatedEvidenceLabel(translate, 'orderEvidencePage.itemDialog.waived', '已豁免')
    default:
      return String(status || translatedEvidenceLabel(translate, 'common.unknown', '未知'))
  }
}

export const orderEvidenceItemStatusTone = (status?: OrderEvidenceItemStatus | null): OrderStatusTone => {
  switch (String(status || '').toLowerCase()) {
    case 'complete':
      return 'green'
    case 'waived':
      return 'gray'
    case 'draft':
      return 'amber'
    default:
      return 'coral'
  }
}

export const orderEvidenceTrackingAssociationName = (status?: string | null, translate?: EvidenceTranslate): string => {
  switch (String(status || '').toLowerCase()) {
    case 'matched':
      return translatedEvidenceLabel(translate, 'orderEvidencePage.trackingAssociation.matched', '已匹配当前物流单')
    case 'mismatch':
      return translatedEvidenceLabel(translate, 'orderEvidencePage.trackingAssociation.mismatch', '与当前物流单不一致')
    case 'not_recorded':
      return translatedEvidenceLabel(translate, 'orderEvidencePage.trackingAssociation.notRecorded', '人工 POD 未填写物流单号')
    case 'shipment_unavailable':
      return translatedEvidenceLabel(translate, 'orderEvidencePage.trackingAssociation.shipmentUnavailable', '当前暂无物流单')
    default:
      return String(status || translatedEvidenceLabel(translate, 'orderEvidencePage.trackingAssociation.unlinked', '未关联'))
  }
}

export const orderEvidenceTrackingAssociationTone = (status?: string | null): OrderStatusTone => {
  switch (String(status || '').toLowerCase()) {
    case 'matched':
      return 'green'
    case 'mismatch':
      return 'coral'
    case 'not_recorded':
    case 'shipment_unavailable':
      return 'amber'
    default:
      return 'gray'
  }
}

export const orderEvidenceRequiredReasonName = (reason?: string | null, translate?: EvidenceTranslate): string => {
  switch (String(reason || '').toLowerCase()) {
    case 'base':
      return translatedEvidenceLabel(translate, 'orderEvidencePage.requirement.base', '基础证据')
    case 'high_value':
      return translatedEvidenceLabel(translate, 'orderEvidencePage.requirement.highValue', '高价策略')
    case 'spoke_tension_qc':
      return translatedEvidenceLabel(translate, 'orderEvidencePage.requirement.spokeTension', '张力表规则')
    default:
      return String(reason || translatedEvidenceLabel(translate, 'orderEvidencePage.requirement.default', '规则'))
  }
}

export const orderEvidenceItemIsReadOnly = (item?: OrderEvidenceItem | null): boolean => (
  item?.item_type === 'configuration_confirmation'
)

export const orderEvidenceItemScopeLabel = (item?: OrderEvidenceItem | null, translate?: EvidenceTranslate): string => (
  item?.order_item_id
    ? translate
      ? translate('orderEvidencePage.itemScope.orderLine', { lineId: item.order_item_id })
      : `订单行 #${item.order_item_id}`
    : translatedEvidenceLabel(translate, 'orderEvidencePage.itemScope.order', '订单级')
)

export const orderEvidenceCustomerName = (summary: {
  customer_first_name?: string | null
  customer_last_name?: string | null
}, translate?: EvidenceTranslate): string => (
  [summary.customer_first_name, summary.customer_last_name]
    .map((value) => String(value || '').trim())
    .filter(Boolean)
    .join(' ') || translatedEvidenceLabel(translate, 'orderEvidencePage.table.customerNameMissing', '未填写姓名')
)

export const orderEvidencePercent = (summary: {
  total_evidence_items?: number
  complete_evidence_items?: number
  waived_evidence_items?: number
}): number => {
  const total = Number(summary.total_evidence_items || 0)
  if (total <= 0) return 0
  const satisfied = Number(summary.complete_evidence_items || 0) + Number(summary.waived_evidence_items || 0)
  return Math.round((satisfied / total) * 100)
}
