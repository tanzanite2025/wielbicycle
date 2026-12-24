<template>
  <div class="space-y-4">
    <AdminPageHeader title="火山引擎翻译" description="管理首页 SEO 翻译预览使用的机器翻译凭据。" />
    <section class="max-w-2xl space-y-5 rounded-xl border bg-card p-6">
      <div>
        <h2 class="text-lg font-semibold">文本翻译凭据</h2>
        <p role="status" class="mt-1 text-sm text-muted-foreground">
          <template v-if="loading">正在读取凭据状态…</template>
          <template v-else-if="status">
            {{ sourceLabels[status.source] }}
            <span v-if="status.updatedAt"> · 上次更新 {{ new Date(status.updatedAt).toLocaleString() }}</span>
          </template>
        </p>
      </div>
      <p v-if="errorMessage" role="alert" class="text-sm text-destructive">{{ errorMessage }}</p>
      <Button v-if="!status && !loading" variant="outline" @click="loadCredentialStatus">重新读取</Button>
      <form v-if="status && canManage" class="space-y-4" @submit.prevent="saveTranslationCredentials">
        <div class="space-y-2">
          <label for="volcengine-access-key-id" class="text-sm font-medium">Access Key ID</label>
          <Input id="volcengine-access-key-id" v-model="accessKeyID" type="password" autocomplete="new-password" aria-describedby="volcengine-access-key-id-help" :disabled="saving" required />
          <p id="volcengine-access-key-id-help" class="text-sm text-muted-foreground">在火山引擎「访问控制 → 访问密钥」复制以 AKLT 开头的长期密钥 ID。</p>
        </div>
        <div class="space-y-2">
          <label for="volcengine-secret-access-key" class="text-sm font-medium">Secret Access Key</label>
          <Input id="volcengine-secret-access-key" v-model="secretAccessKey" type="password" autocomplete="new-password" aria-describedby="volcengine-secret-access-key-help" :disabled="saving" required />
          <p id="volcengine-secret-access-key-help" class="text-sm text-muted-foreground">粘贴同一组 Secret Access Key 的完整值，保留末尾的等号。</p>
        </div>
        <p class="text-sm text-muted-foreground">两项一起保存，从下一次翻译请求起生效。</p>
        <Button type="submit" :disabled="saving || !accessKeyID.trim() || !secretAccessKey.trim()">
          {{ saving ? '正在保存…' : status.source === 'unconfigured' ? '保存凭据' : '更换凭据' }}
        </Button>
        <p v-if="saved" role="status" class="text-sm">凭据已保存。</p>
      </form>
    </section>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { isAxiosError } from 'axios'
import AdminPageHeader from '@/components/admin/AdminPageHeader.vue'
import { Input } from '@/components/ui/input'
import { Button } from '@/components/ui/button'
import { useAuthStore } from '@/stores/auth'
import { getVolcengineTranslationCredentialStatus, replaceVolcengineTranslationCredentials } from '@/api/volcengineTranslationCredentials'

const auth = useAuthStore()
const canManage = computed(() => auth.hasPermission('services:manage'))
const sourceLabels = { unconfigured: '尚未配置火山引擎凭据', server: '当前使用服务器配置的凭据', admin: '当前使用后台保存的凭据' }
const status = ref<Awaited<ReturnType<typeof getVolcengineTranslationCredentialStatus>>>()
const accessKeyID = ref('')
const secretAccessKey = ref('')
const loading = ref(true)
const saving = ref(false)
const saved = ref(false)
const errorMessage = ref('')

async function loadCredentialStatus() {
  loading.value = true
  errorMessage.value = ''
  try {
    status.value = await getVolcengineTranslationCredentialStatus()
  } catch {
    errorMessage.value = '读取火山引擎翻译凭据状态失败，请重试。'
  } finally {
    loading.value = false
  }
}

async function saveTranslationCredentials() {
  if (!canManage.value || saving.value || !accessKeyID.value.trim() || !secretAccessKey.value.trim()) return
  saving.value = true
  saved.value = false
  errorMessage.value = ''
  try {
    status.value = await replaceVolcengineTranslationCredentials(accessKeyID.value.trim(), secretAccessKey.value.trim())
    accessKeyID.value = ''
    secretAccessKey.value = ''
    saved.value = true
  } catch (error) {
    errorMessage.value = (isAxiosError(error) && error.response?.data?.error) || '保存凭据失败，请重试。'
  } finally {
    saving.value = false
  }
}

onMounted(loadCredentialStatus)
</script>
