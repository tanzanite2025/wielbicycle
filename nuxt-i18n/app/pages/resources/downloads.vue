<template>
  <main class="downloads-page page-content-shell">
    <header class="downloads-page__header">
      <p class="downloads-page__eyebrow">{{ copy.eyebrow }}</p>
      <h1 class="downloads-page__title">{{ copy.title }}</h1>
      <p class="downloads-page__intro">{{ copy.intro }}</p>
    </header>

    <div class="downloads-page__toolbar">
      <label class="downloads-page__filter-label" for="download-category-filter">{{ copy.categoryLabel }}</label>
      <select id="download-category-filter" v-model="selectedCategory" class="downloads-page__select">
        <option value="">{{ copy.allCategories }}</option>
        <option v-for="category in categories" :key="category" :value="category">
          {{ category }}
        </option>
      </select>
    </div>

    <p v-if="pending" class="downloads-page__state">{{ copy.loading }}</p>
    <p v-else-if="error" class="downloads-page__state downloads-page__state--error">{{ copy.error }}</p>
    <p v-else-if="filteredDocuments.length === 0" class="downloads-page__state">{{ copy.empty }}</p>

    <section v-else class="downloads-page__grid" :aria-label="copy.listLabel">
      <article v-for="document in filteredDocuments" :key="document.id" class="downloads-page__card">
        <div class="downloads-page__card-topline">
          <span class="downloads-page__category">{{ document.category }}</span>
          <span v-if="document.version" class="downloads-page__version">{{ document.version }}</span>
        </div>
        <h2 class="downloads-page__card-title">{{ document.title }}</h2>
        <p v-if="document.summary" class="downloads-page__card-summary">{{ document.summary }}</p>
        <p v-if="document.applicable_scope" class="downloads-page__card-scope">{{ document.applicable_scope }}</p>
        <a
          class="downloads-page__download-link"
          :href="buildDownloadURL(document.id)"
          target="_blank"
          rel="noopener"
          download
        >
          <span>{{ copy.download }}</span>
          <span aria-hidden="true">↓</span>
        </a>
      </article>
    </section>
  </main>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { definePageMeta, useAsyncData, useHead, useI18n } from '#imports'
import { useApiRequest } from '~/composables/useApiRequest'

interface PublicDownloadDocument {
  id: number
  title: string
  summary: string
  category: string
  locale: string
  version: string
  applicable_scope: string
  updated_at: string
}

interface PublicDownloadDocumentsResponse {
  data: PublicDownloadDocument[]
  total: number
  page: number
  page_size: number
  total_pages: number
}

definePageMeta({
  primaryMegaNavCard: {
    "id": "downloads",
    "description": "Product catalogs, specifications, installation instructions, and technical documents.",
    "icon": "lucide:file-down",
    "size": "standard",
    "accent": "emerald"
  },
  layout: 'products',
  footerLabelKey: 'resourcesDownloads.navLabel',
  footerLabelFallback: 'Downloads',
})

const { locale } = useI18n()
const { baseURL, request } = useApiRequest()
const selectedCategory = ref('')
const localeCode = computed(() => String(locale.value || 'en').replace('-', '_'))

const copy = computed(() => {
  if (localeCode.value.toLowerCase() === 'zh_cn') {
    return {
      eyebrow: 'Resources',
      title: '资料下载',
      intro: '下载由我们发布的产品目录、规格书、安装说明和技术资料。',
      categoryLabel: '资料分类',
      allCategories: '全部资料',
      loading: '正在加载资料。',
      error: '资料暂时无法加载，请稍后重试。',
      empty: '当前没有已发布的资料。',
      listLabel: '可下载资料',
      download: '下载 PDF',
    }
  }
  return {
    eyebrow: 'Resources',
    title: 'Downloads',
    intro: 'Download product catalogs, specifications, installation instructions, and technical documents published by our team.',
    categoryLabel: 'Category',
    allCategories: 'All documents',
    loading: 'Loading documents.',
    error: 'Documents are temporarily unavailable. Please try again later.',
    empty: 'No published documents are available.',
    listLabel: 'Downloadable documents',
    download: 'Download PDF',
  }
})

