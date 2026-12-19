<template>
  <Card class="h-full min-h-0 overflow-hidden py-0">
    <CardHeader class="shrink-0 border-b bg-muted/30 px-4 py-3">
      <CardTitle>{{ t('customerService.list.title') }}</CardTitle>
      <div v-if="canEdit && selectableConversations.length > 0" class="mt-2 flex items-center justify-between gap-2 rounded-xl border bg-background/80 px-3 py-2">
        <label class="flex min-w-0 items-center gap-2 text-[14px] font-bold">
          <Checkbox
            :model-value="pageSelectionState"
            :aria-label="t('customerService.list.selectCurrentPageAria')"
            @update:model-value="emit('toggle-page-selection', selectableConversations, $event === true)"
          />
          <span>{{ selectedConversationIds.length > 0 ? t('customerService.list.selectedCount', { count: selectedConversationIds.length }) : t('customerService.list.selectCurrentPage') }}</span>
        </label>
        <Button
          v-if="selectedConversationIds.length > 0"
          variant="outline"
          size="sm"
          :disabled="batchArchiving"
          @click="emit('bulk-archive')"
        >
          <LoaderCircle v-if="batchArchiving" class="size-3.5 animate-spin" />
          <Archive v-else class="size-3.5" />
          {{ t('customerService.list.bulkArchive') }}
        </Button>
      </div>
    </CardHeader>

    <div class="min-h-0 flex-1 overflow-y-auto p-3">
      <div v-if="loading" class="flex h-52 items-center justify-center text-muted-foreground">
        <LoaderCircle class="size-5 animate-spin" />
      </div>
      <div v-else-if="conversations.length === 0" class="flex h-52 flex-col items-center justify-center text-muted-foreground">
        <MessageCircleOff class="mb-2 size-7 opacity-55" />
        <span class="text-[14px]">{{ t('customerService.list.empty') }}</span>
      </div>
      <div v-else class="space-y-2">
        <div
          v-for="conversation in conversations"
          :key="conversation.id"
          role="button"
          tabindex="0"
          class="group w-full rounded-2xl border border-dashed p-3 text-left transition-all hover:border-admin-selected-border hover:bg-muted/45"
 :class="selectedConversation?.id === conversation.id ? 'border-admin-selected-border bg-admin-selected-soft shadow-[var(--admin-control-selected-surface-shadow)]': 'border-border/80 bg-card'"
          @click="emit('select', conversation)"
          @keydown.enter="emit('select', conversation)"
          @keydown.space.prevent="emit('select', conversation)"
        >
          <div class="flex items-start gap-3">
            <div v-if="canEdit && !conversation.inbox_archived" class="mt-2 shrink-0" @click.stop @keydown.stop>
              <Checkbox
                :model-value="isConversationSelected(conversation.id)"
                :aria-label="t('customerService.list.conversationAria', { name: conversationDisplayName(conversation) })"
                @update:model-value="emit('toggle-selection', conversation, $event === true)"
              />
            </div>
            <div class="relative size-10 shrink-0">
              <img
                v-if="customerAvatarSource(conversation)"
                :src="customerAvatarSource(conversation)"
                alt=""
                class="size-10 rounded-full border-2 object-cover"
                :style="customerAvatarRingStyle(conversation)"
                @error="markCustomerAvatarUnavailable(conversation)"
              >
              <div
                v-else
                class="flex size-10 items-center justify-center rounded-full border-2 bg-primary/10 font-black text-primary"
                :style="customerAvatarRingStyle(conversation)"
              >
                {{ conversationInitials(conversation) }}
              </div>
              <span
                v-if="memberTier(conversation)"
                class="absolute -bottom-1 -right-1 flex size-5 items-center justify-center rounded-full border border-white text-[10px] font-black text-white shadow-sm"
                :style="customerAvatarTierBadgeStyle(conversation)"
                :title="memberTierName(conversation)"
              >
                {{ memberTierIcon(conversation) || Array.from(memberTierName(conversation))[0] }}
              </span>
            </div>
            <div class="min-w-0 flex-1">
              <div class="flex items-center justify-between gap-2">
                <strong class="truncate text-[14px] font-black">{{ conversationDisplayName(conversation) }}</strong>
                <div class="flex items-center gap-1">
                  <AdminStatusBadge :tone="statusTone(conversation.display_status)">
                    {{ statusLabel(conversation.display_status) }}
                  </AdminStatusBadge>
                  <DropdownMenu v-if="canEdit">
                    <DropdownMenuTrigger as-child>
                      <Button variant="ghost" size="icon" class="size-7 rounded-full" @click.stop>
                        <MoreHorizontal class="size-4" />
                        <span class="sr-only">{{ t('customerService.list.actions') }}</span>
                      </Button>
                    </DropdownMenuTrigger>
                    <DropdownMenuContent align="end" class="w-40">
                      <DropdownMenuItem v-if="canCloseConversation(conversation)" @select="emit('close-and-archive', conversation)">
                        <CircleCheckBig class="size-4" />
                        {{ t('customerService.list.closeAndArchive') }}
                      </DropdownMenuItem>
                      <DropdownMenuItem v-if="canResolveConversation(conversation)" @select="emit('resolve', conversation)">
                        <CircleCheckBig class="size-4" />
                        {{ t('customerService.list.markResolved') }}
                      </DropdownMenuItem>
                      <DropdownMenuItem v-if="canReopenConversation(conversation)" @select="emit('reopen', conversation)">
                        <RotateCcw class="size-4" />
                        {{ t('customerService.list.reopen') }}
                      </DropdownMenuItem>
                      <DropdownMenuSeparator />
                      <DropdownMenuItem v-if="conversation.inbox_archived" @select="emit('restore', conversation)">
                        <Inbox class="size-4" />
                        {{ t('customerService.list.restoreToInbox') }}
                      </DropdownMenuItem>
                      <DropdownMenuItem v-else @select="emit('archive', conversation)">
                        <Archive class="size-4" />
                        {{ t('customerService.list.archive') }}
                      </DropdownMenuItem>
                    </DropdownMenuContent>
                  </DropdownMenu>
                </div>
              </div>
              <div class="mt-1 flex flex-wrap items-center gap-1.5 text-[14px] font-black">
                <span :class="identityPillClass(conversation)">
                  <UserCheck v-if="conversationIsMember(conversation)" class="size-3" />
                  <UserRound v-else class="size-3" />
                  {{ customerIdentityLabel(conversation) }}
                </span>
                <span
                  v-if="memberTier(conversation)"
                  class="inline-flex h-5 items-center gap-1 rounded-full border border-amber-500/20 bg-amber-500/10 px-2 text-amber-700"
                  :style="memberTierStyle(conversation)"
                  :title="`${memberTierName(conversation)} · ${Number(memberTier(conversation)?.total_points || 0)} 积分`"
                >
                  <span v-if="memberTierIcon(conversation)" class="leading-none">{{ memberTierIcon(conversation) }}</span>
                  <span class="max-w-20 truncate">{{ memberTierName(conversation) }}</span>
                </span>
                <span class="inline-flex h-5 max-w-full items-center gap-1 rounded-full border border-border bg-muted/55 px-2 text-muted-foreground">
                  <MapPin class="size-3" />
                  <span class="truncate">{{ customerRegionLabel(conversation) }}</span>
                </span>
              </div>
              <p
                class="mt-1 truncate text-[14px] leading-5 text-muted-foreground"
                :title="conversation.last_message || '暂无消息'"
              >
                {{ conversation.last_message || '暂无消息' }}
              </p>
              <div
                v-if="conversation.unread_count > 0 || conversation.unreplied_count > 0 || customerTypingByConversation[conversation.id]?.active"
                class="mt-2 flex flex-wrap items-center gap-2 text-[14px] font-bold uppercase tracking-wider text-muted-foreground/70"
              >
                <span v-if="conversation.unread_count > 0" class="rounded-full bg-rose-500/10 px-2 py-0.5 text-rose-600">
                  {{ t('customerService.list.unreadCount', { count: conversation.unread_count }) }}
                </span>
                <span v-else-if="conversation.unreplied_count > 0" class="rounded-full bg-amber-500/10 px-2 py-0.5 text-amber-700">
                  {{ t('customerService.list.unrepliedCount', { count: conversation.unreplied_count }) }}
                </span>
                <span v-if="customerTypingByConversation[conversation.id]?.active" class="rounded-full bg-emerald-500/10 px-2 py-0.5 text-emerald-600">
                  {{ t('customerService.list.typing') }}
                </span>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <CardFooter class="shrink-0 justify-between gap-3 text-[14px] text-muted-foreground">
      <span>{{ t('customerService.list.total', { count: pagination.total }) }}</span>
      <div class="flex items-center gap-2">
        <Button variant="outline" size="sm" :disabled="pagination.page <= 1 || loading" @click="emit('change-page', pagination.page - 1)">{{ t('customerService.list.previousPage') }}</Button>
        <span class="font-mono text-[14px]">{{ t('customerService.list.page', { page: pagination.page, totalPages }) }}</span>
        <Button variant="outline" size="sm" :disabled="pagination.page >= totalPages || loading" @click="emit('change-page', pagination.page + 1)">{{ t('customerService.list.nextPage') }}</Button>
      </div>
    </CardFooter>
  </Card>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { Archive, CircleCheckBig, Inbox, LoaderCircle, MapPin, MessageCircleOff, MoreHorizontal, RotateCcw, UserCheck, UserRound } from '@lucide/vue'
