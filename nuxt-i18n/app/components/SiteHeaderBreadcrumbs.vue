<template>
	<nav
		v-if="visible && breadcrumbs.length"
		:aria-label="navigationLabel"
		:class="[
			'site-header-breadcrumb-row',
			{ 'site-header-breadcrumb-row--mobile': mobile },
		]"
	>
		<ol class="site-header-breadcrumb-list flex items-center gap-1.5 text-sm tz-text-secondary leading-tight" :class="{ 'transition-colors': !mobile }">
			<li
				v-for="(crumb, index) in breadcrumbs"
				:key="crumb.id"
				class="site-header-breadcrumb-item relative flex items-center gap-1"
				:data-breadcrumb-subnav="crumb.subNavigation ? crumb.id : undefined"
			>
				<template v-if="crumb.subNavigation">
					<button
						type="button"
						:class="[
							'breadcrumb-subnav-trigger',
							{ 'breadcrumb-subnav-trigger--mobile': mobile },
							{ 'breadcrumb-subnav-trigger--open': activeSubNavigationId === crumb.id },
						]"
						:aria-expanded="activeSubNavigationId === crumb.id"
						:aria-label="crumb.subNavigation.ariaLabel"
						@click.stop="emit('toggle-sub-navigation', crumb.id, $event)"
					>
						<span>{{ crumb.label }}</span>
						<Icon name="lucide:chevron-down" class="breadcrumb-subnav-trigger__icon" />
						<span
							v-if="crumb.id === lastExpandableBreadcrumbId"
							class="breadcrumb-subnav-pulse-dot"
							aria-hidden="true"
						></span>
					</button>

					<div
						v-if="activeSubNavigationId === crumb.id"
						:class="[
							'breadcrumb-subnav-menu',
							{ 'breadcrumb-subnav-menu--mobile': mobile },
						]"
						:style="menuStyle"
						role="menu"
						:aria-label="crumb.subNavigation.ariaLabel"
						@click.stop
					>
						<a
							v-for="tab in crumb.subNavigation.tabs"
							:key="tab.id"
							class="breadcrumb-subnav-link"
							:class="{ 'breadcrumb-subnav-link--active': tab.active }"
							:href="tab.to"
							role="menuitem"
							:aria-current="tab.active ? 'page' : undefined"
							@click.prevent="emit('navigate-sub-navigation', tab.to)"
						>
							{{ tab.label }}
						</a>
					</div>
				</template>
				<NuxtLink
					v-else-if="crumb.id === 'home'"
					:to="crumb.to || homePath"
					class="tz-text-secondary transition-colors inline-flex items-center justify-center"
					:aria-label="crumb.label"
					:title="crumb.label"
				>
					<Icon name="lucide:house" class="h-4 w-4 text-[var(--tz-site-accent)]" aria-hidden="true" />
				</NuxtLink>
				<span v-else class="tz-text-secondary font-medium" :class="{ 'truncate max-w-[120px]': mobile }">
					{{ crumb.label }}
				</span>
				<span v-if="index < breadcrumbs.length - 1" class="site-header-breadcrumb-separator tz-text-muted">/</span>
			</li>
		</ol>
	</nav>
</template>

<script setup lang="ts">
interface BreadcrumbSubNavigationItem {
	id: string
	label: string
	to: string
	active: boolean
}

interface BreadcrumbSubNavigation {
	ariaLabel: string
	tabs: BreadcrumbSubNavigationItem[]
}

interface BreadcrumbItem {
	id: string
	label: string
	to?: string
	subNavigation?: BreadcrumbSubNavigation
}

defineProps<{
	breadcrumbs: BreadcrumbItem[]
	visible: boolean
	navigationLabel: string
	mobile: boolean
	activeSubNavigationId: string | null
	lastExpandableBreadcrumbId: string
	menuStyle: Record<string, string>
	homePath: string
}>()

const emit = defineEmits<{
	'toggle-sub-navigation': [id: string, event: MouseEvent]
	'navigate-sub-navigation': [to: string]
}>()
</script>

<style scoped>
.site-header-breadcrumb-row {
	display: flex;
	width: 100%;
	min-width: 0;
	align-items: center;
	background: #f7f9fa;
	border-top: 1px solid rgba(20, 32, 43, 0.1);
	border-bottom: 1px solid rgba(20, 32, 43, 0.1);
	overflow: visible;
	scrollbar-width: none;
}

