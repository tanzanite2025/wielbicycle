<template>
  <TabsContent value="taxRates" class="space-y-4">
    <div class="flex flex-wrap items-end justify-between gap-3">
      <div>
        <h2 class="text-sm font-black tracking-tighter uppercase">地区税率</h2>
        <p class="mt-1 text-[14px] text-muted-foreground">直接维护 Checkout 使用的国家、州省、城市和邮编税率，税率配置独立于物流线路。</p>
      </div>
      <div class="flex items-center gap-2">
        <Button :disabled="!canEdit" @click="startCreatingTaxRate">新增地区税率</Button>
        <Button variant="outline" :disabled="loading" @click="loadTaxRules">
          <LoaderCircle v-if="loading" class="size-3.5 animate-spin" />
          <RefreshCw v-else class="size-3.5" />
          刷新税率
        </Button>
      </div>
    </div>

    <section class="rounded-lg border border-blue-500/25 bg-blue-500/5 p-3 text-[14px] leading-5 text-muted-foreground">
      税率按国家及其州省、城市、邮编范围维护，不要求国家已配置物流线路。保存后只影响新的 Checkout 报价，已创建订单保留原金额快照。
    </section>

    <section v-if="editingFormOpen" class="rounded-xl border bg-card p-4">
      <div class="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h3 class="text-base font-black text-foreground">{{ editingRuleId ? '编辑地区税率' : '配置地区税率' }}</h3>
          <p class="mt-1 text-[14px] text-muted-foreground">
            找不到邮编时，{{ selectedPostalCodeLookup ? '可按完整收件地址查询：' : '可从目录找到当地邮政的查询网站：' }}
            <a :href="selectedPostalCodeLookup?.url || postalOperatorDirectoryUrl" target="_blank" rel="noopener noreferrer"
              class="font-medium text-primary underline underline-offset-2">
              {{ selectedPostalCodeLookup?.name || '万国邮联官方目录' }}<span class="sr-only">（在新标签页打开）</span>
            </a>
          </p>
        </div>
        <Button type="button" variant="ghost" size="sm" @click="cancelEditingTaxRate">取消</Button>
      </div>
      <form class="mt-4 grid gap-4 sm:grid-cols-2 xl:grid-cols-5" @submit.prevent="saveDestinationTaxRate">
        <div>
          <label for="destination-tax-country" class="block text-[14px] font-bold text-foreground">国家</label>
          <Dialog v-model:open="countryPickerOpen" @update:open="countryPickerSearch = ''">
            <DialogTrigger as-child>
              <Button id="destination-tax-country" type="button" variant="outline" :disabled="Boolean(editingRuleId)"
                class="mt-1.5 h-10 w-full justify-between px-3 font-normal">
                {{ editingCountryCode ? `${countryNames[editingCountryCode] || editingCountryCode}（${editingCountryCode}）` : '选择国家' }}
                <ChevronDown class="size-4 shrink-0" aria-hidden="true" />
              </Button>
            </DialogTrigger>
            <DialogContent size="full" class="flex flex-col overflow-hidden" :aria-describedby="undefined">
              <DialogTitle>选择国家</DialogTitle>
              <Input v-model="countryPickerSearch" type="search" aria-label="搜索国家" placeholder="搜索国家名称或代码" />
              <div v-if="filteredCountryOptions.length" class="grid min-h-0 grid-cols-2 gap-1 overflow-y-auto overscroll-contain p-1 sm:grid-cols-4 lg:grid-cols-6 2xl:grid-cols-8">
                <button v-for="country in filteredCountryOptions" :key="country.code" type="button"
                  :aria-pressed="country.code === editingCountryCode"
                  class="flex items-center justify-between gap-2 rounded-md px-2 py-1.5 text-left text-sm hover:bg-muted focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-ring aria-pressed:bg-accent aria-pressed:font-bold"
                  @click="selectDestinationTaxCountry(country.code)">
                  <span>{{ country.name }}</span><span class="font-mono text-xs text-muted-foreground">{{ country.code }}</span>
                </button>
              </div>
              <p v-else class="py-4 text-center text-muted-foreground">没有匹配的国家</p>
            </DialogContent>
          </Dialog>
        </div>
        <label>
          <span class="block text-[14px] font-bold text-foreground">州 / 省</span>
          <select v-model="editingStateCode" :disabled="!editingCountryCode || postalCodesLoading" @change="resetSelectedRegionPostalCode" class="mt-1.5 h-10 w-full rounded-md border border-input bg-background px-3 text-sm outline-none focus-visible:ring-2 focus-visible:ring-ring/50">
            <option value="">整个国家</option>
            <option v-for="region in selectedCountryRegions" :key="region.code" :value="region.code">{{ region.name }}（{{ region.code }}）</option>
          </select>
        </label>
        <div>
          <label for="destination-tax-city" class="block text-[14px] font-bold text-foreground">城市 / 市郡</label>
          <select v-if="selectedCountryCities.length" id="destination-tax-city" v-model="selectedTaxRuleCityOption"
            :disabled="postalCodesLoading" class="mt-1.5 h-10 w-full rounded-md border border-input bg-background px-3 text-sm outline-none focus-visible:ring-2 focus-visible:ring-ring/50">
            <option value="">整个州 / 省</option>
            <option v-for="city in selectedCountryCities" :key="city.code" :value="city.code">{{ city.code }}</option>
            <option :value="manualCityOption">手动输入城市</option>
          </select>
          <Input v-if="!selectedCountryCities.length || selectedTaxRuleCityOption === manualCityOption"
            :id="selectedCountryCities.length ? 'destination-tax-manual-city' : 'destination-tax-city'"
            aria-label="输入收件城市" :model-value="editingCityName" :disabled="!editingCountryCode || postalCodesLoading"
            maxlength="100" placeholder="输入收件城市" class="mt-1.5" @update:model-value="updateTaxRuleCityAndPostalCode" />
        </div>
        <div>
          <label for="destination-tax-postal-code" class="block text-[14px] font-bold text-foreground">{{ usesPostalDistricts ? '完整邮编或邮区' : '邮编' }}</label>
          <Input id="destination-tax-postal-code" v-model.trim="editingPostalCode" :list="showCityPostalCodeButtons ? undefined : 'tax-rule-postal-codes'" :disabled="!editingCountryCode"
            :pattern="editingCountryCode === 'CN' ? '[0-9]{6}' : undefined" :maxlength="editingCountryCode === 'CN' ? 6 : 100"
            :inputmode="editingCountryCode === 'CN' ? 'numeric' : 'text'" :placeholder="editingCountryCode === 'CN' ? '选择或输入六位邮编' : '选择或输入邮编'" class="mt-1.5 font-mono" />
          <datalist v-if="!showCityPostalCodeButtons" id="tax-rule-postal-codes">
            <option v-for="postalCode in selectedCityPostalCodes" :key="postalCode" :value="postalCode" />
          </datalist>
          <div v-if="showCityPostalCodeButtons" class="mt-1.5 flex flex-wrap gap-1">
            <button v-for="postalCode in selectedCityPostalCodes" :key="postalCode" type="button" :aria-pressed="editingPostalCode === postalCode"
              class="rounded border px-2 py-1 font-mono text-xs hover:bg-muted aria-pressed:bg-muted" @click="editingPostalCode = postalCode">{{ postalCode }}</button>
          </div>
          <span v-if="editingCountryCode && !editingPostalCode" class="mt-1 block text-xs text-muted-foreground">{{ editingCityName ? `留空时按${editingCityName}计税。` : '留空时按所选地区计税。' }}</span>
          <span v-if="usesPostalDistricts" class="mt-1 block text-xs text-muted-foreground">{{ editingCountryCode === 'GB' ? '例如 LU1 适用于整个邮区，LU1 1AA 只适用于该邮编。' : '例如 4431 适用于整个邮区，4431 AB 只适用于该邮编。' }}</span>
          <span v-if="postalCodesLoading" class="mt-1 block text-xs text-muted-foreground">正在读取邮编…</span>
        </div>
        <label>
          <span class="block text-[14px] font-bold text-foreground">税率（%）</span>
          <Input v-model.trim="editingTaxRateValue" required inputmode="decimal" placeholder="例如 7.25" class="mt-1.5 font-mono" />
        </label>
        <label class="flex items-center gap-2 self-end rounded-md border bg-background px-3 py-2.5 text-[14px] font-bold text-foreground">
          <input v-model="editingTaxRateEnabled" type="checkbox" class="size-4 accent-primary">
          启用此税率
        </label>
        <div class="flex items-center gap-2 sm:col-span-2 xl:col-span-5">
          <Button type="submit" :disabled="saving">
            <LoaderCircle v-if="saving" class="size-4 animate-spin" />
            {{ saving ? '保存中' : '保存地区税率' }}
          </Button>
          <Button type="button" variant="outline" :disabled="saving" @click="cancelEditingTaxRate">取消</Button>
        </div>
      </form>
    </section>

    <section class="overflow-hidden rounded-xl border bg-card">
      <div class="flex flex-col gap-3 border-b p-4 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h3 class="text-sm font-black text-foreground">国家税率</h3>
          <p class="mt-1 text-[14px] text-muted-foreground">未配置的国家不会按 0% 结算，Checkout 会提示税率不可用。</p>
        </div>
        <Input v-model="searchText" type="search" aria-label="搜索国家税率" placeholder="搜索国家或代码" class="h-9 w-full sm:max-w-xs" />
      </div>
      <div v-if="loading" class="p-10 text-center text-sm text-muted-foreground">正在读取地区税率…</div>
      <div v-else-if="filteredCountryRows.length === 0" class="p-10 text-center text-sm text-muted-foreground">
        暂无已配置的国家税率，请点击“新增地区税率”。
      </div>
      <div v-else class="overflow-x-auto">
        <table class="w-full min-w-[760px] text-left text-[14px]">
          <thead class="bg-muted/50 text-[14px] font-black uppercase tracking-wider text-muted-foreground">
            <tr>
              <th class="px-4 py-3">国家</th>
              <th class="px-4 py-3">细分规则</th>
              <th class="px-4 py-3">当前税率</th>
              <th class="px-4 py-3">状态</th>
              <th class="px-4 py-3 text-right">操作</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-border">
            <tr v-for="row in filteredCountryRows" :key="row.code">
              <td class="px-4 py-4">
                <p class="font-black text-foreground">{{ row.name }}</p>
                <p class="mt-1 font-mono text-[14px] text-muted-foreground">{{ row.code }}</p>
              </td>
              <td class="max-w-[28rem] px-4 py-4 text-[14px] text-muted-foreground">
                <details v-if="row.details.length">
                  <summary class="cursor-pointer">{{ row.details.length }} 条地区规则</summary>
                  <ul class="mt-2 space-y-2">
                    <li v-for="rule in row.details" :key="rule.id" class="flex items-center justify-between gap-2">
                      <span>{{ [chineseCountryRegionNames[row.code]?.[rule.state] || rule.state, rule.city, rule.postal_code].filter(Boolean).join(' / ') }} · {{ rule.rate_decimal }}%{{ rule.enabled ? '' : '（已停用）' }}</span>
                      <Button v-if="canEdit" variant="outline" size="sm" @click="startEditingTaxRate(row, rule)">编辑</Button>
                    </li>
                  </ul>
                </details>
                <span v-else>仅国家默认税率</span>
              </td>
              <td class="px-4 py-4 font-mono font-black text-foreground">{{ row.rate ? `${row.rate}%` : '未配置' }}</td>
              <td class="px-4 py-4">
                <span class="rounded-full border px-2.5 py-1 text-[14px] font-black" :class="row.rule?.enabled ? 'border-emerald-500/20 bg-emerald-500/10 text-emerald-700 dark:text-emerald-300' : 'border-rose-500/20 bg-rose-500/10 text-rose-700 dark:text-rose-300'">
                  {{ row.rule?.enabled ? '已配置' : '待配置' }}
                </span>
              </td>
              <td class="px-4 py-4 text-right">
                <Button v-if="canEdit" variant="outline" size="sm" @click="startEditingTaxRate(row)">{{ row.rule ? '编辑' : '配置税率' }}</Button>
                <span v-else class="text-muted-foreground">只读</span>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>
  </TabsContent>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { toast } from 'vue-sonner'
