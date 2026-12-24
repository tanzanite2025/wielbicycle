<template>
  <SEOSettingsEditor
    title="SEO / 首页"
    description="设置首页浏览器标题、搜索摘要及分享标题和描述。"
    section-title="首页标题与描述"
    page-route="/"
    :api="seoHomeApi"
  />
</template>

<script setup lang="ts">
import SEOSettingsEditor from '@/components/admin/seo/SEOSettingsEditor.vue'
import { seoHomeApi } from '@/modules/seo/home'
</script>