import AdminStatusBadge from '@/components/admin/AdminStatusBadge.vue'
import { Button } from '@/components/ui/button'
import { Card, CardFooter, CardHeader, CardTitle } from '@/components/ui/card'
import { Checkbox } from '@/components/ui/checkbox'
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuSeparator, DropdownMenuTrigger } from '@/components/ui/dropdown-menu'
import { useAdminI18n } from '@/i18n'
import {
  conversationDisplayName,
  conversationInitials,
  conversationIsMember,
  customerIdentityLabel,
  customerRegionLabel,
  identityPillClass,
  memberTier,
  memberTierIcon,
  memberTierName,
  memberTierStyle,
  statusLabel,
  statusTone,
} from '@/lib/customerServicePresentation'
import type {
  CustomerConversation,
  CustomerPagination,
  CustomerTypingByConversation,
} from '@/modules/customer-service/customerServiceTypes'

const props = withDefaults(defineProps<{
  conversations?: CustomerConversation[]
  selectedConversation?: CustomerConversation | null
  customerTypingByConversation?: CustomerTypingByConversation
  pagination: CustomerPagination
  totalPages?: number
  loading?: boolean
  canEdit?: boolean
  selectedConversationIds?: Array<string | number>
  batchArchiving?: boolean
}>(), {
  conversations: () => [],
  selectedConversation: null,
  customerTypingByConversation: () => ({}),
  totalPages: 1,
  loading: false,
  canEdit: false,
  selectedConversationIds: () => [],
  batchArchiving: false,
})

