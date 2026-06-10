<script setup lang="ts">
import { ref } from 'vue';
import { NConfigProvider, NGlobalStyle, NLayout, NLayoutContent, NMessageProvider } from 'naive-ui';
import MainPageView from '@/views/MainPageView.vue';
import { useThemeStore } from '@/stores/theme';
import HeaderComponent from '@/components/HeaderComponent.vue'; 

const themeStore = useThemeStore();

console.log(themeStore.currentTheme);
</script>

<template>
	<NConfigProvider :theme="themeStore.currentTheme">
		<NMessageProvider>
			<NLayout style="min-height: 100vh;">
				<HeaderComponent />
				<NLayoutContent>
					<MainPageView />
				</NLayoutContent>
			</NLayout>
			<NGlobalStyle />
		</NMessageProvider>
	</NConfigProvider>
</template>
