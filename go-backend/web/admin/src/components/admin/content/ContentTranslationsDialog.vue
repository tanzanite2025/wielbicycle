<template>
  <Dialog :open="open" @update:open="emit('update:open', $event)">
    <DialogContent size="md" class="max-h-[85dvh] overflow-y-auto">
      <DialogHeader>
        <DialogTitle>{{ t('contentManagement.translations.title') }}</DialogTitle>
        <DialogDescription v-if="currentPost">
          {{ currentPost.title }} · {{ localeName(currentPost.locale) }}
        </DialogDescription>
      </DialogHeader>

      <div class="relative min-h-32 overflow-x-auto rounded-lg border">
        <div v-if="translationsLoading" class="absolute inset-0 z-10 flex items-center justify-center bg-background/80">
          <LoaderCircle class="size-5 animate-spin text-primary" :aria-label="t('contentManagement.translations.loading')" />
        </div>
        <Table class="min-w-[520px]">
          <TableHeader>
            <TableRow>
              <TableHead class="w-24">{{ t('contentManagement.filters.language') }}</TableHead>
              <TableHead>{{ t('contentManagement.table.title') }}</TableHead>
              <TableHead class="w-24">{{ t('contentManagement.filters.status') }}</TableHead>
              <TableHead class="w-16 text-right">{{ t('contentManagement.table.actions') }}</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableEmpty v-if="!translationsLoading && translations.length === 0" :colspan="4">{{ t('contentManagement.translations.empty') }}</TableEmpty>
            <TableRow v-for="translation in translations" :key="translation.id">
              <TableCell>{{ localeName(translation.locale) }}</TableCell>
              <TableCell class="font-medium">{{ translation.title }}</TableCell>
              <TableCell>
                <AdminStatusBadge :tone="statusTone(translation.status)">
                  {{ getStatusName(translation.status) }}
                </AdminStatusBadge>
              </TableCell>
              <TableCell class="text-right">
                <Button variant="ghost" size="icon" :aria-label="t('contentManagement.translations.edit', { title: translation.title })" @click="emit('edit', translation)">
                  <Pencil class="size-4" />
                </Button>
              </TableCell>
            </TableRow>
          </TableBody>
        </Table>
      </div>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { LoaderCircle, Pencil } from '@lucide/vue'
import AdminStatusBadge from '@/components/admin/AdminStatusBadge.vue'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Table, TableBody, TableCell, TableEmpty, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import type { ContentLabelResolver, ContentPost, ContentToneResolver } from '@/modules/content/contentTypes'
import { useAdminI18n } from '@/i18n'

const { t } = useAdminI18n()

withDefaults(defineProps<{
  open?: boolean
  currentPost?: ContentPost | null
  translationsLoading?: boolean
  translations?: ContentPost[]
  localeName: ContentLabelResolver
  statusTone: ContentToneResolver
  getStatusName: ContentLabelResolver
}>(), {
  open: false,
  currentPost: null,
  translationsLoading: false,
  translations: () => []
})

const emit = defineEmits<{
  (event: 'update:open', value: boolean): void
  (event: 'edit', translation: ContentPost): void
}>()
</script>