const { data, pending, error } = await useAsyncData<PublicDownloadDocumentsResponse>(
  `public-download-documents-${localeCode.value}`,
  () => request<PublicDownloadDocumentsResponse>('/content/downloads', {
    params: { locale: localeCode.value, page: 1, page_size: 100 },
  }),
  { watch: [localeCode] },
)

const documents = computed(() => data.value?.data || [])
const categories = computed(() => [...new Set(documents.value.map(document => document.category).filter(Boolean))])
const filteredDocuments = computed(() => selectedCategory.value
  ? documents.value.filter(document => document.category === selectedCategory.value)
  : documents.value)

const buildDownloadURL = (documentID: number) => `${baseURL}/content/downloads/${documentID}/file`

useHead(() => ({
  title: copy.value.title,
  meta: [{ name: 'description', content: copy.value.intro }],
}))
</script>

<style scoped>
.downloads-page {
  padding: 2rem 0 4rem;
}

.downloads-page__header {
  max-width: 48rem;
  margin-bottom: 2rem;
}

.downloads-page__eyebrow {
  margin: 0 0 0.5rem;
  color: var(--tz-text-accent, #047857);
  font-size: 0.78rem;
  font-weight: 700;
  letter-spacing: 0.12em;
  text-transform: uppercase;
}

.downloads-page__title {
  margin: 0;
  color: var(--tz-text-primary);
  font-size: clamp(2rem, 4vw, 3.25rem);
  line-height: 1.1;
}

.downloads-page__intro {
  margin: 1rem 0 0;
  color: var(--tz-text-secondary);
  font-size: 1rem;
  line-height: 1.7;
}

.downloads-page__toolbar {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  margin-bottom: 1.25rem;
}

.downloads-page__filter-label {
  color: var(--tz-text-secondary);
  font-size: 0.9rem;
  font-weight: 600;
}

.downloads-page__select {
  min-width: 12rem;
  padding: 0.65rem 0.8rem;
  border: 1px solid var(--tz-border-strong, #cbd5e1);
  border-radius: 0.7rem;
  background: var(--tz-card-surface, #fff);
  color: var(--tz-text-primary);
}

.downloads-page__grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 1rem;
}

.downloads-page__card {
  display: flex;
  min-height: 15rem;
  flex-direction: column;
  padding: 1.25rem;
  border: 1px solid var(--tz-border-strong, #dbe3ec);
  border-radius: 1rem;
  background: var(--tz-card-surface, #fff);
  box-shadow: 0 12px 30px -24px rgb(15 23 42 / 0.35);
}

.downloads-page__card-topline {
  display: flex;
  justify-content: space-between;
  gap: 0.75rem;
  color: var(--tz-text-secondary);
  font-size: 0.78rem;
}

.downloads-page__category {
  color: var(--tz-text-accent, #047857);
  font-weight: 700;
}

.downloads-page__card-title {
  margin: 1rem 0 0;
  color: var(--tz-text-primary);
  font-size: 1.15rem;
  line-height: 1.35;
}

.downloads-page__card-summary,
.downloads-page__card-scope {
  margin: 0.7rem 0 0;
  color: var(--tz-text-secondary);
  font-size: 0.9rem;
  line-height: 1.55;
}

.downloads-page__card-scope {
  font-size: 0.82rem;
}

.downloads-page__download-link {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  margin-top: auto;
  padding-top: 1.25rem;
  color: var(--tz-text-accent, #047857);
  font-size: 0.9rem;
  font-weight: 700;
  text-decoration: none;
}

.downloads-page__download-link:hover {
  color: var(--tz-text-accent-hover, #065f46);
}

.downloads-page__state {
  padding: 2rem 0;
  color: var(--tz-text-secondary);
}

.downloads-page__state--error {
  color: #b91c1c;
}

@media (max-width: 900px) {
  .downloads-page__grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 640px) {
  .downloads-page {
    padding-inline: 1rem;
  }

  .downloads-page__toolbar {
    align-items: stretch;
    flex-direction: column;
  }

  .downloads-page__select {
    width: 100%;
  }

  .downloads-page__grid {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
