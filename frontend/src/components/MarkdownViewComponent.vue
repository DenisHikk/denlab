<script lang="ts" setup>
import { NCard, NButton, NCode, NIcon, useMessage } from 'naive-ui';
import { ClipboardOutline, DownloadOutline } from '@vicons/ionicons5';

interface MarkdownProps {
	title: string
	markdown: string
}

const props = defineProps<MarkdownProps>();
const message = useMessage();

function sendToClipboard() {
	if (!navigator.clipboard) {
		message.error('Копирование недоступно: используйте HTTPS или localhost');
		return;
	}
	navigator.clipboard.writeText(props.markdown)
		.then(() => {
			message.success('Скопировано');
		})
		.catch(() => {
			message.success('Ошибка какая-то')
		})
}

function downloadFile() {
	if (!props.markdown) {
		return;
	}

	const markdown = String(props.markdown);

	const blob = new Blob([markdown], { type: 'text/markdown;charset=utf-8' });
	const url = URL.createObjectURL(blob);
	const a = document.createElement('a');
	a.href = url;
	a.download = `${props.title.replace(/[^a-z0-9а-яё]/gi, '_') || 'document'}.md`;
	
	document.body.appendChild(a);
	a.click();

	document.body.removeChild(a);
	URL.revokeObjectURL(url);
	message.success('Файл успешно скачан');
}

</script>

<template>

	<NCard :title="props.title">
		<template #header-extra>
			<NButton quaternary circle @click="sendToClipboard" title="Копировать" style="margin-right: 16px">
				<NIcon size=16>
					<ClipboardOutline />
				</NIcon>
			</NButton>
			<NButton quaternary circle @click="downloadFile" title="Скачать">
				<NIcon size=16>
					<DownloadOutline />
				</NIcon>
			</NButton>
		</template>
		<div class="markdown-container">
			<NCode :code="props.markdown">
			</NCode>
		</div>
	</NCard>

</template>

<style scoped>
.markdown-container {
	border-radius: 4px;
}

.markdown-container :deep(.n-code) {
	word-wrap: break-word;
	word-break: break-word;
	white-space: pre-wrap;
}

.markdown-container :deep(pre) {
	white-space: pre-wrap;
	word-wrap: break-word;
	word-break: break-word;
	overflow-wrap: break-word;
}

.markdown-container :deep(code) {
	white-space: pre-wrap;
	word-wrap: break-word;
	word-break: break-word;
	overflow-wrap: break-word;
	display: block;
}

</style>