const { t } = useAdminI18n()

const storefrontAvatarAssetOrigin = String(import.meta.env.VITE_STOREFRONT_URL || '').replace(/\/+$/, '')
const unavailableCustomerAvatarKeys = ref(new Set<string>())

const customerAvatarKey = (conversation: CustomerConversation) => (
  `${String(conversation.id)}:${String(conversation.customer_summary?.avatar || '').trim()}`
)

const customerAvatarSource = (conversation: CustomerConversation) => {
  const avatar = String(conversation.customer_summary?.avatar || '').trim()
  if (unavailableCustomerAvatarKeys.value.has(customerAvatarKey(conversation))) return ''
  if (avatar.startsWith('/member-avatar-presets/')) return `${storefrontAvatarAssetOrigin}${avatar}`
  if (/^https?:\/\//i.test(avatar)) return avatar
  return ''
}

const markCustomerAvatarUnavailable = (conversation: CustomerConversation) => {
  unavailableCustomerAvatarKeys.value = new Set([
    ...unavailableCustomerAvatarKeys.value,
    customerAvatarKey(conversation),
  ])
}

const customerAvatarRingStyle = (conversation: CustomerConversation) => {
  const color = String(memberTier(conversation)?.color || '').trim()
  return color ? { borderColor: color } : {}
}

const customerAvatarTierBadgeStyle = (conversation: CustomerConversation) => {
  const color = String(memberTier(conversation)?.color || '#9a6800').trim()
  return { backgroundColor: color }
}

const emit = defineEmits<{
  (event: 'select', conversation: CustomerConversation): void
  (event: 'archive', conversation: CustomerConversation): void
  (event: 'restore', conversation: CustomerConversation): void
  (event: 'close-and-archive', conversation: CustomerConversation): void
  (event: 'resolve', conversation: CustomerConversation): void
  (event: 'reopen', conversation: CustomerConversation): void
  (event: 'toggle-selection', conversation: CustomerConversation, selected: boolean): void
  (event: 'toggle-page-selection', conversations: CustomerConversation[], selected: boolean): void
  (event: 'bulk-archive'): void
  (event: 'change-page', page: number): void
}>()

const normalizeConversationID = (id: string | number): string => String(id)
const selectedConversationIDSet = computed(() => new Set(props.selectedConversationIds.map(normalizeConversationID)))
const selectableConversations = computed(() => props.conversations.filter((conversation) => !conversation.inbox_archived))
const selectedOnPageCount = computed(() => selectableConversations.value.filter((conversation) => selectedConversationIDSet.value.has(normalizeConversationID(conversation.id))).length)
const pageSelectionState = computed(() => {
  if (selectableConversations.value.length === 0 || selectedOnPageCount.value === 0) return false
  return selectedOnPageCount.value === selectableConversations.value.length ? true : 'indeterminate'
})

const isConversationSelected = (id: string | number): boolean => selectedConversationIDSet.value.has(normalizeConversationID(id))
const lifecycleStatus = (conversation: CustomerConversation): string => String(conversation.status || '').trim().toLowerCase()
const canCloseConversation = (conversation: CustomerConversation): boolean => !['resolved', 'closed'].includes(lifecycleStatus(conversation))
const canResolveConversation = (conversation: CustomerConversation): boolean => ['open', 'in_progress', ''].includes(lifecycleStatus(conversation))
const canReopenConversation = (conversation: CustomerConversation): boolean => ['resolved', 'closed'].includes(lifecycleStatus(conversation))
</script>