import { ChevronDown, LoaderCircle, RefreshCw } from '@lucide/vue'
import axios from '@/utils/axios'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogTitle, DialogTrigger } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { TabsContent } from '@/components/ui/tabs'
import { useAdminI18n } from '@/i18n'
import { getPostalCitiesForCheckoutRegion } from '@/data/getPostalCitiesForCheckoutRegion'
import { chineseCountryRegionNames, chinesePostalRegionNamesBySourceName } from '@/data/chineseCountryRegionNames'

interface DestinationTaxRateRule {
  id: number
  name: string
  country: string
  state: string
  city: string
  postal_code: string
  rate_decimal: string
  priority: number
  enabled: boolean
}

interface DestinationCountryTaxRateRow {
  code: string
  name: string
  rate: string | null
  rule: DestinationTaxRateRule | null
  details: DestinationTaxRateRule[]
}

interface CountryOption {
  code: string
  name: string
}

interface CountryRegionOption {
  code: string
  name: string
}

interface GeoNamesCountryPostalData {
  regions: Record<string, CountryRegionOption>
  citiesByState: Record<string, Array<CountryRegionOption & { postalCodes: string[] }>>
}

const props = withDefaults(defineProps<{
  canEdit?: boolean
}>(), {
  canEdit: false,
})

