<script lang="ts" setup>
import { NLayoutHeader, NFlex, NButton, NIcon} from 'naive-ui';
import { SunnySharp, MoonSharp, LogoGithub } from '@vicons/ionicons5';
import { useThemeStore } from '@/stores/theme';

const themeStore = useThemeStore();

const props = defineProps<{
	title: string
}>();

</script>

<template>
	<NLayoutHeader :bordered="true">
		<NFlex justify="space-around" align="center">
			<h1>{{ props.title }}</h1>
			<NFlex justify="space-around" align="center">
				<NButton @click="themeStore.toggleTheme" :bordered="false">
					<NIcon :size=24>
						<SunnySharp v-if="!themeStore.isDarkTheme" />
						<MoonSharp v-else/>
					</NIcon>
				</NButton>
				<a href="https://github.com/DenisHikk/habr-articlies-to-md" style="display: inline-flex; align-items: center; line-height: 1;">
					<NIcon :size=24>
						<LogoGithub />
					</NIcon>
				</a>
			</NFlex>
		</NFlex>
	</NLayoutHeader>
</template>
