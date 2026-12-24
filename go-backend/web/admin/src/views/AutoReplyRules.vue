<template>
  <div class="flex h-full min-h-0 flex-col gap-4 overflow-hidden">
    <AdminPageHeader
      class="shrink-0"
      title="自动回复"
      description="欢迎语按 20 种语言固定管理，其他自动回复使用关键词规则"
    >
      <template #actions>
        <Button variant="outline" size="sm" :disabled="loading" @click="loadRules">
          <RefreshCw :class="['size-3.5', { 'animate-spin': loading }]" />
          刷新
        </Button>
        <Button v-if="canEdit && activeTab === 'keyword'" size="sm" @click="startCreate">
          <Plus class="size-3.5" />
          新建关键词规则
        </Button>
      </template>
    </AdminPageHeader>

    <Tabs v-model="activeTab" class="min-h-0 flex-1 gap-3">
      <TabsList class="w-fit justify-start gap-2 rounded-none bg-transparent p-1">
        <TabsTrigger
          value="welcome"
          class="flex-none border border-dashed border-border px-4 text-[15px] font-black data-active:border-black data-active:bg-black data-active:text-white"
        >
          欢迎语
        </TabsTrigger>
        <TabsTrigger
          value="keyword"
          class="flex-none border border-dashed border-border px-4 text-[15px] font-black data-active:border-black data-active:bg-black data-active:text-white"
        >
          关键词规则
        </TabsTrigger>
      </TabsList>

      <TabsContent :value="activeTab" class="mt-0 min-h-0 flex-1">
    <div class="grid h-full min-h-0 gap-4 overflow-hidden xl:grid-cols-[minmax(0,2fr)_minmax(0,3fr)]">
      <Card class="min-h-0 overflow-hidden">
        <CardHeader class="shrink-0 border-b px-4 py-3">
          <div class="flex flex-wrap items-center justify-between gap-3">
            <div>
              <CardTitle class="text-sm font-black">{{ activeTab === 'welcome' ? '欢迎语列表' : '关键词规则列表' }}</CardTitle>
              <CardDescription class="mt-1 text-[14px]">
                {{ activeTab === 'welcome' ? '选择一种语言，编辑对应的固定欢迎语。' : '管理触发关键词和对应的 FAQ 回复。' }}
              </CardDescription>
            </div>
          </div>
        </CardHeader>

        <CardContent class="min-h-0 overflow-y-auto p-0">
          <div v-if="loading" class="flex min-h-48 items-center justify-center text-[14px] text-muted-foreground">
            正在加载规则
          </div>
          <div v-else-if="filteredRules.length === 0" class="flex min-h-48 flex-col items-center justify-center gap-2 text-muted-foreground">
            <Bot class="size-7 opacity-40" />
            <span class="text-[14px]">暂无自动回复规则</span>
          </div>
          <div v-else class="divide-y divide-border/70">
            <article
              v-for="rule in filteredRules"
              :key="rule.id"
              class="flex flex-col gap-3 border-l-4 border-l-transparent px-4 py-4 transition-colors hover:bg-muted/30 lg:flex-row lg:items-start lg:justify-between"
              :class="editingId === rule.id ? 'border-l-admin-selected bg-admin-selected/5' : ''"
            >
              <button
                type="button"
                class="min-w-0 flex-1 text-left"
                :class="{ 'opacity-55': !rule.is_active }"
                @click="editRule(rule)"
              >
                <div class="flex flex-wrap items-center gap-2">
                  <span class="font-mono text-[14px] font-black text-muted-foreground">#{{ rule.id }}</span>
                  <span class="text-[14px] font-bold text-muted-foreground">{{ localeLabel(rule.locale) }}</span>
                  <Badge :variant="rule.is_active ? 'default' : 'secondary'">
                    {{ rule.is_active ? '已启用' : '已停用' }}
                  </Badge>
                </div>
                <h2 class="mt-2 truncate text-sm font-black text-foreground">
                  {{ rule.type === 'keyword' ? rule.trigger_keyword : '进入客服会话' }}
                </h2>
                <p class="mt-1 line-clamp-2 whitespace-pre-wrap break-words text-[14px] leading-5 text-muted-foreground">
                  {{ ruleReplyPreview(rule) }}
                </p>
                <div v-if="rule.type === 'keyword'" class="mt-2 flex flex-wrap gap-x-3 gap-y-1 text-[14px] font-bold text-muted-foreground">
                  <span v-if="rule.agent_id">客服：{{ rule.agent_id }}</span>
                  <span v-if="rule.group_id">客服组：{{ groupName(rule.group_id) }}</span>
                </div>
              </button>

              <div v-if="canEdit || (canDelete && rule.type !== 'welcome')" class="flex shrink-0 items-center gap-2">
                <Button v-if="canEdit" variant="outline" size="xs" @click="editRule(rule)">
                  <Pencil class="size-3" />
                  编辑
                </Button>
                <Button v-if="canDelete && rule.type !== 'welcome'" variant="destructive" size="xs" @click="removeRule(rule)">
                  <Trash2 class="size-3" />
                  删除
                </Button>
              </div>
            </article>
          </div>
        </CardContent>
      </Card>

      <Card class="min-h-0 overflow-y-auto">
        <CardHeader class="border-b px-4 py-3">
          <CardTitle class="text-sm font-black">
            {{ editorTitle }}
          </CardTitle>
          <CardDescription class="mt-1 text-[14px]">
            {{ activeTab === 'welcome' ? '编辑当前语言的欢迎语和关联 FAQ。' : '设置触发关键词，并选择对应的 FAQ 回复。' }}
          </CardDescription>
        </CardHeader>

        <CardContent class="space-y-3 p-4">
          <div :class="['grid grid-cols-1 gap-3', form.type === 'keyword' ? 'md:grid-cols-4' : 'md:grid-cols-3']">
            <div v-if="form.type === 'welcome' || editingId" class="space-y-1.5">
              <span class="text-[14px] font-bold text-muted-foreground">语言</span>
              <div class="admin-auto-reply-type-preview">{{ localeLabel(form.locale) }}</div>
            </div>
            <div v-else class="space-y-1.5">
              <span class="text-[14px] font-bold text-muted-foreground">语言</span>
              <StorefrontLocaleSelect
                v-model="form.locale"
                :language-options="languageOptions"
                :loading="languageLoading"
                placeholder="请选择一种语言"
              />
            </div>
            <label v-if="form.type === 'keyword'" class="space-y-1.5">
              <span class="text-[14px] font-bold text-muted-foreground">客服</span>
              <select v-model="form.agent_id" class="admin-auto-reply-input">
                <option value="">全部客服</option>
                <option v-for="agent in agents" :key="agent.id" :value="String(agent.id)">
                  {{ agent.name || agent.email || `客服 #${agent.id}` }}
                </option>
              </select>
            </label>
            <label v-if="form.type === 'keyword'" class="space-y-1.5">
              <span class="text-[14px] font-bold text-muted-foreground">客服组</span>
              <select v-model="form.group_id" class="admin-auto-reply-input">
                <option value="">全部客服组</option>
                <option v-for="group in groups" :key="group.id" :value="String(group.id)">
                  {{ group.name }}
                </option>
              </select>
            </label>
            <label v-if="form.type === 'keyword'" class="space-y-1.5">
              <span class="text-[14px] font-bold text-muted-foreground">匹配方式</span>
              <select v-model="form.match_type" class="admin-auto-reply-input">
                <option value="exact">完全匹配</option>
                <option value="contains">包含匹配</option>
              </select>
            </label>
          </div>

          <label v-if="form.type === 'keyword'" class="block space-y-1">
            <span class="text-[14px] font-bold text-muted-foreground">触发关键词</span>
            <Input v-model="form.trigger_keyword" placeholder="例如：shipping" />
          </label>

          <label v-if="form.type !== 'keyword' || !selectedKeywordFAQID" class="block space-y-1.5">
            <span class="text-[14px] font-bold text-muted-foreground">回复文本</span>
            <Textarea v-model="form.reply_message" class="min-h-20 resize-y" placeholder="客户最终看到的安全文本内容" />
          </label>

          <div class="space-y-1.5">
            <div class="flex flex-wrap items-center justify-between gap-2">
              <span class="text-[14px] font-bold text-muted-foreground">网站 FAQ（可选）</span>
              <Button variant="outline" size="xs" type="button" :disabled="!faqPickerLocale || !canEdit" @click="faqPickerOpen = true">
                <HelpCircle class="size-3.5" />
                {{ form.type === 'keyword' && selectedKeywordFAQID ? '更换 FAQ' : '选择 FAQ' }}
              </Button>
              <Button v-if="canEdit && form.type === 'keyword' && selectedKeywordFAQID" variant="ghost" size="xs" type="button" @click="clearFAQ">
                <X class="size-3.5" />
                移除 FAQ
              </Button>
            </div>

            <ol v-if="form.type === 'welcome' && selectedWelcomeFaqIds.length" class="space-y-2">
              <li v-for="id in selectedWelcomeFaqIds" :key="id" class="flex items-center justify-between gap-3 rounded-xl border px-3 py-2">
                <span class="min-w-0 break-words text-sm font-semibold">{{ publishedFaqQuestions.get(id) || ('FAQ #' + id) }}</span>
                <Button v-if="canEdit" variant="ghost" size="xs" type="button" @click="toggleWelcomeFaqSelection(id)">移除</Button>
              </li>
            </ol>
            <div
              v-else-if="form.type === 'keyword' && selectedKeywordFAQID"
              class="rounded-2xl border border-[var(--admin-selected)]/35 bg-[var(--admin-selected)]/5 p-3"
            >
              <div class="flex items-start gap-2">
                <HelpCircle class="mt-0.5 size-4 shrink-0 text-[var(--admin-selected)]" />
                <div class="min-w-0 flex-1">
                  <p class="text-[14px] font-bold text-[var(--admin-selected)]">
                    {{ selectedKeywordFAQ?.page.title || selectedKeywordFAQ?.page.page_id || 'FAQ' }}
                  </p>
                  <h3 class="mt-1 break-words text-sm font-black text-foreground">
                    {{ selectedKeywordFAQ?.faq.question || ('FAQ #' + selectedKeywordFAQID) }}
                  </h3>
                </div>
              </div>
            </div>

            <div v-else class="rounded-xl border border-dashed border-border bg-muted/20 px-3 py-2 text-[14px] font-bold text-muted-foreground">
              尚未选择 FAQ
            </div>
          </div>

          <details v-if="form.type === 'keyword' && !selectedKeywordFAQID" class="space-y-1.5">
            <summary class="cursor-pointer text-[14px] font-bold text-muted-foreground">高级设置 · 结构化 metadata JSON</summary>
            <Textarea
              v-model="form.metadata"
              aria-label="结构化 metadata JSON"
              class="min-h-24 resize-y font-mono text-[14px]"
              :placeholder="metadataPlaceholder"
            />
          </details>

          <div>
            <label class="flex items-center gap-2">
              <input v-model="form.is_active" type="checkbox" class="size-4 accent-[var(--admin-selected)]" />
              <span class="text-[14px] font-black">启用规则</span>
            </label>
          </div>

          <p v-if="errorMessage" class="rounded-xl border border-rose-500/20 bg-rose-500/5 px-3 py-2 text-[14px] font-bold text-rose-600">
            {{ errorMessage }}
          </p>

          <div v-if="canEdit" class="flex items-center justify-end gap-2 border-t pt-4">
            <Button v-if="activeTab === 'keyword'" variant="outline" size="sm" :disabled="saving" @click="startCreate">清空</Button>
            <Button v-if="activeTab === 'keyword' || editingId" size="sm" :disabled="saving" @click="saveRule">
              <LoaderCircle v-if="saving" class="size-3.5 animate-spin" />
              <Save v-else class="size-3.5" />
              {{ editingId ? '保存修改' : '创建规则' }}
            </Button>
          </div>
        </CardContent>
      </Card>
    </div>
      </TabsContent>
    </Tabs>
  </div>

  <AutoReplyFaqPickerDialog
    v-model:open="faqPickerOpen"
    :locale="faqPickerLocale"
    :multiple="form.type === 'welcome'"
    :selected-faq-ids="form.type === 'welcome' ? selectedWelcomeFaqIds : (selectedKeywordFAQID ? [selectedKeywordFAQID] : [])"
    :pages="publishedFaqPages"
    :loading="loadingFaqPages"
    @refresh="loadPublishedFaqPages"
    @select="selectFAQ"
  />
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { toast } from 'vue-sonner'
import { Bot, HelpCircle, LoaderCircle, Pencil, Plus, RefreshCw, Save, Trash2, X } from '@lucide/vue'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import AdminPageHeader from '@/components/admin/AdminPageHeader.vue'
import StorefrontLocaleSelect from '@/components/admin/StorefrontLocaleSelect.vue'
import AutoReplyFaqPickerDialog from '@/components/admin/customer-service/AutoReplyFaqPickerDialog.vue'
import { useAuthStore } from '@/stores/auth'
import { useSupportedLanguages } from '@/composables/useSupportedLanguages'
import customerServiceApi from '@/api/customerService'
import type { FAQPage } from '@/modules/customer-service/customerServiceTypes'

