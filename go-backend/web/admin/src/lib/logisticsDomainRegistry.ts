export type LogisticsDomainKey = 'fpx'
export interface LogisticsTabDefinition { key: string; id: string; path: string; routeName: string; label: string; title: string; description: string; permission: string }
export interface LogisticsDomainDefinition { key: LogisticsDomainKey; id: string; code: string; label: string; path: string; permission: string; defaultRouteName: string; tabs: readonly LogisticsTabDefinition[] }
const viewPermissions = { fpx: 'logistics:fpx:view' } as const
const managePermissions = { fpx: 'logistics:fpx:manage' } as const
export const fpxLogisticsTabs = [
  { key: 'overview', id: 'fpx-overview', path: '/logistics/4px/overview', routeName: 'FPXOverview', label: '运营大盘', title: '4PX大盘', description: '渠道目录与网关状态概览', permission: viewPermissions.fpx },
  { key: 'collection', id: 'fpx-collection', path: '/logistics/4px/collection', routeName: 'FPXCollection', label: '服务集合', title: '4PX服务集合', description: '官方渠道引用与启停', permission: viewPermissions.fpx },
  { key: 'config', id: 'fpx-config', path: '/logistics/4px/config', routeName: 'FPXConfig', label: '网关配置', title: '4PX网关配置', description: '凭据、连通性与渠道同步', permission: managePermissions.fpx },
] as const satisfies readonly LogisticsTabDefinition[]
export const logisticsDomains = { fpx: { key: 'fpx', id: 'fpx-logistics', code: 'FPX', label: '4PX物流域', path: '/logistics/4px', permission: viewPermissions.fpx, defaultRouteName: 'FPXOverview', tabs: fpxLogisticsTabs } } as const satisfies Record<LogisticsDomainKey, LogisticsDomainDefinition>
export const tabRouteMap = (tabs: readonly LogisticsTabDefinition[]): Record<string, string> => Object.fromEntries(tabs.map((tab) => [tab.key, tab.routeName]))
