<script setup lang="ts">
import { ArrowUpRight, GitFork, Github, Rss, Send } from 'lucide-vue-next'

const socialLinks = [
	{ label: 'GitHub', href: 'https://github.com/DenisHikk', icon: Github, external: true },
	{ label: 'Forgejo', href: 'https://git.denlab.dev', icon: GitFork, external: true },
	{ label: 'Telegram', href: 'https://t.me/denlab', icon: Send, external: true },
	{ label: 'RSS', href: '/rss.xml', icon: Rss, external: false },
]
</script>

<template>
	<footer class="footer">
		<div class="container footer-inner">
			<div class="footer-brand">
				<RouterLink to="/" class="footer-logo">
					<span class="logo-mark" aria-hidden="true">◆</span>
					DenLab
				</RouterLink>
				<p class="footer-tagline">Built with Go, Vue 3 and too much coffee.</p>
			</div>

			<nav class="footer-links" aria-label="Social links">
				<a
					v-for="link in socialLinks"
					:key="link.label"
					:href="link.href"
					class="footer-link"
					:target="link.external ? '_blank' : undefined"
					:rel="link.external ? 'noopener noreferrer' : undefined"
				>
					<component :is="link.icon" :size="16" :stroke-width="1.75" />
					{{ link.label }}
					<ArrowUpRight v-if="link.external" :size="14" :stroke-width="1.75" />
				</a>
			</nav>

			<p class="footer-copy">© 2026 Denis. Content: CC BY-SA 4.0</p>
		</div>
	</footer>
</template>

<style scoped>
.footer {
	margin-top: var(--space-2xl);
	border-top: 1px solid var(--border);
	transition: border-color var(--transition-theme) ease;
}

.footer-inner {
	display: flex;
	flex-direction: column;
	gap: var(--space-md);
	padding-top: var(--space-xl);
	padding-bottom: var(--space-xl);
}

.footer-brand {
	display: flex;
	flex-direction: column;
	gap: var(--space-xs);
}

.footer-logo {
	display: inline-flex;
	align-items: center;
	gap: var(--space-sm);
	width: fit-content;
	font-weight: 700;
	font-size: var(--text-body);
	color: var(--text-primary);
}

.footer-logo:hover {
	color: var(--text-primary);
}

.logo-mark {
	color: var(--accent);
}

.footer-tagline {
	font-size: var(--text-small);
	color: var(--text-secondary);
}

.footer-links {
	display: flex;
	flex-wrap: wrap;
	gap: var(--space-lg);
	padding: var(--space-sm) 0;
}

.footer-link {
	display: inline-flex;
	align-items: center;
	gap: 6px;
	font-size: var(--text-small);
	color: var(--text-secondary);
}

.footer-link:hover {
	color: var(--accent);
}

.footer-copy {
	font-size: var(--text-caption);
	line-height: 16px;
	color: var(--text-tertiary);
}

@media (max-width: 599px) {
	.footer {
		margin-top: var(--space-xl);
	}

	.footer-inner {
		padding-top: var(--space-lg);
		padding-bottom: var(--space-lg);
	}
}
</style>
