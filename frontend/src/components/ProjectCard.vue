<script setup lang="ts">
import { computed } from 'vue'
import { Calendar, ExternalLink, Star } from 'lucide-vue-next'
import type { Project } from '@/service/api'
import { languageColorToken, statusLabel, yearOf } from '@/utils/format'

const props = defineProps<{
	project: Project
}>()

const coverStyle = computed(() => {
	const first = props.project.cover[0] ?? 'var(--accent)'
	const second = props.project.cover[1] ?? first
	return { background: `linear-gradient(135deg, ${first}, ${second})` }
})
</script>

<template>
	<a
		class="project-card"
		:href="project.url"
		target="_blank"
		rel="noopener noreferrer"
		:aria-label="`${project.name} — открыть репозиторий`"
	>
		<div class="project-cover" :style="coverStyle" aria-hidden="true"></div>
		<div class="project-body">
			<div class="project-title-row">
				<h3 class="project-title">{{ project.name }}</h3>
				<ExternalLink class="project-external" :size="16" :stroke-width="1.75" aria-hidden="true" />
			</div>

			<p class="project-description">{{ project.description || 'Без описания' }}</p>

			<div class="project-tags">
				<span v-for="tag in project.tags" :key="tag" class="tag-badge">
					<span class="tag-dot" :style="{ backgroundColor: languageColorToken(tag) }" aria-hidden="true"></span>
					{{ tag }}
				</span>
			</div>

			<div class="project-meta">
				<span class="status-badge" :class="`status-${project.status}`">
					{{ statusLabel(project.status) }}
				</span>
				<span class="meta-item">
					<Star :size="14" :stroke-width="1.75" aria-hidden="true" />
					{{ project.stars }}
				</span>
				<span class="meta-item">
					<Calendar :size="14" :stroke-width="1.75" aria-hidden="true" />
					{{ yearOf(project.updated_at) }}
				</span>
			</div>
		</div>
	</a>
</template>

<style scoped>
.project-card {
	display: flex;
	flex-direction: column;
	background-color: var(--bg-surface);
	border: 1px solid var(--border);
	border-radius: var(--radius-card);
	overflow: hidden;
	color: inherit;
	text-decoration: none;
	box-shadow: var(--shadow-sm);
	transition: transform var(--transition-base) ease, box-shadow var(--transition-base) ease,
		border-color var(--transition-base) ease, background-color var(--transition-theme) ease;
}

.project-card:hover {
	transform: translateY(-2px);
	box-shadow: var(--shadow-md);
	color: inherit;
	border-color: var(--border-strong);
}

.project-cover {
	height: 140px;
	width: 100%;
}

.project-body {
	display: flex;
	flex-direction: column;
	gap: 12px;
	padding: var(--space-md);
	flex: 1;
}

.project-title-row {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: var(--space-sm);
}

.project-title {
	font-size: var(--text-h3);
	line-height: var(--leading-h3);
	font-weight: 600;
	color: var(--text-primary);
	overflow-wrap: anywhere;
}

.project-external {
	flex-shrink: 0;
	color: var(--text-tertiary);
	transition: color var(--transition-fast) ease;
}

.project-card:hover .project-external {
	color: var(--accent);
}

.project-description {
	font-size: var(--text-small);
	line-height: var(--leading-small);
	color: var(--text-secondary);
	display: -webkit-box;
	-webkit-line-clamp: 2;
	line-clamp: 2;
	-webkit-box-orient: vertical;
	overflow: hidden;
	min-height: 44px;
}

.project-tags {
	display: flex;
	flex-wrap: wrap;
	gap: var(--space-sm);
}

.project-meta {
	display: flex;
	align-items: center;
	flex-wrap: wrap;
	gap: 12px;
	margin-top: auto;
	padding-top: var(--space-xs);
	font-size: var(--text-caption);
	line-height: 16px;
	color: var(--text-tertiary);
}

.status-badge::before {
	content: '';
	width: 6px;
	height: 6px;
	border-radius: 50%;
	background-color: currentColor;
}

.meta-item {
	display: inline-flex;
	align-items: center;
	gap: var(--space-xs);
}
</style>