.site-header-breadcrumb-row::-webkit-scrollbar {
	display: none;
}

.site-header-breadcrumb-list {
	display: flex;
	width: max-content;
	min-width: 100%;
	flex: 0 0 auto;
	flex-wrap: nowrap;
	align-items: center;
	justify-content: center;
	padding: 0.32rem 0.75rem 0.38rem;
	white-space: nowrap;
}

.site-header-breadcrumb-item {
	flex: 0 0 auto;
	min-width: 0;
	white-space: nowrap;
}

.site-header-breadcrumb-separator {
	display: inline-flex;
	flex: 0 0 auto;
	align-items: center;
	justify-content: center;
	min-width: 0.42rem;
}

.breadcrumb-subnav-trigger {
	display: inline-flex;
	max-width: min(46vw, 220px);
	align-items: center;
	gap: 0.2rem;
	border: 0;
	border-radius: 9999px;
	background: transparent;
	padding: 0;
	color: var(--tz-text-secondary);
	font: inherit;
	font-weight: 650;
	line-height: inherit;
	cursor: pointer;
	transition: color 0.18s ease;
}

.breadcrumb-subnav-trigger:hover,
.breadcrumb-subnav-trigger:focus-visible,
.breadcrumb-subnav-trigger--open {
	color: var(--tz-text-primary);
}

.breadcrumb-subnav-trigger:focus-visible {
	outline: 1px solid rgba(5, 150, 105, 0.72);
	outline-offset: 0.18rem;
}

.breadcrumb-subnav-trigger span {
	min-width: 0;
	overflow: hidden;
	text-overflow: ellipsis;
	white-space: nowrap;
}

.breadcrumb-subnav-trigger__icon {
	width: 0.82rem;
	height: 0.82rem;
	min-width: 0.82rem;
	min-height: 0.82rem;
	display: block;
	flex: 0 0 0.82rem;
	color: #059669;
	transition: transform 0.18s ease;
}

.breadcrumb-subnav-pulse-dot {
	width: 0.44rem;
	height: 0.44rem;
	flex: 0 0 auto;
	border-radius: 9999px;
	background: #059669;
	box-shadow:
		0 0 0 0 rgba(5, 150, 105, 0.46),
		0 0 10px rgba(5, 150, 105, 0.72);
	animation: breadcrumb-pulse-dot 1.35s ease-in-out infinite;
}

@keyframes breadcrumb-pulse-dot {
	0%,
	100% {
		opacity: 0.58;
		transform: scale(0.86);
		box-shadow:
			0 0 0 0 rgba(5, 150, 105, 0.42),
			0 0 8px rgba(5, 150, 105, 0.56);
	}

	50% {
		opacity: 1;
		transform: scale(1);
		box-shadow:
			0 0 0 5px rgba(5, 150, 105, 0),
			0 0 12px rgba(5, 150, 105, 0.86);
	}
}

.breadcrumb-subnav-trigger--open .breadcrumb-subnav-trigger__icon {
	transform: rotate(180deg);
}

