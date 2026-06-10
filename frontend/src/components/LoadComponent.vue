<script lang="ts" setup>
import { NButton, NForm, NFormItem, NInput, NIcon } from 'naive-ui';
import { LinkOutline } from '@vicons/ionicons5';
import { apiGetMarkdownFromLink } from '@/service/api';
import { ref } from 'vue';
import type { MarkdownHabr } from '@/service/api'

const emit = defineEmits<{
	convert: [markdown: MarkdownHabr]
}>();

const markdown = ref('');
const loading = ref(false);
const url = ref('');

async function handleConvert() {
	if (!url.value) return;
	loading.value = true;
	markdown.value = '';
	const result = await apiGetMarkdownFromLink(url.value);
	emit('convert', result);
	loading.value = false;
}
</script>

<template>
	
	<div>
		<h2>Конвертер статей Habr в Markdown</h2>
		<NForm @submit.prevent="handleConvert">
			<NFormItem>
				<NInput
					v-model:value="url"
					placeholder="https://habr.com/ru/articles/123456/"
					clearable
					:disabled="loading"
					@keyup.enter="handleConvert"
					size="large">
					<template #prefix>
						<NIcon :component="LinkOutline" />
					</template>
				</NInput>
			</NFormItem>
			<NFormItem>
				<NButton
					type="primary"
					:loading="loading"
					:disabled="loading"
					@click="handleConvert">
					Преобразовать
				</NButton>
			</NFormItem>
		</NForm>
	</div>

</template>
