<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { ChevronLeft, ChevronRight, FileText } from 'lucide-vue-next'
import PostCard from '@/components/PostCard.vue'
import { getPosts, type PostSummary } from '@/service/api'

const PAGE_SIZE = 2

const posts = ref<PostSummary[]>([])
const loading = ref(true)
const error = ref('')
const selectedTag = ref('Все')
const currentPage = ref(1)

const tags = computed(() => {
	const set = new Set<string>()
	for (const post of posts.value) {
		for (const tag of post.tags) set.add(tag)
	}
	return ['Все', ...Array.from(set)]
})

const filteredPosts = computed(() => {
	if (selectedTag.value === 'Все') return posts.value
	return posts.value.filter((post) => post.tags.includes(selectedTag.value))
})

const totalPages = computed(() => Math.max(1, Math.ceil(filteredPosts.value.length / PAGE_SIZE)))

const pagedPosts = computed(() => {
	const start = (currentPage.value - 1) * PAGE_SIZE
	return filteredPosts.value.slice(start, start + PAGE_SIZE)
})

const pageNumbers = computed(() => Array.from({ length: totalPages.value }, (_, i) => i + 1))

function goToPage(page: number) {
	if (page < 1 || page > totalPages.value) return
	currentPage.value = page
}

watch(selectedTag, () => {
	currentPage.value = 1
})

async function load() {
	loading.value = true
	error.value = ''
	try {
		posts.value = await getPosts()
	} catch (err) {
		error.value = err instanceof Error ? err.message : 'Не удалось загрузить статьи'
	} finally {
		loading.value = false
	}
}

onMounted(load)
</script>

<template>
	<div class="page">
		<div class="blog-container">
			<header class="page-header">
				<h1 class="page-title">Статьи</h1>
				<p class="page-subtitle">Технические заметки о Go, Vue, Markdown и self-hosted.</p>
			</header>

			<div v-if="!loading && !error && tags.length > 1" class="tag-filters" aria-label="Фильтр по тегам">
				<button
					v-for="tag in tags"
					:key="tag"
					type="button"
					class="tag-filter"
					:class="{ 'is-active': selectedTag === tag }"
					:aria-pressed="selectedTag === tag"
					@click="selectedTag = tag"
				>
					{{ tag }}
				</button>
			</div>

			<p v-if="error" class="error-box">
				{{ error }}
				<button type="button" class="btn btn-secondary" @click="load">Повторить</button>
			</p>

			<div v-if="loading" class="posts-skeleton" aria-label="Загрузка статей">
				<div v-for="n in 2" :key="n" class="skeleton-post">
					<div class="skeleton-line" style="width: 40%"></div>
					<div class="skeleton-line" style="width: 85%; height: 28px"></div>
					<div class="skeleton-line" style="width: 95%"></div>
				</div>
			</div>

			<div v-else-if="pagedPosts.length" class="posts-list">
				<PostCard v-for="post in pagedPosts" :key="post.slug" :post="post" />
			</div>

			<div v-else class="empty-state">
				<FileText :size="48" :stroke-width="1.5" class="empty-icon" aria-hidden="true" />
				<h2 class="empty-title">Статей пока нет</h2>
				<p class="empty-text">По этому тегу пока нет статей.</p>
				<button type="button" class="btn btn-secondary" @click="selectedTag = 'Все'">
					Показать все статьи
				</button>
			</div>

			<nav v-if="!loading && !error && totalPages > 1" class="pagination" aria-label="Пагинация">
				<button
					type="button"
					class="page-btn"
					:disabled="currentPage === 1"
					aria-label="Предыдущая страница"
					@click="goToPage(currentPage - 1)"
				>
					<ChevronLeft :size="16" :stroke-width="1.75" aria-hidden="true" />
				</button>
				<button
					v-for="page in pageNumbers"
					:key="page"
					type="button"
					class="page-btn"
					:class="{ 'is-active': page === currentPage }"
					:aria-current="page === currentPage ? 'page' : undefined"
					@click="goToPage(page)"
				>
					{{ page }}
				</button>
				<button
					type="button"
					class="page-btn"
					:disabled="currentPage === totalPages"
					aria-label="Следующая страница"
					@click="goToPage(currentPage + 1)"
				>
					<ChevronRight :size="16" :stroke-width="1.75" aria-hidden="true" />
				</button>
			</nav>
		</div>
	</div>
</template>

<style scoped>
.blog-container {
	width: 100%;
	max-width: var(--blog-list-width);
	margin: 0 auto;
	padding: 0 var(--space-lg);
}

.tag-filters {
	display: flex;
	flex-wrap: wrap;
	gap: var(--space-sm);
	margin-bottom: var(--space-lg);
}

.tag-filter {
	padding: 4px 12px;
	border: 1px solid var(--border);
	border-radius: var(--radius-pill);
	background-color: transparent;
	font-size: var(--text-caption);
	line-height: 20px;
	font-weight: 500;
	color: var(--text-secondary);
	cursor: pointer;
	transition: background-color var(--transition-fast) ease, color var(--transition-fast) ease,
		border-color var(--transition-fast) ease;
}

.tag-filter:hover {
	background-color: var(--bg-hover);
	color: var(--text-primary);
}

.tag-filter.is-active {
	background-color: var(--bg-active);
	border-color: transparent;
	color: var(--accent);
}

.posts-list {
	display: flex;
	flex-direction: column;
}

.posts-skeleton {
	display: flex;
	flex-direction: column;
	gap: var(--space-xl);
}

.skeleton-post {
	display: flex;
	flex-direction: column;
	gap: var(--space-sm);
}

.pagination {
	display: flex;
	align-items: center;
	justify-content: center;
	gap: var(--space-sm);
	margin-top: var(--space-xl);
}

.page-btn {
	display: inline-flex;
	align-items: center;
	justify-content: center;
	min-width: 32px;
	height: 32px;
	padding: 0 var(--space-sm);
	border: 1px solid transparent;
	border-radius: var(--radius-btn);
	background-color: transparent;
	font-size: var(--text-small);
	line-height: var(--leading-small);
	font-weight: 500;
	color: var(--text-secondary);
	cursor: pointer;
	transition: background-color var(--transition-fast) ease, color var(--transition-fast) ease;
}

.page-btn:hover:not(:disabled) {
	background-color: var(--bg-hover);
	color: var(--text-primary);
}

.page-btn.is-active {
	color: var(--accent);
	border-color: var(--accent);
}

.page-btn:disabled {
	opacity: 0.4;
	cursor: not-allowed;
}

.empty-state {
	display: flex;
	flex-direction: column;
	align-items: center;
	text-align: center;
	gap: var(--space-sm);
	padding: var(--space-2xl) var(--space-md);
}

.empty-icon {
	color: var(--text-tertiary);
}

.empty-title {
	font-size: var(--text-h3);
	line-height: var(--leading-h3);
	font-weight: 600;
	color: var(--text-primary);
}

.empty-text {
	font-size: var(--text-small);
	line-height: var(--leading-small);
	color: var(--text-secondary);
	margin-bottom: var(--space-sm);
}

.error-box {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: var(--space-md);
	margin-bottom: var(--space-lg);
	padding: var(--space-md);
	border: 1px solid var(--border);
	border-radius: var(--radius-card);
	background-color: var(--bg-surface);
	color: var(--text-secondary);
	font-size: var(--text-small);
}

@media (max-width: 599px) {
	.blog-container {
		padding: 0 var(--space-md);
	}
}
</style>