const authStore = useAuthStore()
const supportedLanguages = useSupportedLanguages()
const languageOptions = supportedLanguages.languageOptions
const languageLoading = supportedLanguages.loading
const fetchLanguages = supportedLanguages.fetchLanguages
const defaultReplyLocale = computed(() => (
  languageOptions.value.some((language) => language.value === 'en')
    ? 'en'
    : supportedLanguages.defaultLocale.value || languageOptions.value[0]?.value || 'en'
))
const loading = ref(false)
const saving = ref(false)
const errorMessage = ref('')
const rules = ref([])
const groups = ref([])
const agents = ref([])
const activeTab = ref<'welcome' | 'keyword'>('welcome')
const editingId = ref(null)
const selectedWelcomeRuleId = ref(null)
const selectedKeywordRuleId = ref(null)
const faqPickerOpen = ref(false)

const createForm = () => ({
  type: 'keyword',
  trigger_keyword: '',
  reply_message: '',
  agent_id: '',
  group_id: '',
  locale: defaultReplyLocale.value,
  message_type: 'text',
  metadata: '',
  selected_faq_ids: [],
  is_active: true,
  priority: 0,
  match_type: 'exact',
  cooldown_seconds: 86400,
})

const form = reactive(createForm())
const canEdit = computed(() => authStore.hasPermission('ticket:edit'))
const canDelete = computed(() => authStore.hasPermission('ticket:delete'))
const filteredRules = computed(() => rules.value.filter(rule => rule.type === activeTab.value))
const editorTitle = computed(() => {
  if (activeTab.value === 'welcome') return editingId.value ? `编辑欢迎语 · ${localeLabel(form.locale)}` : '欢迎语'
  return editingId.value ? `编辑关键词规则 · ${localeLabel(form.locale)}` : '新建关键词规则'
})
const metadataPlaceholder = '{"url":"https://example.com","title":"Open guide"}'
const faqPickerLocale = computed(() => {
  const locale = String(form.locale || '').trim().toLowerCase().replace(/-/g, '_')
  return locale && locale !== '*' ? locale : ''
})
const parseMetadataObject = (value) => {
  if (value && typeof value === 'object' && !Array.isArray(value)) return value
  const raw = String(value || '').trim()
  if (!raw) return {}
  try {
    const parsed = JSON.parse(raw)
    return parsed && typeof parsed === 'object' && !Array.isArray(parsed) ? parsed : null
  } catch {
    return null
  }
}
const parsedMetadata = computed(() => parseMetadataObject(form.metadata))
const selectedWelcomeFaqIds = computed<string[]>(() => {
  if (Array.isArray(form.selected_faq_ids)) {
    return form.selected_faq_ids.map(String)
  }
  return selectedAutoReplyFAQIDsFromMetadata(form.metadata)
})
const selectedKeywordFAQID = computed(() => {
  if (form.type !== 'keyword') return ''
  if (Array.isArray(form.selected_faq_ids)) {
    const selectedFAQID = form.selected_faq_ids[0]
    return selectedFAQID ? String(selectedFAQID) : ''
  }
  return String(parsedMetadata.value?.faq_id || '')
})
const publishedFaqPages = ref<FAQPage[]>([])
const loadingFaqPages = ref(false)
let latestFaqPageRequest = 0
const loadPublishedFaqPages = async () => {
  const requestNumber = ++latestFaqPageRequest
  loadingFaqPages.value = Boolean(faqPickerLocale.value)
  if (!faqPickerLocale.value) return
  try {
    const pages = await customerServiceApi.listAutoReplyFAQGroups({ locale: faqPickerLocale.value })
    if (requestNumber === latestFaqPageRequest) publishedFaqPages.value = pages.filter(page =>
      page.status === 'active' && page.route_status !== 'stale' && page.route_status !== 'missing')
  } catch {
    if (requestNumber === latestFaqPageRequest) toast.error('已发布 FAQ 加载失败，请刷新重试')
  } finally {
    if (requestNumber === latestFaqPageRequest) loadingFaqPages.value = false
  }
}
watch(faqPickerLocale, () => {
  publishedFaqPages.value = []
  void loadPublishedFaqPages()
}, { immediate: true })
const publishedFaqQuestions = computed(() => new Map(publishedFaqPages.value.flatMap(page =>
  (page.faqs || []).map(faq => [String(faq.id), faq.question] as const))))