.breadcrumb-subnav-menu {
	position: absolute;
	top: calc(100% + 0.45rem);
	left: 50%;
	z-index: 180;
	display: grid;
	width: min(90vw, 26rem);
	min-width: min(78vw, 16rem);
	max-width: calc(100vw - 2rem);
	max-height: min(58vh, 390px);
	transform: translateX(-50%);
	gap: 0.25rem;
	overflow-x: hidden;
	overflow-y: auto;
	border: 1px solid rgba(5, 150, 105, 0.42);
	border-radius: 0.95rem;
	background: var(--tz-card-surface, #111116);
	background-image: none;
	padding: 0.42rem;
	box-shadow:
		0 24px 54px -22px rgba(20, 32, 43, 0.16),
		inset 0 1px 0 rgba(255, 255, 255, 0.8);
}

.breadcrumb-subnav-link {
	display: block;
	min-width: 0;
	border-radius: 0.72rem;
	padding: 0.58rem 0.72rem;
	color: var(--tz-text-secondary);
	font-size: 14px;
	font-weight: 700;
	line-height: 1.15;
	text-decoration: none;
	white-space: normal;
	overflow-wrap: anywhere;
	transition:
		background-color 0.18s ease,
		color 0.18s ease,
		transform 0.18s ease;
}

.breadcrumb-subnav-link:hover,
.breadcrumb-subnav-link:focus-visible {
	background: rgba(20, 32, 43, 0.05);
	color: var(--tz-text-primary);
	transform: translateY(-1px);
}

.breadcrumb-subnav-link:focus-visible {
	outline: 1px solid rgba(5, 150, 105, 0.72);
	outline-offset: 0.12rem;
}

.breadcrumb-subnav-link--active,
.breadcrumb-subnav-link--active:hover,
.breadcrumb-subnav-link--active:focus-visible {
	background: rgba(5, 150, 105, 0.24);
	color: var(--tz-text-primary);
}

.breadcrumb-subnav-trigger--mobile {
	max-width: 36vw;
}

.site-header-breadcrumb-row--mobile {
	width: calc(100% + 2rem);
	margin-inline: -1rem;
	overflow-x: auto;
	overflow-y: visible;
}

.site-header-breadcrumb-row--mobile .site-header-breadcrumb-list {
	min-width: max-content;
	justify-content: flex-start;
	padding-inline: max(0.75rem, env(safe-area-inset-left)) max(0.75rem, env(safe-area-inset-right));
}

.breadcrumb-subnav-menu--mobile {
	position: fixed;
	top: var(--breadcrumb-subnav-mobile-top, 8.5rem);
	right: max(2px, env(safe-area-inset-right));
	left: max(2px, env(safe-area-inset-left));
	width: auto;
	min-width: 0;
	max-width: none;
	max-height: min(50vh, 360px);
	transform: none;
}

@media (min-width: 1280px) {
	.site-header-breadcrumb-row {
		height: var(--tz-site-header-desktop-breadcrumb-height);
		min-height: var(--tz-site-header-desktop-breadcrumb-height);
		box-sizing: border-box;
	}

	.site-header-breadcrumb-list {
		padding: 0.16rem 1rem 0.42rem;
	}
}

@media (max-width: 1279px) {
	.site-header-breadcrumb-row--mobile {
		width: 100%;
		height: var(--tz-site-header-mobile-breadcrumb-height);
		min-height: var(--tz-site-header-mobile-breadcrumb-height);
		margin-inline: 0;
		align-items: stretch;
		background: var(--tz-mobile-top-chrome-surface);
		border-top: 0;
		border-bottom: 1px solid var(--tz-mobile-chrome-edge-border);
	}

	.site-header-breadcrumb-row--mobile .site-header-breadcrumb-list {
		--site-header-mobile-breadcrumb-inline-padding: 0.75rem;
		height: 100%;
		min-height: 0;
		padding-top: 0;
		padding-bottom: 0;
		padding-inline: max(var(--site-header-mobile-breadcrumb-inline-padding), env(safe-area-inset-left)) max(var(--site-header-mobile-breadcrumb-inline-padding), env(safe-area-inset-right));
		color: var(--tz-text-secondary);
	}

	.breadcrumb-subnav-trigger--mobile {
		color: var(--tz-text-secondary);
	}

	.breadcrumb-subnav-trigger--mobile:hover,
	.breadcrumb-subnav-trigger--mobile:focus-visible,
	.breadcrumb-subnav-trigger--mobile.breadcrumb-subnav-trigger--open {
		color: var(--tz-text-primary);
	}
}

:global(.tz-light-theme) .site-header-breadcrumb-row,
:global(.tz-light-theme) .site-header-breadcrumb-row--mobile {
	background: #f7f9fa;
	border-color: rgba(20, 32, 43, 0.1);
}

:global(.tz-light-theme) .breadcrumb-subnav-menu {
	background: #ffffff !important;
	box-shadow: 0 18px 42px rgba(20, 32, 43, 0.16);
	border-color: rgba(5, 150, 105, 0.42);
}

:global(.tz-light-theme) .breadcrumb-subnav-link {
	color: var(--tz-text-secondary);
}

:global(.tz-light-theme) .breadcrumb-subnav-link:hover,
:global(.tz-light-theme) .breadcrumb-subnav-link:focus-visible {
	background: #f1f4f6;
	color: var(--tz-text-primary);
}
</style>
