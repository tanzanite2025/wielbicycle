<template>
  <HomeWheelsetBuildsImageCollection
    :collection-key="HOME_WHEELSET_BUILDS_SHOWCASE_KEY"
    :title="t('home.wheelsetBuildShowcase.title')"
    :description="t('home.wheelsetBuildShowcase.description')"
    :maximum-visible-items="HOME_WHEELSET_BUILDS_SHOWCASE_MAXIMUM_ITEM_COUNT"
  />
</template>

<script setup lang="ts">
import { watch } from 'vue'
import { useI18n } from '#imports'
import HomeWheelsetBuildsImageCollection from '~/components/visual-showcase/HomeWheelsetBuildsImageCollection.vue'
import { usePageMessages } from '~/composables/usePageMessages'
import {
  HOME_WHEELSET_BUILDS_SHOWCASE_KEY,
  HOME_WHEELSET_BUILDS_SHOWCASE_MAXIMUM_ITEM_COUNT,
} from '~/utils/visualShowcaseCollectionDefinitions'

const { locale, t } = useI18n()
const { loadPageMessages } = usePageMessages('home')
await loadPageMessages(locale.value)
watch(locale, nextLocale => { void loadPageMessages(nextLocale) })
</script>
