<template>
  <VisualShowcaseCollectionEditor
    :collection-key="HOME_WHEELSET_BUILDS_SHOWCASE_COLLECTION_KEY"
    :title="t('homeWheelsetBuildsShowcase.pageTitle')"
    :description="t('homeWheelsetBuildsShowcase.pageDescription')"
    :maximum-item-count="HOME_WHEELSET_BUILDS_SHOWCASE_MAXIMUM_ITEM_COUNT"
    :upload-spec-code="HOME_WHEELSET_BUILDS_SHOWCASE_UPLOAD_SPEC_CODE"
    :recommended-image-width="HOME_WHEELSET_BUILDS_SHOWCASE_IMAGE_DIMENSION"
    :recommended-image-height="HOME_WHEELSET_BUILDS_SHOWCASE_IMAGE_DIMENSION"
    :image-aspect-ratio-width="1"
    :image-aspect-ratio-height="1"
  />
</template>

<script setup lang="ts">
import { useAdminI18n } from '@/i18n'
import {
  HOME_WHEELSET_BUILDS_SHOWCASE_COLLECTION_KEY,
  HOME_WHEELSET_BUILDS_SHOWCASE_IMAGE_DIMENSION,
  HOME_WHEELSET_BUILDS_SHOWCASE_MAXIMUM_ITEM_COUNT,
  HOME_WHEELSET_BUILDS_SHOWCASE_UPLOAD_SPEC_CODE,
} from '@/modules/visual-showcase/homeWheelsetBuildsShowcaseDefinition'

const { t } = useAdminI18n()
</script>
