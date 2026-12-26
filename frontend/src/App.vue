<script setup lang="ts">
import { NConfigProvider, NGlobalStyle, NMessageProvider } from 'naive-ui'
import { useRoute } from 'vue-router'
import { useThemeStore } from '@/stores/theme'
import HeaderComponent from '@/components/HeaderComponent.vue'
import FooterComponent from '@/components/FooterComponent.vue'

const themeStore = useThemeStore()
const route = useRoute()
</script>

<template>
	<NConfigProvider :theme="themeStore.currentTheme" :theme-overrides="themeStore.currentOverrides">
		<NMessageProvider>
			<NGlobalStyle />
			<a class="skip-link" href="#main-content">Перейти к содержанию</a>
			<div class="app-shell">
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
		</NMessageProvider>
	</NConfigProvider>
</template>

<style scoped>
.app-shell {
	display: flex;
	flex-direction: column;
	min-height: 100vh;
}

.app-main {
	flex: 1;
}
</style>