const selectedKeywordFAQ = computed(() => {
  if (!selectedKeywordFAQID.value) return null
  for (const page of publishedFaqPages.value) {
    const faq = (page.faqs || []).find(item => String(item.id) === selectedKeywordFAQID.value)
    if (faq) return { page, faq }
  }
  return null
})
const detectedMessageType = computed(() => {
  if (form.type === 'keyword' && selectedKeywordFAQID.value) return 'faq'

  const metadata = parsedMetadata.value
  if (form.type === 'welcome' && metadata?.faq_id) return 'text'
  if (metadata && Object.keys(metadata).length > 0) {
    if (metadata.order_id || metadata.orderId || metadata.order_number || metadata.orderNumber) return 'order'
    if (metadata.product_id || metadata.productId || metadata.sku || metadata.thumbnail || metadata.price) return 'product'
    if (metadata.url) return 'link'
  }

  return 'text'
})
const ruleReplyPreview = (rule) => {
  const replyMessage = String(rule.reply_message || '').trim()
  if (replyMessage) return replyMessage
  const faqID = Array.isArray(rule.selected_faq_ids) ? String(rule.selected_faq_ids[0] || '') : ''
  return faqID ? (publishedFaqQuestions.value.get(faqID) || `FAQ #${faqID}`) : ''
}
const toggleWelcomeFaqSelection = (id: string) => {
  const selected = selectedWelcomeFaqIds.value
  const ids = selected.includes(id) ? selected.filter(value => value !== id) : [...selected, id]
  form.selected_faq_ids = ids.map(Number).filter(Number.isSafeInteger)
}