const { locale } = useAdminI18n()
const canEdit = computed(() => props.canEdit)
const loading = ref(false)
const saving = ref(false)
const searchText = ref('')
const taxRules = ref<DestinationTaxRateRule[]>([])
const editingCountryCode = ref('')
const countryPickerOpen = ref(false)
const countryPickerSearch = ref('')
const postalOperatorDirectoryUrl = 'https://www.upu.int/en/Postal-Solutions/Programmes-Services/Addressing-Solutions#member-countries-list-20'
const officialPostalCodeLookupsByCountry: Record<string, { name: string; url: string }> = {
  CN: { name: '中国邮政邮编查询', url: 'https://dey.11185.cn/web/#/idtoolkitaddress' },
  US: { name: '美国邮政邮编查询', url: 'https://tools.usps.com/zip-code-lookup.htm?byaddress' },
  JP: { name: '日本邮政邮编查询', url: 'https://www.post.japanpost.jp/zipcode/' },
  TW: { name: '中华邮政邮递区号查询', url: 'https://www.post.gov.tw/post/internet/Postal/index.jsp?ID=208' },
  DE: { name: '德国邮政邮编查询', url: 'https://www.postdirekt.de/plzserver/' },
  AU: { name: '澳大利亚邮政邮编查询', url: 'https://auspost.com.au/postcode' },
  KR: { name: '韩国道路名地址查询', url: 'https://www.juso.go.kr/openEngPage.do' },
  ES: { name: '西班牙邮政邮编查询', url: 'https://www.correos.es/es/es/herramientas/codigos-postales/detalle' },
}
const selectedPostalCodeLookup = computed(() => officialPostalCodeLookupsByCountry[editingCountryCode.value])
const editingFormOpen = ref(false)
const editingRuleId = ref<number | null>(null)
const editingStateCode = ref('')
const editingCityName = ref('')
const manualCityOption = '__manual_destination_tax_city__'
const enteringCityManually = ref(false)
const editingPostalCode = ref('')
const editingTaxRateValue = ref('')
const editingTaxRateEnabled = ref(true)
const sourceCountryNames = ref<Record<string, string>>({})
const countryNames = computed<Record<string, string>>(() => {
  const formatter = new Intl.DisplayNames([locale.value], { type: 'region', fallback: 'none' })
  return Object.fromEntries(Object.entries(sourceCountryNames.value).map(([code, name]) => [code, formatter.of(code) || name]))
})
const countryRegions = ref<Record<string, CountryRegionOption[]>>({})
const geoNamesPostalData = ref<Record<string, GeoNamesCountryPostalData>>({})
const postalCodesLoading = ref(false)

