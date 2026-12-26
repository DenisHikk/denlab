<script setup lang="ts">
import { ref, watch } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import { Github, Menu, Moon, Sun, X } from 'lucide-vue-next'
import { useThemeStore } from '@/stores/theme'

const themeStore = useThemeStore()
const route = useRoute()
const mobileOpen = ref(false)

const navItems = [
	{ label: 'Главная', to: '/' },
	{ label: 'Проекты', to: '/projects' },
	{ label: 'Блог', to: '/blog' },
]

function isActive(to: string): boolean {
	if (to === '/') return route.path === '/'
	return route.path === to || route.path.startsWith(`${to}/`)
}

watch(
	() => route.fullPath,
	() => {
		mobileOpen.value = false
	},
)
</script>

<template>
	<header class="header">
		<div class="container header-inner">
			<RouterLink to="/" class="logo" aria-label="DenLab — на главную">
				<span class="logo-mark" aria-hidden="true">◆</span>
				<span>DenLab</span>
			</RouterLink>

			<nav class="nav-desktop" aria-label="Основная навигация">
				<RouterLink
					v-for="item in navItems"
					:key="item.to"
					:to="item.to"
					class="nav-link"
					:class="{ 'is-active': isActive(item.to) }"
				>
					{{ item.label }}
				</RouterLink>
			</nav>

			<div class="header-actions">
				<button
					type="button"
					class="icon-btn"
					:aria-label="themeStore.isDarkTheme ? 'Включить светлую тему' : 'Включить тёмную тему'"
					:title="themeStore.isDarkTheme ? 'Включить светлую тему' : 'Включить тёмную тему'"
					@click="themeStore.toggleTheme"
				>
					<Sun v-if="themeStore.isDarkTheme" :size="20" :stroke-width="1.75" />
					<Moon v-else :size="20" :stroke-width="1.75" />
				</button>

				<a
					href="https://github.com/DenisHikk"
					class="github-link"
					target="_blank"
					rel="noopener noreferrer"
					aria-label="Профиль GitHub"
				>
					<Github :size="20" :stroke-width="1.75" />
					<span class="github-text">GitHub</span>
				</a>

				<button
					type="button"
					class="icon-btn burger-btn"
					:aria-label="mobileOpen ? 'Закрыть меню' : 'Открыть меню'"
					:aria-expanded="mobileOpen"
					aria-controls="mobile-nav"
					@click="mobileOpen = !mobileOpen"
				>
					<X v-if="mobileOpen" :size="20" :stroke-width="1.75" />
					<Menu v-else :size="20" :stroke-width="1.75" />
				</button>
			</div>
		</div>

		<nav v-if="mobileOpen" id="mobile-nav" class="nav-mobile" aria-label="Мобильная навигация">
			<div class="container nav-mobile-inner">
				<RouterLink
					v-for="item in navItems"
					:key="item.to"
					:to="item.to"
					class="nav-mobile-link"
					:class="{ 'is-active': isActive(item.to) }"
				>
					{{ item.label }}
				</RouterLink>
				<a
					href="https://github.com/DenisHikk"
					class="nav-mobile-link"
					target="_blank"
					rel="noopener noreferrer"
				>
					<Github :size="18" :stroke-width="1.75" />
					GitHub
				</a>
			</div>
		</nav>
	</header>
</template>

<style scoped>
.header {
	position: sticky;
	top: 0;
	z-index: 50;
	height: var(--header-height);
	background-color: color-mix(in srgb, var(--bg-base) 85%, transparent);
	backdrop-filter: blur(8px);
	-webkit-backdrop-filter: blur(8px);
	border-bottom: 1px solid var(--border);
	transition: background-color var(--transition-theme) ease, border-color var(--transition-theme) ease;
}

.header-inner {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: var(--space-lg);
	height: 100%;
}

.logo {
	display: inline-flex;
	align-items: center;
	gap: var(--space-sm);
	font-size: 18px;
	font-weight: 700;
	color: var(--text-primary);
	letter-spacing: -0.01em;
}

.logo:hover {
	color: var(--text-primary);
}

.logo-mark {
	color: var(--accent);
}

.nav-desktop {
	display: flex;
	align-items: center;
	gap: 28px;
}

.nav-link {
	position: relative;
	padding: 6px 0;
	font-size: var(--text-small);
	line-height: var(--leading-small);
	color: var(--text-secondary);
	font-weight: 500;
}

.nav-link:hover {
	color: var(--text-primary);
}

.nav-link.is-active {
	color: var(--text-primary);
}

.nav-link.is-active::after {
	content: '';
	position: absolute;
	left: 0;
	right: 0;
	bottom: -2px;
	height: 2px;
	background-color: var(--accent);
	border-radius: 1px;
}

.header-actions {
	display: flex;
	align-items: center;
	gap: var(--space-sm);
}

.github-link {
	display: inline-flex;
	align-items: center;
	gap: var(--space-sm);
	padding: 0 10px;
	height: 36px;
	border-radius: var(--radius-btn);
	font-size: var(--text-small);
	color: var(--text-secondary);
	font-weight: 500;
	transition: background-color var(--transition-fast) ease, color var(--transition-fast) ease;
}

.github-link:hover {
	background-color: var(--bg-hover);
	color: var(--text-primary);
}

.burger-btn {
	display: none;
}

.nav-mobile {
	position: absolute;
	top: var(--header-height);
	left: 0;
	right: 0;
	background-color: var(--bg-elevated);
	border-bottom: 1px solid var(--border);
	box-shadow: var(--shadow-lg);
}

.nav-mobile-inner {
	display: flex;
	flex-direction: column;
	padding-top: var(--space-sm);
	padding-bottom: var(--space-md);
}

.nav-mobile-link {
	display: flex;
	align-items: center;
	gap: var(--space-sm);
	padding: 12px 0;
	font-size: var(--text-body);
	color: var(--text-secondary);
	font-weight: 500;
}

.nav-mobile-link.is-active {
	color: var(--text-primary);
}

@media (max-width: 900px) {
	.nav-desktop {
		display: none;
	}

	.burger-btn {
		display: inline-flex;
	}

	.github-text {
		display: none;
	}

	.github-link {
		width: 36px;
		justify-content: center;
		padding: 0;
	}
}
</style>