const selectFAQ = ({ faq }) => {
  if (form.type === 'welcome') {
    toggleWelcomeFaqSelection(String(faq.id))
    return
  }
  form.message_type = 'faq'
  form.selected_faq_ids = [Number(faq.id)]
  form.metadata = ''
  form.reply_message = ''
  errorMessage.value = ''
}

const clearFAQ = () => {
  if (!selectedKeywordFAQID.value) return
  form.selected_faq_ids = []
  form.metadata = ''
  form.message_type = 'text'
}

const loadRules = async () => {
  loading.value = true
  errorMessage.value = ''
  try {
    rules.value = await customerServiceApi.listAutoReplyRules()
  } catch (error) {
    errorMessage.value = error?.response?.data?.message || '自动回复规则加载失败'
  } finally {
    loading.value = false
  }
}

const loadGroups = async () => {
  try {
    groups.value = await customerServiceApi.listGroups()
  } catch (error) {
    console.error('客服组加载失败:', error)
    groups.value = []
  }
}

const loadAgents = async () => {
  try {
    agents.value = await customerServiceApi.listAgents()
  } catch (error) {
    console.error('客服列表加载失败:', error)
    agents.value = []
  }
}

const startCreate = () => {
  if (activeTab.value !== 'keyword') return
  editingId.value = null
  selectedKeywordRuleId.value = null
  Object.assign(form, createForm())
  errorMessage.value = ''
}

