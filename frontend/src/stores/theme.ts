import { darkTheme } from 'naive-ui'
import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import {
	applyThemeToDocument,
	darkThemeOverrides,
	themeOverrides,
} from '@/config/theme-overrides'

function getInitialDark(): boolean {
	const stored = localStorage.getItem('theme')
	if (stored === 'dark') return true
	if (stored === 'light') return false
	return window.matchMedia?.('(prefers-color-scheme: dark)').matches ?? false
}

export const useThemeStore = defineStore('theme', () => {
	const isDarkTheme = ref(getInitialDark())
	const currentTheme = computed(() => (isDarkTheme.value ? darkTheme : null))
	const currentOverrides = computed(() => (isDarkTheme.value ? darkThemeOverrides : themeOverrides))

	applyThemeToDocument(isDarkTheme.value)

	const setTheme = (dark: boolean) => {
		isDarkTheme.value = dark
		localStorage.setItem('theme', dark ? 'dark' : 'light')
		applyThemeToDocument(dark)
	}

	const toggleTheme = () => setTheme(!isDarkTheme.value)

	return {
		isDarkTheme,
		currentTheme,
		currentOverrides,
		toggleTheme,
		setTheme,
	}
})
