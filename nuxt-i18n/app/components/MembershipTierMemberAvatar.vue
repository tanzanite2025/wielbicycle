<template>
  <span
    class="membership-member-avatar"
    :class="[`membership-member-avatar--${tierColor}`]"
    :style="avatarStyle"
    role="img"
    :aria-label="accessibleLabel"
  >
    <img
      v-if="avatarSource && imageAvailable"
      :src="avatarSource"
      alt=""
      class="membership-member-avatar__image"
      loading="lazy"
      @error="imageAvailable = false"
    >
    <span v-else class="membership-member-avatar__fallback" aria-hidden="true">
      {{ fallbackInitial }}
    </span>
    <span
      v-if="showTierBadge && tierName"
      class="membership-member-avatar__tier"
      :title="tierName"
      aria-hidden="true"
    >
      {{ tierBadgeLabel }}
    </span>
  </span>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'

const props = withDefaults(defineProps<{
  avatar?: string | null
  displayName?: string
  levelName?: string | number | null
  size?: number
  showTierBadge?: boolean
}>(), {
  avatar: '',
  displayName: '',
  levelName: '',
  size: 48,
  showTierBadge: true,
})

const imageAvailable = ref(true)
const memberAvatarPresetURLPrefix = '/member-avatar-presets/'

const avatarSource = computed(() => {
  const value = String(props.avatar || '').trim()
  if (value.startsWith(memberAvatarPresetURLPrefix)) return value
  if (/^https?:\/\//i.test(value)) return value
  return ''
})

const tierName = computed(() => {
  const value = String(props.levelName || '').trim()
  return value && value !== '—' ? value : ''
})

const fallbackInitial = computed(() => {
  const name = String(props.displayName || '').trim()
  return Array.from(name)[0] || '•'
})

const tierColor = computed(() => {
  if (!tierName.value) return 'default'
  const normalizedName = tierName.value.toLowerCase()
  if (/gold|金牌|黄金|金级/.test(normalizedName)) return 'gold'
  if (/silver|银牌|白银|银级/.test(normalizedName)) return 'silver'
  if (/bronze|铜牌|青铜|铜级/.test(normalizedName)) return 'bronze'
  if (/diamond|platinum|铂金|钻石/.test(normalizedName)) return 'diamond'
  return 'member'
})

const tierBadgeLabel = computed(() => {
  if (props.size < 56) {
    return Array.from(tierName.value)[0] || '•'
  }
  return tierName.value.length > 8 ? `${tierName.value.slice(0, 7)}…` : tierName.value
})

const avatarStyle = computed(() => ({
  width: `${props.size}px`,
  height: `${props.size}px`,
  '--membership-avatar-size': `${props.size}px`,
  '--membership-avatar-badge-font-size': `${Math.max(8, Math.round(props.size * 0.12))}px`,
}))

const accessibleLabel = computed(() => {
  const name = String(props.displayName || '').trim()
  return [name, tierName.value].filter(Boolean).join(', ') || 'Member avatar'
})

watch(avatarSource, () => {
  imageAvailable.value = true
})
</script>

<style scoped>
.membership-member-avatar {
  position: relative;
  display: inline-flex;
  flex: 0 0 auto;
  align-items: center;
  justify-content: center;
  overflow: visible;
  border-radius: 9999px;
  background: #e8eef3;
  box-shadow: 0 0 0 2px var(--membership-avatar-ring, #64748b);
}

.membership-member-avatar__image,
.membership-member-avatar__fallback {
  width: 100%;
  height: 100%;
  overflow: hidden;
  border: 2px solid #ffffff;
  border-radius: inherit;
}

.membership-member-avatar__image {
  object-fit: cover;
}

.membership-member-avatar__fallback {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(145deg, #e9f2f8, #c8d8e4);
  color: #28465b;
  font-size: calc(var(--membership-avatar-size) * 0.42);
  font-weight: 800;
  text-transform: uppercase;
}

.membership-member-avatar__tier {
  position: absolute;
  right: -0.4rem;
  bottom: -0.25rem;
  z-index: 1;
  display: inline-flex;
  min-width: 1.2rem;
  max-width: 5rem;
  min-height: 1.2rem;
  align-items: center;
  justify-content: center;
  overflow: hidden;
  border: 1px solid #ffffff;
  border-radius: 9999px;
  background: var(--membership-avatar-badge-background, #475569);
  color: #ffffff;
  padding: 0.1rem 0.32rem;
  font-size: var(--membership-avatar-badge-font-size);
  font-weight: 900;
  line-height: 1;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.membership-member-avatar--gold {
  --membership-avatar-ring: #d59b23;
  --membership-avatar-badge-background: #9a6800;
}

.membership-member-avatar--silver {
  --membership-avatar-ring: #8293a5;
  --membership-avatar-badge-background: #5b6b7b;
}

.membership-member-avatar--bronze {
  --membership-avatar-ring: #b66d42;
  --membership-avatar-badge-background: #884a2a;
}

.membership-member-avatar--diamond {
  --membership-avatar-ring: #6b88d7;
  --membership-avatar-badge-background: #4059a3;
}

.membership-member-avatar--member {
  --membership-avatar-ring: #2d9675;
  --membership-avatar-badge-background: #14674e;
}

.membership-member-avatar--default {
  --membership-avatar-ring: #64748b;
  --membership-avatar-badge-background: #475569;
}
</style>