const selectWelcomeRule = () => {
  if (activeTab.value !== 'welcome') return
  const welcomeRule = rules.value.find(rule => rule.type === 'welcome' && rule.id === selectedWelcomeRuleId.value)
    || rules.value.find(rule => rule.type === 'welcome' &&
      rule.locale === supportedLanguages.defaultLocale.value && !rule.agent_id && !rule.group_id)
  if (welcomeRule) {
    editRule(welcomeRule)
    return
  }
  editingId.value = null
  Object.assign(form, { ...createForm(), type: 'welcome', locale: defaultReplyLocale.value })
  errorMessage.value = '固定语言欢迎语缺失，请检查自动回复初始化迁移。'
}

const selectKeywordRule = () => {
  if (activeTab.value !== 'keyword') return
  const keywordRule = rules.value.find(rule => rule.type === 'keyword' && rule.id === selectedKeywordRuleId.value)
    || rules.value.find(rule => rule.type === 'keyword')
  if (keywordRule) {
    editRule(keywordRule)
    return
  }
  startCreate()
}

watch(activeTab, (tab) => {
  if (tab === 'welcome') selectWelcomeRule()
  else selectKeywordRule()
})

const editRule = (rule) => {
  editingId.value = rule.id
  if (rule.type === 'welcome') selectedWelcomeRuleId.value = rule.id
  else selectedKeywordRuleId.value = rule.id
  Object.assign(form, {
    ...createForm(),
    type: rule.type,
    trigger_keyword: rule.trigger_keyword || '',
    reply_message: rule.reply_message || '',
    agent_id: rule.agent_id || '',
    group_id: rule.group_id ? String(rule.group_id) : '',
    locale: rule.locale || defaultReplyLocale.value,
    message_type: rule.message_type || 'text',
    metadata: typeof rule.metadata === 'string' ? rule.metadata : (rule.metadata ? JSON.stringify(rule.metadata) : ''),
    selected_faq_ids: Array.isArray(rule.selected_faq_ids)
      ? [...rule.selected_faq_ids]
      : [],
    is_active: Boolean(rule.is_active),
    priority: Number(rule.priority) || 0,
    match_type: rule.match_type || 'exact',
    cooldown_seconds: Number(rule.cooldown_seconds) || 0,
  })
  if (!form.selected_faq_ids.length) {
    const legacyFAQIDs = selectedAutoReplyFAQIDsFromMetadata(form.metadata)
    form.selected_faq_ids = legacyFAQIDs.map(Number).filter(Number.isSafeInteger)
  }
  errorMessage.value = ''
}

