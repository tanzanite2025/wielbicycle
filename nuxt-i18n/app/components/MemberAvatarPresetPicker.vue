<template>
  <Teleport to="body">
    <Transition name="member-avatar-picker">
      <div
        v-if="modelValue"
        class="member-avatar-picker fixed inset-0 z-[11000] flex items-center justify-center bg-slate-950/55 p-4 backdrop-blur-sm"
        @click.self="closePicker"
      >
        <section
          class="member-avatar-picker__dialog w-full max-w-lg overflow-hidden rounded-3xl border border-slate-200 bg-white shadow-2xl"
          role="dialog"
          aria-modal="true"
          :aria-label="copy.title"
        >
          <header class="flex items-start justify-between gap-4 border-b border-slate-100 px-5 py-4">
            <div>
              <h2 class="m-0 text-lg font-black text-slate-900">{{ copy.title }}</h2>
              <p class="mt-1 text-sm text-slate-500">{{ copy.description }}</p>
            </div>
            <button
              type="button"
              class="rounded-full px-3 py-1 text-sm font-bold text-slate-500 hover:bg-slate-100"
              :aria-label="copy.close"
              @click="closePicker"
            >
              {{ copy.close }}
            </button>
          </header>

          <div class="max-h-[62vh] overflow-y-auto px-5 py-4">
            <div v-if="loading" class="py-10 text-center text-sm text-slate-500" role="status">
              {{ copy.loading }}
            </div>
            <div v-else-if="presets.length" class="grid grid-cols-4 gap-4 sm:grid-cols-5">
              <button
                v-for="preset in presets"
                :key="preset"
                type="button"
                class="flex flex-col items-center gap-2 rounded-2xl border p-2 transition-colors"
                :class="selectedPreset === preset ? 'border-emerald-600 bg-emerald-50' : 'border-slate-200 hover:border-emerald-400'"
                :aria-pressed="selectedPreset === preset"
                :aria-label="copy.selectAvatar(preset)"
                @click="selectedPreset = preset"
              >
                <MembershipTierMemberAvatar
                  :avatar="`${memberAvatarPresetURLPrefix}${preset}`"
                  :display-name="displayName"
                  :level-name="levelName"
                  :size="64"
                />
                <span class="max-w-full truncate text-[11px] font-semibold text-slate-600">{{ preset }}</span>
              </button>
            </div>
            <p v-else class="rounded-2xl bg-slate-50 px-4 py-6 text-center text-sm leading-6 text-slate-600">
              {{ copy.empty }}
            </p>
            <p v-if="errorMessage" class="mt-3 rounded-xl bg-rose-50 px-3 py-2 text-sm text-rose-700" role="alert">
              {{ errorMessage }}
            </p>
          </div>

          <footer class="flex flex-wrap items-center justify-between gap-3 border-t border-slate-100 px-5 py-4">
            <button
              type="button"
              class="rounded-full px-3 py-2 text-sm font-bold text-slate-600 hover:bg-slate-100 disabled:opacity-50"
              :disabled="saving || !avatar"
              @click="saveAvatar('')"
            >
              {{ copy.remove }}
            </button>
            <div class="flex gap-2">
              <button
                type="button"
                class="rounded-full border border-slate-200 px-4 py-2 text-sm font-bold text-slate-700 hover:bg-slate-50"
                @click="closePicker"
              >
                {{ copy.cancel }}
              </button>
              <button
                type="button"
                class="rounded-full bg-emerald-700 px-4 py-2 text-sm font-bold text-white hover:bg-emerald-800 disabled:cursor-wait disabled:opacity-60"
                :disabled="saving || !selectedPreset"
                @click="saveAvatar(`${memberAvatarPresetURLPrefix}${selectedPreset}`)"
              >
                {{ saving ? copy.saving : copy.save }}
              </button>
            </div>
          </footer>
        </section>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from '#imports'
import MembershipTierMemberAvatar from '~/components/MembershipTierMemberAvatar.vue'
import { useAuth } from '~/composables/useAuth'
import { isSimplifiedChineseStorefrontLocale } from '~/utils/storefrontLocales'

const props = withDefaults(defineProps<{
  modelValue: boolean
  avatar?: string
  displayName?: string
  levelName?: string | number
}>(), {
  avatar: '',
  displayName: '',
  levelName: '',
})

