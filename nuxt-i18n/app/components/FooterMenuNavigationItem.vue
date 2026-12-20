<template>
  <li
    class="footer-menu-navigation-item"
    :class="{
      'footer-menu-navigation-item--has-children': item.children?.length,
      'footer-menu-navigation-item--mobile-drilldown': props.mobileNavigationDrilldown,
    }"
  >
    <template v-if="props.mobileNavigationDrilldown">
      <div class="footer-menu-navigation-item__mobile-row">
        <NuxtLink
          v-if="item.to && !item.external"
          :id="navigationItemLabelId"
          class="footer-menu-navigation-item__link"
          :to="localizedFooterNavigationItemTo(item.to)"
          @click="emit('navigate')"
        >
          <span class="footer-menu-navigation-item__link-copy">
            <span>{{ footerNavigationItemDisplayLabel }}</span>
            <span v-if="footerNavigationItemBadge" class="footer-menu-navigation-item__badge">
              {{ footerNavigationItemBadge }}
            </span>
          </span>
          <Icon v-if="!hasChildren" name="lucide:arrow-right" aria-hidden="true" />
        </NuxtLink>
        <a
          v-else-if="item.to && item.external"
          :id="navigationItemLabelId"
          class="footer-menu-navigation-item__link"
          :href="item.to"
          target="_blank"
          rel="noopener noreferrer"
          @click="emit('navigate')"
        >
          <span class="footer-menu-navigation-item__link-copy">
            <span>{{ footerNavigationItemDisplayLabel }}</span>
            <span v-if="footerNavigationItemBadge" class="footer-menu-navigation-item__badge">
              {{ footerNavigationItemBadge }}
            </span>
          </span>
          <Icon v-if="!hasChildren" name="lucide:arrow-right" aria-hidden="true" />
        </a>
        <button
          v-else-if="hasChildren"
          type="button"
          :id="navigationItemLabelId"
          class="footer-menu-navigation-item__mobile-expand"
          @click="emit('open-submenu', item)"
        >
          {{ footerNavigationItemDisplayLabel }}
          <Icon name="lucide:plus" aria-hidden="true" />
        </button>
        <span
          v-else
          :id="navigationItemLabelId"
          class="footer-menu-navigation-item__group-label"
        >
          <span>{{ footerNavigationItemDisplayLabel }}</span>
          <span v-if="footerNavigationItemBadge" class="footer-menu-navigation-item__badge">
            {{ footerNavigationItemBadge }}
          </span>
        </span>

        <button
          v-if="hasChildren && (item.to || item.external)"
          type="button"
          class="footer-menu-navigation-item__mobile-toggle"
          :aria-labelledby="navigationItemLabelId"
          :aria-label="`${footerNavigationItemDisplayLabel} ${t('header.mobilePrimaryNavigation.openSubmenu', 'Open submenu')}`"
          @click="emit('open-submenu', item)"
        >
          <Icon name="lucide:plus" aria-hidden="true" />
        </button>
      </div>
    </template>
    <template v-else>
      <NuxtLink
        v-if="item.to && !item.external"
        class="footer-menu-navigation-item__link"
        :to="localizedFooterNavigationItemTo(item.to)"
        @click="emit('navigate')"
      >
        <span class="footer-menu-navigation-item__link-copy">
          <span>{{ footerNavigationItemDisplayLabel }}</span>
          <span v-if="footerNavigationItemBadge" class="footer-menu-navigation-item__badge">
            {{ footerNavigationItemBadge }}
          </span>
        </span>
      </NuxtLink>
      <a
        v-else-if="item.to && item.external"
        class="footer-menu-navigation-item__link"
        :href="item.to"
        target="_blank"
        rel="noopener noreferrer"
        @click="emit('navigate')"
      >
        <span class="footer-menu-navigation-item__link-copy">
          <span>{{ footerNavigationItemDisplayLabel }}</span>
          <span v-if="footerNavigationItemBadge" class="footer-menu-navigation-item__badge">
            {{ footerNavigationItemBadge }}
          </span>
        </span>
      </a>
      <span
        v-else
        class="footer-menu-navigation-item__group-label"
      >
        <span>{{ footerNavigationItemDisplayLabel }}</span>
        <span v-if="footerNavigationItemBadge" class="footer-menu-navigation-item__badge">
          {{ footerNavigationItemBadge }}
        </span>
      </span>
    </template>

    <ul
      v-if="item.children?.length && !props.mobileNavigationDrilldown"
      class="footer-menu-navigation-item__children"
    >
      <FooterMenuNavigationItem
        v-for="(child, childIndex) in item.children"
        :key="getFooterMenuNavigationItemKey(child, childIndex)"
        :item="child"
        :mobile-navigation-drilldown="props.mobileNavigationDrilldown"
        :navigation-id="`${props.navigationId || 'footer-menu-item'}-child-${childIndex}`"
        @navigate="emit('navigate')"
      />
    </ul>
  </li>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n, useLocalePath } from '#imports'
