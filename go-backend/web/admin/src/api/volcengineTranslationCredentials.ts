import axios from '@/utils/axios'
import { requireApiObject, unwrapApiPayload } from '@/utils/apiResponse'

const credentialEndpoint = '/api/admin/services/volcengine-translation/credentials'

interface VolcengineTranslationCredentialStatus {
  source: 'unconfigured' | 'server' | 'admin'
  updatedAt?: string
}

function readVolcengineTranslationCredentialStatus(response: unknown): VolcengineTranslationCredentialStatus {
  const status = requireApiObject(unwrapApiPayload(response, credentialEndpoint), credentialEndpoint)
  if (status.source !== 'admin' && status.source !== 'server' && status.source !== 'unconfigured') {
    throw new Error('无法识别火山引擎翻译凭据状态')
  }
  return {
    source: status.source,
    updatedAt: typeof status.updated_at === 'string' ? status.updated_at : undefined,
  }
}

export async function getVolcengineTranslationCredentialStatus(): Promise<VolcengineTranslationCredentialStatus> {
  return readVolcengineTranslationCredentialStatus(await axios.get(credentialEndpoint, { suppressGlobalErrorToast: true }))
}

export async function replaceVolcengineTranslationCredentials(accessKeyID: string, secretAccessKey: string): Promise<VolcengineTranslationCredentialStatus> {
  const response = await axios.put(credentialEndpoint, {
    access_key_id: accessKeyID,
    secret_access_key: secretAccessKey,
  }, { suppressGlobalErrorToast: true })
  return readVolcengineTranslationCredentialStatus(response)
}