const emit = defineEmits<{
  'update:modelValue': [value: boolean]
}>()

const { locale } = useI18n()
const auth = useAuth()
const memberAvatarPresetURLPrefix = '/member-avatar-presets/'
const presets = ref<string[]>([])
const selectedPreset = ref('')
const loading = ref(false)
const saving = ref(false)
const errorMessage = ref('')

const copy = computed(() => {
  if (isSimplifiedChineseStorefrontLocale(locale.value)) {
    return {
      title: '选择会员头像',
      description: '选择一张预置头像，会员等级会显示在头像边缘。',
      close: '关闭',
      loading: '正在读取头像…',
      empty: '目前还没有预置头像。把 JPG、PNG、WebP 或 AVIF 图片放入 nuxt-i18n/public/member-avatar-presets，然后重启开发服务或重新构建。',
      remove: '移除当前头像',
      cancel: '取消',
      save: '保存头像',
      saving: '正在保存…',
      selectAvatar: (fileName: string) => `选择头像 ${fileName}`,
      loadError: '无法读取预置头像清单。',
      saveError: '头像保存失败，请稍后重试。',
    }
  }

  return {
    title: 'Choose a member avatar',
    description: 'Choose a preset image. Your membership level appears on its edge.',
    close: 'Close',
    loading: 'Loading avatars…',
    empty: 'No preset avatars are available yet. Add JPG, PNG, WebP, or AVIF images to nuxt-i18n/public/member-avatar-presets, then restart the development server or rebuild.',
    remove: 'Remove current avatar',
    cancel: 'Cancel',
    save: 'Save avatar',
    saving: 'Saving…',
    selectAvatar: (fileName: string) => `Select avatar ${fileName}`,
    loadError: 'Could not load the avatar list.',
    saveError: 'Could not save your avatar. Try again.',
  }
})

const displayName = computed(() => props.displayName || 'Member')
const levelName = computed(() => props.levelName || '')

const selectCurrentMemberAvatarPreset = () => {
  const selectedAvatar = String(props.avatar || '')
  selectedPreset.value = selectedAvatar.startsWith(memberAvatarPresetURLPrefix)
    ? selectedAvatar.slice(memberAvatarPresetURLPrefix.length)
    : ''
}

const loadMemberAvatarPresets = async () => {
  if (loading.value || presets.value.length) return
  loading.value = true
  errorMessage.value = ''
  try {
    const manifest = await $fetch<{ avatars?: unknown[] }>(`${memberAvatarPresetURLPrefix}member-avatar-presets-manifest.json`)
    presets.value = (Array.isArray(manifest.avatars) ? manifest.avatars : [])
      .map(fileName => String(fileName || '').trim())
      .filter(fileName => /^[A-Za-z0-9][A-Za-z0-9._-]{0,79}\.(avif|jpeg|jpg|png|webp)$/i.test(fileName))
    selectCurrentMemberAvatarPreset()
    if (!presets.value.includes(selectedPreset.value)) selectedPreset.value = ''
  } catch {
    errorMessage.value = copy.value.loadError
  } finally {
    loading.value = false
  }
}

const closePicker = () => {
  emit('update:modelValue', false)
}

const saveAvatar = async (avatar: string) => {
  if (saving.value) return
  saving.value = true
  errorMessage.value = ''
  try {
    await auth.updateAvatar(avatar)
    closePicker()
  } catch {
    errorMessage.value = copy.value.saveError
  } finally {
    saving.value = false
  }
}

watch(() => props.modelValue, (isOpen) => {
  if (!isOpen) return
  selectCurrentMemberAvatarPreset()
  void loadMemberAvatarPresets()
}, { immediate: true })
</script>

<style scoped>
.member-avatar-picker-enter-active,
.member-avatar-picker-leave-active {
  transition: opacity 0.18s ease, transform 0.18s ease;
}

.member-avatar-picker-enter-from,
.member-avatar-picker-leave-to {
  opacity: 0;
}

.member-avatar-picker-enter-from .member-avatar-picker__dialog,
.member-avatar-picker-leave-to .member-avatar-picker__dialog {
  transform: translateY(0.5rem) scale(0.98);
}

.member-avatar-picker__dialog {
  transition: transform 0.18s ease;
}
</style>
