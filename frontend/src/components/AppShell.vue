<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { useThemeVars } from 'naive-ui'
import HeaderComponent from '@/components/HeaderComponent.vue'
import FooterComponent from '@/components/FooterComponent.vue'

const route = useRoute()
const themeVars = useThemeVars()

const themeCssVars = computed<Record<string, string>>(() => {
	const v = themeVars.value
	return {
		'--bg-base': v.bodyColor,
		'--bg-surface': v.cardColor,
		'--bg-elevated': v.popoverColor,
		'--bg-hover': v.hoverColor,
		'--bg-active': v.pressedColor,
		'--bg-code': v.codeColor,
		'--border': v.borderColor,
		'--border-subtle': v.dividerColor,
		'--border-strong': v.borderStrongColor,
		'--text-primary': v.textColorBase,
		'--text-secondary': v.textColor2,
		'--text-tertiary': v.textColor3,
		'--text-inverse': v.textInverseColor,
		'--text-link': v.textLinkColor,
		'--accent': v.primaryColor,
		'--accent-hover': v.primaryColorHover,
		'--accent-soft': v.accentSoftColor,
		'--accent-contrast': v.accentContrastColor,
		'--status-active-bg': v.statusActiveBg,
		'--status-active-text': v.statusActiveText,
		'--status-archived-bg': v.statusArchivedBg,
		'--status-archived-text': v.statusArchivedText,
		'--status-wip-bg': v.statusWipBg,
		'--status-wip-text': v.statusWipText,
		'--shadow-sm': v.boxShadow1,
		'--shadow-md': v.boxShadow2,
		'--shadow-lg': v.boxShadow3,
		'--code-text': v.codeText,
		'--code-keyword': v.codeKeyword,
		'--code-string': v.codeString,
		'--code-comment': v.codeComment,
		'--code-number': v.codeNumber,
		'--code-function': v.codeFunction,
		'--code-type': v.codeType,
		'--code-attr': v.codeAttr,
		'--code-builtin': v.codeBuiltin,
		'--code-variable': v.codeVariable,
		'--code-tag': v.codeTag,
		'--code-meta': v.codeMeta,
		'--code-addition-bg': v.codeAdditionBg,
		'--code-deletion-bg': v.codeDeletionBg,
		'--lang-go': v.langGo,
		'--lang-typescript': v.langTypeScript,
		'--lang-vue': v.langVue,
		'--lang-python': v.langPython,
		'--lang-rust': v.langRust,
		'--lang-shell': v.langShell,
		'--lang-docker': v.langDocker,
		'--lang-other': v.langOther,
		'--font-sans': v.fontFamily,
		'--font-mono': v.fontFamilyMono,
	}
})
</script>

<template>
	<div class="app-shell" :style="themeCssVars">
		<a class="skip-link" href="#main-content">Перейти к содержанию</a>
		<HeaderComponent />
		<main id="main-content" class="app-main" tabindex="-1">
			<router-view v-slot="{ Component }">
				<Transition name="page" mode="out-in">
					<component :is="Component" :key="route.fullPath" />
				</Transition>
			</router-view>
		</main>
		<FooterComponent />
	</div>
</template>

<style scoped>
.app-shell {
	display: flex;
	flex-direction: column;
	min-height: 100vh;
	color: var(--text-primary);
}

.app-main {
	flex: 1;
}
</style>