const selectedCountryGeoNamesPostalData = computed(() => geoNamesPostalData.value[editingCountryCode.value])
const selectedCountryRegions = computed(() => {
  const country = editingCountryCode.value
  const regions = [...(countryRegions.value[country] || [])]
  // UK constituent countries and Spanish autonomous communities can cover
  // several subdivisions in the checkout selector.
  if (country === 'GB' || country === 'ES') {
    for (const region of Object.values(selectedCountryGeoNamesPostalData.value?.regions || {})) {
      if (region.code !== 'L93000001' && !regions.some(option => option.code === region.code)) {
        regions.push(region)
      }
    }
  }
  if (locale.value !== 'zh-CN') return regions
  return regions.map(region => ({
    ...region,
    name: chineseCountryRegionNames[country]?.[region.code] || chinesePostalRegionNamesBySourceName[country]?.[region.name] || region.name,
  }))
})
const selectedCountryCities = computed(() => getPostalCitiesForCheckoutRegion(
  editingCountryCode.value,
  editingStateCode.value,
  selectedCountryGeoNamesPostalData.value?.citiesByState || {},
))
const selectedTaxRuleCityOption = computed<string>({
  get() {
    if (enteringCityManually.value || (editingCityName.value && !selectedCountryCities.value.some(city => city.code === editingCityName.value))) {
      return manualCityOption
    }
    return editingCityName.value
  },
  set(option) {
    enteringCityManually.value = option === manualCityOption
    updateTaxRuleCityAndPostalCode(option === manualCityOption ? '' : option)
  },
})
const usesPostalDistricts = computed(() => ['GB', 'NL'].includes(editingCountryCode.value))
const selectedCityPostalCodes = computed(() => {
  if (!editingCityName.value && usesPostalDistricts.value) {
    return [...new Set(selectedCountryCities.value.flatMap(city => city.postalCodes))].sort()
  }
  return selectedCountryCities.value.find(city => city.code === editingCityName.value)?.postalCodes || []
})

