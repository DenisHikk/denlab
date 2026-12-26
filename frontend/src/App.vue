<script setup lang="ts">
import { NConfigProvider, NGlobalStyle, NMessageProvider } from 'naive-ui'
import { useThemeStore } from '@/stores/theme'
import AppShell from '@/components/AppShell.vue'

const themeStore = useThemeStore()
</script>

<template>
	<NConfigProvider :theme="themeStore.currentTheme" :theme-overrides="themeStore.currentOverrides">
		<NMessageProvider>
			<NGlobalStyle />
			<AppShell />
		</NMessageProvider>
	</NConfigProvider>
</template>
