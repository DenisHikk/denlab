<script lang="ts" setup>
import { useRoute, useRouter } from 'vue-router';
import { NLayoutHeader, NFlex, NButton, NIcon} from 'naive-ui';
import { SunnySharp, MoonSharp, LogoGithub, ArrowBackOutline } from '@vicons/ionicons5';
import { useThemeStore } from '@/stores/theme';

const themeStore = useThemeStore();
const route = useRoute();
const router = useRouter();

const props = defineProps<{
	title: string
}>();

function goBack() {
	router.back();
}

</script>

<template>
	<NLayoutHeader :bordered="true">
		<NFlex justify="space-around" align="center">
			<NButton v-if="route.path !== '/'" quaternary circle @click="goBack" title="Назад">
				<NIcon :size=20>
					<ArrowBackOutline />
				</NIcon>
			</NButton>
			<div v-else style="width: 34px; height: 34px"></div>
			<h1 style="text-align: center;" >{{ props.title }}</h1>
			<NFlex justify="space-around" align="center">
				<NButton @click="themeStore.toggleTheme" :bordered="false">
					<NIcon :size=24>
						<SunnySharp v-if="!themeStore.isDarkTheme" />
						<MoonSharp v-else/>
					</NIcon>
				</NButton>
				<a href="https://github.com/DenisHikk/" target="_blank" style="display: inline-flex; align-items: center; line-height: 1;">
					<NIcon :size=24>
						<LogoGithub />
					</NIcon>
				</a>
			</NFlex>
		</NFlex>
	</NLayoutHeader>
</template>