const showCityPostalCodeButtons = computed(() => Boolean(editingCityName.value) && selectedCityPostalCodes.value.length > 1 && selectedCityPostalCodes.value.length <= 8)

const countryOptions = computed<CountryOption[]>(() => Object.entries(countryNames.value)
  .map(([code, name]) => ({ code, name }))
  .sort((left, right) => left.name.localeCompare(right.name) || left.code.localeCompare(right.code)))

const filteredCountryOptions = computed(() => {
  const keyword = countryPickerSearch.value.trim().toLowerCase()
  if (!keyword) return countryOptions.value
  return countryOptions.value.filter(({ code, name }) =>
    code.toLowerCase().includes(keyword) || name.toLowerCase().includes(keyword) ||
    sourceCountryNames.value[code]?.toLowerCase().includes(keyword),
  )
})

const countryRows = computed<DestinationCountryTaxRateRow[]>(() => {
  const rows = new Map<string, DestinationCountryTaxRateRow>()
  for (const rule of taxRules.value) {
    const code = rule.country.trim().toUpperCase()
    const row = rows.get(code) || { code, name: countryNames.value[code] || code, rate: null, rule: null, details: [] }
    if (rule.state.trim() || rule.city.trim() || rule.postal_code.trim()) {
      row.details.push(rule)
    } else if (
      !row.rule
      || (rule.enabled && !row.rule.enabled)
      || (rule.enabled === row.rule.enabled && (rule.priority > row.rule.priority || (rule.priority === row.rule.priority && rule.id < row.rule.id)))
    ) {
      row.rule = rule
      row.rate = rule.enabled ? rule.rate_decimal : null
    }
    rows.set(code, row)
  }
  return Array.from(rows.values()).sort((left, right) => left.name.localeCompare(right.name) || left.code.localeCompare(right.code))
})

const filteredCountryRows = computed(() => {
  const query = searchText.value.trim().toLowerCase()
  if (!query) return countryRows.value
  return countryRows.value.filter((row) => row.code.toLowerCase().includes(query) || row.name.toLowerCase().includes(query))
})

const extractTaxRuleResponse = (response: { data?: any }): DestinationTaxRateRule[] => {
  const payload = response.data?.data || response.data || {}
  const rules = payload.rules || payload.data
  return Array.isArray(rules) ? rules : []
}

const loadTaxRules = async (): Promise<void> => {
  loading.value = true
  try {
    const response = await axios.get('/api/admin/shipping/tax-rates/rules')
    taxRules.value = extractTaxRuleResponse(response)
  } catch (error) {
    console.error('Failed to load destination tax rates:', error)
    toast.error('地区税率读取失败')
  } finally {
    loading.value = false
  }
}

const loadCountryNames = async (): Promise<void> => {
  try {
    const { allCountries } = await import('country-region-data')
    sourceCountryNames.value = Object.fromEntries(allCountries.map(([name, code]) => [code, name]))
    countryRegions.value = Object.fromEntries(allCountries.map(([, countryCode, regions]) => [
      countryCode,
      regions.filter(([, code]) => code.trim()).map(([name, code]) => ({ code, name })),
    ]))
  } catch (error) {
    console.error('Failed to load country names:', error)
  }
}

