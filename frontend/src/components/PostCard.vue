<script setup lang="ts">
import { ArrowRight } from 'lucide-vue-next'
import type { PostSummary } from '@/service/api'
import { formatDate } from '@/utils/format'

defineProps<{
	post: PostSummary
}>()
</script>

<template>
	<article class="post-card">
		<p class="post-meta">
			<span>{{ formatDate(post.date) }}</span>
			<span aria-hidden="true">·</span>
			<span>{{ post.reading_time }} мин чтения</span>
			<template v-if="post.tags.length">
				<span aria-hidden="true">·</span>
				<span>{{ post.tags.join(', ') }}</span>
			</template>
		</p>

		<h2 class="post-title">
			<RouterLink :to="`/blog/${post.slug}`">{{ post.title }}</RouterLink>
		</h2>

		<p class="post-description">{{ post.description }}</p>

		<RouterLink :to="`/blog/${post.slug}`" class="post-more">
			Читать далее
			<ArrowRight :size="16" :stroke-width="1.75" aria-hidden="true" />
		</RouterLink>
	</article>
</template>

<style scoped>
.post-card {
	padding: var(--space-lg) 0;
	border-bottom: 1px solid var(--border-subtle);
}

.post-card:first-child {
	padding-top: 0;
}

.post-card:last-child {
	border-bottom: none;
}

.post-meta {
	display: flex;
	flex-wrap: wrap;
	align-items: center;
	gap: var(--space-sm);
	font-size: var(--text-caption);
	line-height: 16px;
	color: var(--text-tertiary);
	font-weight: 500;
}

.post-title {
	margin-top: var(--space-sm);
	font-size: var(--text-h2);
	line-height: var(--leading-h2);
	font-weight: 600;
	letter-spacing: -0.01em;
}

.post-title a {
	color: var(--text-primary);
}

.post-title a:hover {
	color: var(--accent);
}

.post-description {
	margin-top: var(--space-sm);
	font-size: var(--text-small);
	line-height: var(--leading-small);
	color: var(--text-secondary);
	display: -webkit-box;
	-webkit-line-clamp: 2;
	line-clamp: 2;
	-webkit-box-orient: vertical;
	overflow: hidden;
}

.post-more {
	display: inline-flex;
	align-items: center;
	gap: var(--space-xs);
	margin-top: var(--space-md);
	font-size: var(--text-small);
	line-height: var(--leading-small);
	font-weight: 500;
	color: var(--accent);
}

.post-more:hover {
	color: var(--accent-hover);
}
</style>
