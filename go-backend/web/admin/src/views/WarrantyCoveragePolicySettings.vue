<template>
  <EditableStorefrontPolicySettingsPage
    :policy-api="warrantyCoveragePolicyApi"
    navigation-label-key="nav.policies-warranty-coverage"
    policy-label-namespace="warrantyCoveragePolicy"
    section-anchor-prefix="warranty-coverage-"
    translation-start-label-key="warrantyCoveragePolicy.translateChinesePolicy"
    translation-review-title-label-key="warrantyCoveragePolicy.translationPreviewTitle"
  />
</template>

<script setup lang="ts">
import { warrantyCoveragePolicyApi } from '@/api/warrantyCoveragePolicy'
import EditableStorefrontPolicySettingsPage from '@/components/admin/settings/EditableStorefrontPolicySettingsPage.vue'
</script>