const countryLabel = (code: string): string => sourceCountryNames.value[code] || code

const resetSelectedCountryRegion = (): void => {
  editingStateCode.value = ''
  enteringCityManually.value = false
  editingCityName.value = ''
  editingPostalCode.value = ''
}

const resetSelectedRegionPostalCode = (): void => {
  enteringCityManually.value = false
  editingCityName.value = ''
  editingPostalCode.value = ''
}

const updateTaxRuleCityAndPostalCode = (value: string | number): void => {
  const city = String(value).trim()
  if (city === editingCityName.value) return
  editingCityName.value = city
  editingPostalCode.value = city && selectedCityPostalCodes.value.length === 1 ? selectedCityPostalCodes.value[0] : ''
}

const loadGeoNamesPostalCodes = async (): Promise<void> => {
  if (Object.keys(geoNamesPostalData.value).length > 0 || postalCodesLoading.value) return
  postalCodesLoading.value = true
  try {
    const response = await fetch('/data/geonames-supported-country-postal-code-options.json')
    if (!response.ok) throw new Error(`GeoNames postal code data returned HTTP ${response.status}`)
    geoNamesPostalData.value = await response.json() as Record<string, GeoNamesCountryPostalData>
  } catch (error) {
    console.error('Failed to load GeoNames postal code options:', error)
    toast.error('邮编数据读取失败，可手动填写邮编')
  } finally {
    postalCodesLoading.value = false
  }
}

const selectDestinationTaxCountry = (code: string): void => {
  countryPickerOpen.value = false
  if (code === editingCountryCode.value) return
  editingCountryCode.value = code
  resetSelectedCountryRegion()
  if (!selectedCountryGeoNamesPostalData.value) void loadGeoNamesPostalCodes()
}

const startCreatingTaxRate = (): void => {
  editingFormOpen.value = true
  editingCountryCode.value = ''
  editingStateCode.value = ''
  enteringCityManually.value = false
  editingCityName.value = ''
  editingPostalCode.value = ''
  editingRuleId.value = null
  editingTaxRateValue.value = ''
  editingTaxRateEnabled.value = true
}

const startEditingTaxRate = (row: DestinationCountryTaxRateRow, rule = row.rule): void => {
  editingCountryCode.value = row.code
  editingStateCode.value = rule?.state || ''
  enteringCityManually.value = false
  editingCityName.value = rule?.city || ''
  editingPostalCode.value = rule?.postal_code || ''
  editingRuleId.value = rule?.id || null
  editingFormOpen.value = true
  editingTaxRateValue.value = rule?.rate_decimal || ''
  editingTaxRateEnabled.value = rule?.enabled !== false
  void loadGeoNamesPostalCodes()
}

const cancelEditingTaxRate = (): void => {
  editingFormOpen.value = false
  editingCountryCode.value = ''
  editingStateCode.value = ''
  enteringCityManually.value = false
  editingCityName.value = ''
  editingPostalCode.value = ''
  editingRuleId.value = null
}

const saveDestinationTaxRate = async (): Promise<void> => {
  if (!editingCountryCode.value) {
    countryPickerSearch.value = ''
    countryPickerOpen.value = true
    return
  }
  saving.value = true
  const payload = {
    name: [countryLabel(editingCountryCode.value), editingStateCode.value, editingCityName.value, editingPostalCode.value].filter(Boolean).join(' / ') + ' 地区税率',
    country: editingCountryCode.value,
    state: editingStateCode.value,
    city: editingCityName.value,
    postal_code: editingPostalCode.value,
    rate_decimal: editingTaxRateValue.value,
    priority: taxRules.value.find(rule => rule.id === editingRuleId.value)?.priority ?? 0,
    enabled: editingTaxRateEnabled.value,
  }
  try {
    if (editingRuleId.value) await axios.put(`/api/admin/shipping/tax-rates/rules/${editingRuleId.value}`, payload)
    else await axios.post('/api/admin/shipping/tax-rates/rules', payload)
    toast.success('地区税率已保存')
    cancelEditingTaxRate()
    await loadTaxRules()
  } catch (error) {
    console.error('Failed to save destination tax rate:', error)
    toast.error('地区税率保存失败，请检查税率格式')
  } finally {
    saving.value = false
  }
}

onMounted(() => {
  void loadCountryNames()
  void loadTaxRules()
})
</script>