const selectedAutoReplyFAQIDsFromMetadata = (value) => {
  const metadata = parseMetadataObject(value)
  if (Array.isArray(metadata?.welcome_faq_ids)) return metadata.welcome_faq_ids.map(String)
  return metadata?.faq_id ? [String(metadata.faq_id)] : []
}

const saveRule = async () => {
  if (!canEdit.value) return
  const metadataText = String(form.metadata || '').trim()
  if (metadataText && detectedMessageType.value !== 'faq' && !parsedMetadata.value) {
    errorMessage.value = 'metadata JSON 格式不正确。'
    return
  }
  const metadata = detectedMessageType.value === 'faq'
    ? {}
    : { ...parsedMetadata.value }
  delete metadata.welcome_faq_ids
  delete metadata.welcome_faqs
  delete metadata._preset
  saving.value = true
  errorMessage.value = ''
  try {
    const payload = {
      ...form,
      message_type: detectedMessageType.value,
      metadata: Object.keys(metadata).length ? JSON.stringify(metadata) : '',
      selected_faq_ids: form.type === 'welcome'
        ? selectedWelcomeFaqIds.value.map(Number).filter(Number.isSafeInteger)
        : selectedKeywordFAQID.value ? [Number(selectedKeywordFAQID.value)] : [],
      group_id: form.group_id ? Number(form.group_id) : null,
      priority: Number(form.priority) || 0,
      cooldown_seconds: Number(form.cooldown_seconds) || 0,
    }
    if (editingId.value) {
      editRule(await customerServiceApi.updateAutoReplyRule(editingId.value, payload))
      toast.success('自动回复规则已更新')
    } else {
      editRule(await customerServiceApi.createAutoReplyRule(payload))
      toast.success('自动回复规则已创建')
    }
    await loadRules()
  } catch (error) {
    errorMessage.value = error?.response?.data?.message || '自动回复规则保存失败'
  } finally {
    saving.value = false
  }
}

