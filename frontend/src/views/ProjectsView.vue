<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { NInput } from 'naive-ui'
import { FolderOpen, Search } from 'lucide-vue-next'
import ProjectCard from '@/components/ProjectCard.vue'
import { getProjects, type Project } from '@/service/api'

const projects = ref<Project[]>([])
const loading = ref(true)
const error = ref('')
const searchQuery = ref('')

const filteredProjects = computed(() => {
	const query = searchQuery.value.trim().toLowerCase()
	if (!query) return projects.value
	return projects.value.filter((project) => {
		const haystack = [
			project.name,
			project.description,
			project.language,
			...project.tags,
		]
			.join(' ')
			.toLowerCase()
		return haystack.includes(query)
	})
})

const hasActiveFilters = computed(() => searchQuery.value.trim() !== '')

async function load() {
	loading.value = true
	error.value = ''
	try {
		projects.value = await getProjects()
	} catch (err) {
		error.value = err instanceof Error ? err.message : 'Не удалось загрузить проекты'
	} finally {
		loading.value = false
	}
}

function clearFilters() {
	searchQuery.value = ''
}

onMounted(load)
</script>

<template>
	<div class="page">
		<div class="container">
			<header class="page-header projects-header">
				<div>
					<h1 class="page-title">Проекты</h1>
					<p class="page-subtitle">То, что я сделал: от выходных экспериментов до продакшена</p>
				</div>

				<div class="projects-controls">
					<div class="search-input">
						<NInput
							v-model:value="searchQuery"
							placeholder="Поиск..."
							clearable
							aria-label="Поиск по проектам"
						>
							<template #prefix>
								<Search :size="16" :stroke-width="1.75" aria-hidden="true" />
							</template>
						</NInput>
					</div>
				</div>
			</header>

			<p v-if="error" class="error-box">
				{{ error }}
				<button type="button" class="btn btn-secondary" @click="load">Повторить</button>
			</p>

			<div v-if="loading" class="projects-grid" aria-label="Загрузка проектов">
				<div v-for="n in 6" :key="n" class="project-skeleton skeleton">
					<div class="skeleton-cover"></div>
					<div class="skeleton-body">
						<div class="skeleton-line" style="width: 55%"></div>
						<div class="skeleton-line" style="width: 90%"></div>
						<div class="skeleton-line" style="width: 75%"></div>
					</div>
				</div>
			</div>

			<div v-else-if="filteredProjects.length" class="projects-grid">
				<ProjectCard v-for="project in filteredProjects" :key="project.url" :project="project" />
			</div>

			<div v-else class="empty-state">
				<FolderOpen :size="48" :stroke-width="1.5" class="empty-icon" aria-hidden="true" />
				<h2 class="empty-title">Проекты не найдены</h2>
				<p class="empty-text">Попробуйте изменить поисковый запрос.</p>
				<button v-if="hasActiveFilters" type="button" class="btn btn-secondary" @click="clearFilters">
					Сбросить поиск
				</button>
			</div>
		</div>
	</div>
</template>

<style scoped>
.projects-header {
	display: flex;
	flex-direction: column;
	gap: var(--space-lg);
}

.projects-controls {
	display: flex;
	align-items: center;
	justify-content: flex-end;
	gap: var(--space-lg);
	flex-wrap: wrap;
}

.search-input {
	width: 240px;
	max-width: 100%;
}

.search-input :deep(.n-input__prefix) {
	color: var(--text-tertiary);
}

.projects-grid {
	display: grid;
	grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
	gap: var(--space-lg);
}

.project-skeleton {
	overflow: hidden;
	border-radius: var(--radius-card);
	padding: 0;
}

.skeleton-cover {
	height: 140px;
	background-color: var(--bg-hover);
}

.skeleton-body {
	display: flex;
	flex-direction: column;
	gap: var(--space-sm);
	padding: var(--space-md);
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
	padding: var(--space-md);
	margin-bottom: var(--space-lg);
	border: 1px solid var(--border);
	border-radius: var(--radius-card);
	background-color: var(--bg-surface);
	color: var(--text-secondary);
	font-size: var(--text-small);
}

@media (max-width: 899px) {
	.projects-grid {
		grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
	}
}

@media (max-width: 599px) {
	.projects-controls {
		justify-content: flex-start;
	}

	.search-input {
		width: 100%;
	}

	.projects-grid {
		grid-template-columns: 1fr;
	}
}
</style>
