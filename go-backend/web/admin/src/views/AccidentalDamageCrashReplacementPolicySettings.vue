<template>
  <EditableStorefrontPolicySettingsPage
    :policy-api="accidentalDamageCrashReplacementPolicyApi"
    navigation-label-key="nav.policies-accidental-damage-crash-replacement"
    policy-label-namespace="accidentalDamageCrashReplacementPolicy"
    section-anchor-prefix="crash-replacement-"
  />
</template>

<script setup lang="ts">
import { accidentalDamageCrashReplacementPolicyApi } from '@/api/accidentalDamageCrashReplacementPolicy'
import EditableStorefrontPolicySettingsPage from '@/components/admin/settings/EditableStorefrontPolicySettingsPage.vue'
</script>
