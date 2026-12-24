<template>
  <div v-if="questions?.length || error" class="mt-1 w-[85%] divide-y rounded-xl border tz-border-subtle tz-surface-muted px-3 text-sm tz-text-primary md:w-[76%]" dir="auto">
    <details v-for="faq in questions" :key="faq.id">
      <summary class="cursor-pointer break-words py-2 font-semibold">{{ faq.question }}</summary>
      <FaqAnswerContent class="break-words pb-3" :answer="faq.answer" :image-url="faq.answer_image_url" :image-alt="faq.answer_image_alt" />
    </details>
    <button v-if="error" type="button" class="py-2" @click="refresh()">{{ t('faq.ui.loadFailed') }} · {{ t('common.retry') }}</button>
  </div>
</template>

<script setup lang="ts">
import FaqAnswerContent from '~/components/FaqAnswerContent.vue'
import { ApiRequestError, useApiRequest } from '~/composables/useApiRequest'

interface PublishedWebsiteFaq {
  id: number
  locale: string
  question: string
  answer: string
  answer_image_url?: string
  answer_image_alt?: string
}

const props = defineProps<{ faqIds: string[]; messageLocale: string }>()
const { t } = useI18n()
const { request } = useApiRequest()
const { data: questions, error, refresh } = useAsyncData(
  () => 'welcome-website-faqs-' + props.messageLocale + '-' + props.faqIds.join(','),
  async () => {
    const items = await Promise.all(props.faqIds.map(async id => {
      try {
        const faq = await request<PublishedWebsiteFaq>('/content/faqs/' + encodeURIComponent(id))
        return faq.locale === props.messageLocale ? faq : null
      } catch (error) {
        if (error instanceof ApiRequestError && error.status === 404) return null
        throw error
      }
    }))
    return items.filter((faq): faq is PublishedWebsiteFaq => faq !== null)
  },
)
</script>
