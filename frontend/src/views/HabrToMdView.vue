<script lang="ts" setup>
import { NCard } from 'naive-ui';
import { ref } from 'vue';
import LoadComponent from '@/components/LoadComponent.vue';
import MarkdownViewComponent from '@/components/MarkdownViewComponent.vue';
import type { MarkdownHabr } from '@/service/api'

const title = ref('');
const markdown = ref('');

function handleConvert(result: MarkdownHabr) {
	title.value = result.title;
	markdown.value = result.content;
}

</script>

<template>
	<div class="page-container">
		<NCard>
			<LoadComponent @convert="handleConvert" />
			<MarkdownViewComponent 
				:title="title" 
				:markdown="markdown" />
		</NCard>
	</div>
</template>

<style lang="css" scoped>

.page-container {
	max-width: 890px;
	min-width: 480px;
	margin: 20px auto;
	width: 100%;
}

</style>