const removeRule = async (rule) => {
  if (!canDelete.value || !window.confirm(`确定删除自动回复规则 #${rule.id} 吗？`)) return
  try {
    await customerServiceApi.deleteAutoReplyRule(rule.id)
    toast.success('自动回复规则已删除')
    if (editingId.value === rule.id) startCreate()
    await loadRules()
  } catch (error) {
    errorMessage.value = error?.response?.data?.message || '自动回复规则删除失败'
  }
}

const groupName = (groupID) => {
  return groups.value.find((group) => Number(group.id) === Number(groupID))?.name || `组 #${groupID}`
}

const localeLabel = (locale) => supportedLanguages.localeName(locale)

onMounted(async () => {
  loadGroups()
  loadAgents()
  fetchLanguages()
  await loadRules()
  const defaultLocale = supportedLanguages.defaultLocale.value || defaultReplyLocale.value
  const defaultWelcomeRule = rules.value.find(rule => rule.type === 'welcome' &&
    rule.locale === defaultLocale && !rule.agent_id && !rule.group_id)
    || rules.value.find(rule => rule.type === 'welcome' && rule.locale === defaultLocale)
  if (defaultWelcomeRule) {
    editRule(defaultWelcomeRule)
  } else {
    errorMessage.value = '固定语言欢迎语缺失，请检查自动回复初始化迁移。'
  }
})
</script>

<style scoped>
.admin-auto-reply-input {
  width: 100%;
  height: 2.25rem;
  border: 0;
  border-radius: 0.75rem;
  background: hsl(var(--muted) / 0.5);
  padding-inline: 0.75rem;
  font-size: 14px;
  font-weight: 700;
  outline: none;
}

.admin-auto-reply-input:focus {
  box-shadow: 0 0 0 2px hsl(var(--ring) / 0.5);
}

.admin-auto-reply-type-preview {
  display: inline-flex;
  width: 100%;
  height: 2.25rem;
  align-items: center;
  gap: 0.5rem;
  border-radius: 0.75rem;
  background: hsl(var(--muted) / 0.5);
  padding-inline: 0.75rem;
  color: hsl(var(--foreground));
  font-size: 14px;
  font-weight: 800;
}
</style>
