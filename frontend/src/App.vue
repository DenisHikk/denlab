<script setup lang="ts">
import { ref, computed } from 'vue';
import { useRoute } from 'vue-router';
import { NConfigProvider, NGlobalStyle, NLayout, NLayoutContent, NMessageProvider } from 'naive-ui';
import MainPageView from '@/views/MainPageView.vue';
import { useThemeStore } from '@/stores/theme';
import HeaderComponent from '@/components/HeaderComponent.vue'; 

const themeStore = useThemeStore();
const route = useRoute();
const pageTitle = computed(() => String(route.meta.title || 'Unknow page'));
</script>

<template>
	<NConfigProvider :theme="themeStore.currentTheme">
		<NMessageProvider>
			<NLayout style="min-height: 100vh;">
				<HeaderComponent :title="pageTitle" />
				<NLayoutContent>
					<router-view />
				</NLayoutContent>
			</NLayout>
			<NGlobalStyle />
		</NMessageProvider>
	</NConfigProvider>
</template>
