<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { ArrowRight, ArrowUpRight, GitFork, Github, Send } from 'lucide-vue-next'
import ProjectCard from '@/components/ProjectCard.vue'
import PostCard from '@/components/PostCard.vue'
import { getPosts, getProjects, type PostSummary, type Project } from '@/service/api'

const projects = ref<Project[]>([])
const posts = ref<PostSummary[]>([])
const loading = ref(true)
const error = ref('')

const featuredProjects = computed(() => {
	const featured = projects.value.filter((p) => p.featured)
	return (featured.length ? featured : projects.value).slice(0, 3)
})

const latestPosts = computed(() => posts.value.slice(0, 3))

const socialLinks = [
	{ label: 'GitHub', href: 'https://github.com/DenisHikk', icon: Github },
	{ label: 'Forgejo', href: 'https://git.denlab.dev', icon: GitFork },
	{ label: 'Telegram', href: 'https://t.me/denlab', icon: Send },
]

async function load() {
	loading.value = true
	error.value = ''
	try {
		const [projectList, postList] = await Promise.all([getProjects(), getPosts()])
		projects.value = projectList
		posts.value = postList
	} catch (err) {
		error.value = err instanceof Error ? err.message : 'Failed to load content'
	} finally {
		loading.value = false
	}
}

onMounted(load)
</script>

<template>
	<div class="home">
		<div class="container">
			<section class="hero" aria-labelledby="hero-title">
				<h1 id="hero-title" class="hero-title">
					Hi, I'm Denis <span aria-hidden="true">👋</span>
				</h1>
				<p class="hero-subtitle">
					Go developer &amp; self-hosted enthusiast.<br />
					I build tools that solve real problems.
				</p>

				<div class="hero-actions">
					<RouterLink to="/projects" class="btn btn-primary">
						View projects
						<ArrowRight :size="16" :stroke-width="1.75" aria-hidden="true" />
					</RouterLink>
					<RouterLink to="/blog" class="btn btn-secondary">Read the blog</RouterLink>
				</div>

				<div class="hero-socials">
					<a
						v-for="link in socialLinks"
						:key="link.label"
						:href="link.href"
						class="hero-social"
						target="_blank"
						rel="noopener noreferrer"
					>
						<component :is="link.icon" :size="18" :stroke-width="1.75" aria-hidden="true" />
						{{ link.label }}
						<ArrowUpRight :size="14" :stroke-width="1.75" aria-hidden="true" />
					</a>
				</div>
			</section>

			<p v-if="error" class="error-box">
				{{ error }}
				<button type="button" class="btn btn-secondary" @click="load">Retry</button>
			</p>

			<section class="home-section" aria-labelledby="featured-title">
				<div class="section-header">
					<h2 id="featured-title" class="section-title">Featured projects</h2>
					<RouterLink to="/projects" class="section-link">
						All projects
						<ArrowRight :size="16" :stroke-width="1.75" aria-hidden="true" />
					</RouterLink>
				</div>

				<div v-if="loading" class="projects-grid">
					<div v-for="n in 3" :key="n" class="project-skeleton skeleton">
						<div class="skeleton-cover"></div>
						<div class="skeleton-body">
							<div class="skeleton-line" style="width: 55%"></div>
							<div class="skeleton-line" style="width: 90%"></div>
							<div class="skeleton-line" style="width: 75%"></div>
						</div>
					</div>
				</div>
				<div v-else class="projects-grid">
					<ProjectCard v-for="project in featuredProjects" :key="project.url" :project="project" />
				</div>
			</section>

			<section class="home-section home-posts-section" aria-labelledby="latest-title">
				<div class="section-header">
					<h2 id="latest-title" class="section-title">Latest posts</h2>
					<RouterLink to="/blog" class="section-link">
						All posts
						<ArrowRight :size="16" :stroke-width="1.75" aria-hidden="true" />
					</RouterLink>
				</div>

				<div v-if="loading" class="posts-skeleton">
					<div v-for="n in 3" :key="n" class="skeleton-line" style="width: 100%; height: 18px"></div>
					<div class="skeleton-line" style="width: 70%; height: 28px"></div>
					<div class="skeleton-line" style="width: 95%"></div>
				</div>
				<div v-else class="posts-list">
					<PostCard v-for="post in latestPosts" :key="post.slug" :post="post" />
				</div>
			</section>
		</div>
	</div>
</template>

<style scoped>
.home {
	padding-bottom: var(--space-lg);
}

.hero {
	padding: var(--space-2xl) 0;
	max-width: 720px;
}

.hero-title {
	font-size: var(--text-display);
	line-height: var(--leading-display);
	font-weight: 700;
	letter-spacing: -0.03em;
	color: var(--text-primary);
}

.hero-subtitle {
	margin-top: var(--space-md);
	font-size: var(--text-h3);
	line-height: var(--leading-h3);
	font-weight: 400;
	color: var(--text-secondary);
}

.hero-actions {
	display: flex;
	flex-wrap: wrap;
	gap: var(--space-md);
	margin-top: var(--space-lg);
}

.hero-socials {
	display: flex;
	flex-wrap: wrap;
	gap: var(--space-lg);
	margin-top: var(--space-lg);
}

.hero-social {
	display: inline-flex;
	align-items: center;
	gap: 6px;
	font-size: var(--text-caption);
	line-height: 16px;
	font-weight: 500;
	color: var(--text-tertiary);
}

.hero-social:hover {
	color: var(--accent);
}

.home-section {
	margin-bottom: var(--space-2xl);
}

.home-posts-section {
	max-width: var(--blog-list-width);
	margin-left: auto;
	margin-right: auto;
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

.posts-skeleton {
	display: flex;
	flex-direction: column;
	gap: var(--space-md);
}

.posts-list {
	display: flex;
	flex-direction: column;
}

.error-box {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: var(--space-md);
	margin-bottom: var(--space-xl);
	padding: var(--space-md);
	border: 1px solid var(--border);
	border-radius: var(--radius-card);
	background-color: var(--bg-surface);
	color: var(--text-secondary);
	font-size: var(--text-small);
}

@media (max-width: 599px) {
	.hero {
		padding: var(--space-xl) 0;
	}

	.hero-title {
		font-size: var(--text-h1);
		line-height: var(--leading-display);
	}

	.hero-subtitle {
		font-size: var(--text-body);
		line-height: var(--leading-body);
	}

	.home-section {
		margin-bottom: var(--space-xl);
	}

	.projects-grid {
		grid-template-columns: 1fr;
	}
}
</style>