import type { FooterNavigationItem } from '~/utils/footerMenus'

defineOptions({ name: 'FooterMenuNavigationItem' })

const props = defineProps<{
  item: FooterNavigationItem
  mobileNavigationDrilldown?: boolean
  navigationId?: string
}>()
const emit = defineEmits<{
  navigate: []
  'open-submenu': [item: FooterNavigationItem]
}>()

const localePath = useLocalePath()
const { t, te } = useI18n()
const hasChildren = computed(() => Boolean(props.item.children?.length))
const navigationItemLabelId = computed(() => `${props.navigationId || 'footer-menu-item'}-label`)
const footerNavigationItemDisplayLabel = computed(() => {
  const { labelKey, fallback } = props.item
  return labelKey && te(labelKey) ? t(labelKey) : fallback || labelKey || ''
})
const footerNavigationItemBadge = computed(() => {
  const { badgeKey, badgeFallback } = props.item
  return badgeKey && te(badgeKey) ? t(badgeKey) : badgeFallback || ''
})

const localizedFooterNavigationItemTo = (to: string) => {
  if (/^https?:\/\//i.test(to)) return to

  const hashIndex = to.indexOf('#')
  const withoutHash = hashIndex >= 0 ? to.slice(0, hashIndex) : to
  const hash = hashIndex >= 0 ? to.slice(hashIndex) : ''
  const queryIndex = withoutHash.indexOf('?')
  const path = queryIndex >= 0 ? withoutHash.slice(0, queryIndex) : withoutHash
  const query = queryIndex >= 0 ? withoutHash.slice(queryIndex) : ''

  return `${localePath(path || '/')}${query}${hash}`
}

const getFooterMenuNavigationItemKey = (
  item: FooterNavigationItem,
  index: number,
) => `${item.to || item.labelKey || item.fallback || 'group'}-${index}`
</script>

<style scoped>
.footer-menu-navigation-item {
  min-width: 0;
  margin: 0;
  padding: 0;
  list-style: none;
}

.footer-menu-navigation-item__link,
.footer-menu-navigation-item__group-label {
  font-size: 0.9rem;
  font-weight: 500;
  line-height: 1.45;
  color: var(--tz-text-secondary);
  text-decoration: none;
  display: inline-block;
  max-width: 100%;
  transition: color 0.2s ease, transform 0.2s ease;
}

.footer-menu-navigation-item__group-label {
  display: inline-flex;
  align-items: center;
  gap: 0.45rem;
  color: var(--tz-text-primary);
  font-weight: 700;
}

.footer-menu-navigation-item__link-copy {
  display: inline-flex;
  align-items: center;
  gap: 0.45rem;
}

.footer-menu-navigation-item__badge {
  display: inline-flex;
  flex: 0 0 auto;
  align-items: center;
  min-height: 1.2rem;
  padding: 0.12rem 0.4rem;
  border: 1px solid color-mix(in srgb, var(--tz-site-accent) 26%, transparent);
  border-radius: 999px;
  background: color-mix(in srgb, var(--tz-site-accent) 9%, transparent);
  color: var(--tz-site-accent);
  font-size: 0.62rem;
  font-weight: 750;
  line-height: 1.1;
  white-space: nowrap;
}

.footer-menu-navigation-item--has-children > .footer-menu-navigation-item__link {
  color: var(--tz-text-primary);
  font-weight: 650;
}

.footer-menu-navigation-item__link:hover,
.footer-menu-navigation-item__link:focus-visible {
  color: var(--tz-text-primary);
  transform: translateX(4px);
  text-shadow: none;
}

.footer-menu-navigation-item__children {
  display: flex;
  flex-direction: column;
  gap: 0.55rem;
  margin: 0.55rem 0 0;
  padding: 0;
  padding-inline-start: 0.85rem;
  border-inline-start: 1px solid var(--tz-border-subtle);
  list-style: none;
}

.footer-menu-navigation-item--mobile-drilldown > .footer-menu-navigation-item__mobile-row {
  display: flex;
  min-width: 0;
  min-height: 2.75rem;
  align-items: center;
  gap: 0.25rem;
}

.footer-menu-navigation-item--mobile-drilldown .footer-menu-navigation-item__link,
.footer-menu-navigation-item--mobile-drilldown .footer-menu-navigation-item__group-label {
  display: flex;
  width: 100%;
  max-width: 100%;
  min-width: 0;
  min-height: 2.75rem;
  flex: 1 1 auto;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  padding: 0.4rem 0;
  margin-inline-start: 0;
  padding-inline-start: 0;
  color: var(--tz-text-secondary);
  font-size: 0.9rem;
  font-weight: 500;
  line-height: 1.4;
  text-decoration: none;
}

.footer-menu-navigation-item--mobile-drilldown .footer-menu-navigation-item__link:hover,
.footer-menu-navigation-item--mobile-drilldown .footer-menu-navigation-item__link:focus-visible {
  color: var(--tz-text-primary);
  transform: none;
}

.footer-menu-navigation-item--mobile-drilldown .footer-menu-navigation-item__link > span {
  min-width: 0;
  overflow-wrap: anywhere;
}

.footer-menu-navigation-item--mobile-drilldown .footer-menu-navigation-item__link-copy {
  flex: 1 1 auto;
  justify-content: flex-start;
  min-width: 0;
}

.footer-menu-navigation-item--mobile-drilldown .footer-menu-navigation-item__link > :deep(svg) {
  width: 1rem;
  height: 1rem;
  flex: 0 0 auto;
}

.footer-menu-navigation-item__mobile-expand {
  display: flex;
  width: 100%;
  max-width: 100%;
  min-width: 0;
  min-height: 2.75rem;
  flex: 1 1 auto;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  padding: 0.4rem 0;
  border: 0;
  background: transparent;
  color: var(--tz-text-primary);
  font-size: 0.9rem;
  font-weight: 650;
  line-height: 1.4;
  text-align: start;
  overflow-wrap: anywhere;
}

.footer-menu-navigation-item__mobile-expand :deep(svg) {
  width: 1rem;
  height: 1rem;
  flex: 0 0 auto;
}

.footer-menu-navigation-item__mobile-toggle {
  display: inline-flex;
  width: 2.5rem;
  height: 2.5rem;
  flex: 0 0 auto;
  align-items: center;
  justify-content: center;
  border: 0;
  background: transparent;
  color: var(--tz-text-secondary);
}

.footer-menu-navigation-item__mobile-toggle:focus-visible {
  outline: 2px solid var(--tz-text-primary);
  outline-offset: 1px;
}

.footer-menu-navigation-item--mobile-drilldown > .footer-menu-navigation-item__children {
  gap: 0;
  margin: 0;
  padding: 0;
  padding-inline-start: 0.9rem;
  border: 0;
}

@media (max-width: 768px) {
  .footer-menu-navigation-item__link,
  .footer-menu-navigation-item__group-label {
    display: inline-flex;
    align-items: center;
    min-height: 2.25rem;
    padding-block: 0.2rem;
    line-height: 1.45;
  }

  .footer-menu-navigation-item__link {
    box-sizing: border-box;
    display: flex;
    width: calc(100% + 2.375rem);
    min-height: 2.75rem;
    margin-inline-start: -2.375rem;
    padding-block: 0;
    padding-inline-start: 2.375rem;
  }

  .footer-menu-navigation-item__children {
    gap: 0.25rem;
    margin-top: 0.3rem;
    padding-inline-start: 0.75rem;
  }

}
</style>
