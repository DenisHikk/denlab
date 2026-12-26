<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { ArrowLeft } from 'lucide-vue-next'
import MarkdownArticle from '@/components/MarkdownArticle.vue'
import NotFoundContent from '@/components/NotFoundContent.vue'
import { ApiError, getPost, type Post } from '@/service/api'
import { formatDate } from '@/utils/format'

const route = useRoute()
const post = ref<Post | null>(null)
const loading = ref(true)
const notFound = ref(false)
const error = ref('')

async function load() {
	const slug = String(route.params.slug ?? '')
	loading.value = true
	notFound.value = false
	error.value = ''
	post.value = null
	try {
		const result = await getPost(slug)
		post.value = result
		document.title = `${result.title} — DenLab`
	} catch (err) {
		if (err instanceof ApiError && err.status === 404) {
			notFound.value = true
			document.title = 'Страница не найдена — DenLab'
		} else {
			error.value = err instanceof Error ? err.message : 'Не удалось загрузить статью'
		}
	} finally {
		loading.value = false
	}
}

onMounted(load)
watch(() => route.params.slug, load)
</script>

<template>
	<div class="page">
		<div v-if="notFound" class="container">
			<NotFoundContent />
		</div>

		<div v-else class="container post-container">
			<p v-if="loading" class="post-skeleton" aria-label="Загрузка статьи">
				<span class="skeleton-line" style="width: 140px; height: 16px"></span>
				<span class="skeleton-line" style="width: 80%; height: 40px"></span>
				<span class="skeleton-line" style="width: 50%; height: 16px"></span>
				<span class="skeleton-line" style="width: 100%; height: 18px"></span>
				<span class="skeleton-line" style="width: 95%; height: 18px"></span>
				<span class="skeleton-line" style="width: 70%; height: 18px"></span>
			</p>

			<div v-else-if="error" class="error-box">
				<p>{{ error }}</p>
				<button type="button" class="btn btn-secondary" @click="load">Повторить</button>
			</div>

			<template v-else-if="post">
				<RouterLink to="/blog" class="back-link">
					<ArrowLeft :size="16" :stroke-width="1.75" aria-hidden="true" />
					Ко всем статьям
				</RouterLink>

				<header class="article-header">
					<h1 class="article-title">{{ post.title }}</h1>
					<div class="article-meta">
						<span>{{ formatDate(post.date) }}</span>
						<span aria-hidden="true">·</span>
						<span>{{ post.reading_time }} мин чтения</span>
						<template v-if="post.tags.length">
							<span aria-hidden="true">·</span>
							<span class="article-tags">
								<span v-for="tag in post.tags" :key="tag" class="tag-badge">{{ tag }}</span>
							</span>
						</template>
					</div>
				</header>

				<MarkdownArticle :content="post.content" />
			</template>
		</div>
	</div>
</template>

<style scoped>
.post-container {
	display: flex;
	flex-direction: column;
	gap: var(--space-lg);
}

.back-link {
	display: inline-flex;
	align-items: center;
	gap: var(--space-sm);
	width: fit-content;
	font-size: var(--text-small);
	line-height: var(--leading-small);
	color: var(--text-secondary);
	font-weight: 500;
}

.back-link:hover {
	color: var(--accent);
}

.article-header {
	padding-bottom: var(--space-lg);
	border-bottom: 1px solid var(--border);
	margin-bottom: var(--space-lg);
}

.article-title {
	font-size: var(--text-h1);
	line-height: var(--leading-h1);
	font-weight: 700;
	letter-spacing: -0.02em;
	color: var(--text-primary);
}

.article-meta {
	display: flex;
	flex-wrap: wrap;
	align-items: center;
	gap: var(--space-sm);
	margin-top: var(--space-md);
	font-size: var(--text-caption);
	line-height: 16px;
	font-weight: 500;
	color: var(--text-tertiary);
}

.article-tags {
	display: inline-flex;
	flex-wrap: wrap;
	gap: var(--space-sm);
}

.post-skeleton {
	display: flex;
	flex-direction: column;
	gap: var(--space-md);
}

.error-box {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: var(--space-md);
	padding: var(--space-md);
	border: 1px solid var(--border);
	border-radius: var(--radius-card);
	background-color: var(--bg-surface);
	color: var(--text-secondary);
	font-size: var(--text-small);
}

@media (max-width: 599px) {
	.article-title {
		font-size: 28px;
		line-height: 36px;
	}
}
</style>
