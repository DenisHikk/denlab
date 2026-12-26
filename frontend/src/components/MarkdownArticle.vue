<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useMessage } from 'naive-ui'
import { renderArticle } from '@/utils/markdown'

const props = defineProps<{
	content: string
}>()

const message = useMessage()
const articleEl = ref<HTMLElement | null>(null)
const activeId = ref('')

const rendered = computed(() => renderArticle(props.content))

let observer: IntersectionObserver | null = null
let copiedTimer: number | undefined

function disconnectObserver() {
	if (observer) {
		observer.disconnect()
		observer = null
	}
}

function setupSpy() {
	disconnectObserver()
	const root = articleEl.value
	const toc = rendered.value.toc
	if (!root || toc.length === 0) {
		activeId.value = ''
		return
	}
	activeId.value = toc[0]?.id ?? ''

	if (typeof IntersectionObserver === 'undefined') return

	const headings = Array.from(root.querySelectorAll<HTMLElement>('h2[id], h3[id]'))
	const visibility = new Map<string, boolean>()
	observer = new IntersectionObserver(
		(entries) => {
			for (const entry of entries) {
				visibility.set(entry.target.id, entry.isIntersecting)
			}
			const current = headings.find((heading) => visibility.get(heading.id))
			if (current) {
				activeId.value = current.id
			}
		},
		{ rootMargin: '-80px 0px -70% 0px', threshold: [0, 1] },
	)
	headings.forEach((heading) => observer?.observe(heading))
}

function handleClick(event: MouseEvent) {
	const target = event.target as HTMLElement | null
	const button = target?.closest<HTMLButtonElement>('.code-copy')
	if (!button || !articleEl.value?.contains(button)) return
	const code = button.closest('.code-block')?.querySelector('pre code')
	const text = code?.textContent ?? ''
	if (!navigator.clipboard?.writeText) {
		message.error('Буфер обмена недоступен')
		return
	}
	navigator.clipboard
		.writeText(text)
		.then(() => {
			button.classList.add('copied')
			message.success('Код скопирован')
			if (copiedTimer) window.clearTimeout(copiedTimer)
			copiedTimer = window.setTimeout(() => {
				button.classList.remove('copied')
			}, 1600)
		})
		.catch(() => {
			message.error('Не удалось скопировать код')
		})
}

onMounted(() => {
	nextTick(setupSpy)
})

watch(rendered, () => {
	nextTick(setupSpy)
})

onBeforeUnmount(() => {
	disconnectObserver()
	if (copiedTimer) window.clearTimeout(copiedTimer)
})
</script>

<template>
	<div class="article-layout">
		<article ref="articleEl" class="article-body" @click="handleClick" v-html="rendered.html"></article>

		<aside v-if="rendered.toc.length" class="toc" aria-label="На этой странице">
			<p class="toc-title">На этой странице</p>
			<nav>
				<ul class="toc-list">
					<li
						v-for="item in rendered.toc"
						:key="item.id"
						class="toc-item"
						:class="[`toc-level-${item.level}`, { 'is-active': activeId === item.id }]"
					>
						<a :href="`#${item.id}`" class="toc-link">{{ item.text }}</a>
					</li>
				</ul>
			</nav>
		</aside>
	</div>
</template>

<style scoped>
.article-layout {
	display: grid;
	grid-template-columns: minmax(0, var(--article-width)) var(--toc-width);
	gap: var(--space-xl);
	align-items: start;
	justify-content: center;
}

.article-body {
	min-width: 0;
	font-size: var(--text-body);
	line-height: var(--leading-body);
	color: var(--text-primary);
	overflow-wrap: break-word;
}

.article-body :deep(p) {
	margin: 0 0 var(--space-lg);
}

.article-body :deep(a) {
	color: var(--text-link);
	text-decoration: underline;
	text-underline-offset: 2px;
}

.article-body :deep(a:hover) {
	color: var(--accent-hover);
}

.article-body :deep(a.article-external)::after {
	content: ' ↗';
	font-size: 0.85em;
}

.article-body :deep(ul),
.article-body :deep(ol) {
	margin: 0 0 var(--space-lg);
	padding-left: var(--space-lg);
}

.article-body :deep(li) {
	margin-bottom: var(--space-sm);
}

.article-body :deep(li::marker) {
	color: var(--text-tertiary);
}

.article-body :deep(blockquote) {
	margin: var(--space-lg) 0;
	padding: var(--space-sm) var(--space-md);
	border-left: 3px solid var(--accent);
	border-radius: 0 var(--radius-card) var(--radius-card) 0;
	background-color: var(--bg-surface);
	color: var(--text-secondary);
}

.article-body :deep(blockquote p:last-child) {
	margin-bottom: 0;
}

.article-body :deep(hr) {
	margin: var(--space-xl) 0;
	border: none;
	border-top: 1px solid var(--border);
}

.article-body :deep(img) {
	max-width: 100%;
	height: auto;
	border-radius: var(--radius-card);
}

.article-body :deep(table) {
	width: 100%;
	border-collapse: collapse;
	margin: 0 0 var(--space-lg);
	font-size: var(--text-small);
	line-height: var(--leading-small);
}

.article-body :deep(th),
.article-body :deep(td) {
	padding: var(--space-sm) 12px;
	border: 1px solid var(--border);
	text-align: left;
}

.article-body :deep(th) {
	background-color: var(--bg-surface);
	font-weight: 600;
}

/* Headings */
.article-body :deep(.article-heading) {
	position: relative;
	scroll-margin-top: 88px;
	color: var(--text-primary);
	font-weight: 600;
	letter-spacing: -0.01em;
}

.article-body :deep(h2) {
	margin: var(--space-xl) 0 var(--space-md);
	font-size: var(--text-h2);
	line-height: var(--leading-h2);
}

.article-body :deep(h3) {
	margin: var(--space-xl) 0 12px;
	font-size: var(--text-h3);
	line-height: var(--leading-h3);
}

.article-body :deep(h4) {
	margin: var(--space-lg) 0 var(--space-sm);
	font-size: var(--text-h4);
	line-height: 24px;
}

.article-body :deep(.heading-anchor) {
	position: absolute;
	left: -1.15em;
	color: var(--text-tertiary);
	text-decoration: none;
	opacity: 0;
	transition: opacity var(--transition-fast) ease, color var(--transition-fast) ease;
}

.article-body :deep(.article-heading:hover .heading-anchor),
.article-body :deep(.heading-anchor:focus) {
	opacity: 1;
	color: var(--accent);
}

/* Inline code */
.article-body :deep(code) {
	font-family: var(--font-mono);
	font-size: 14px;
	line-height: var(--leading-small);
	padding: 2px 6px;
	border-radius: var(--radius-sm);
	background-color: var(--bg-hover);
	color: var(--text-primary);
}

/* Code blocks */
.article-body :deep(.code-block) {
	margin: 0 0 var(--space-lg);
	border: 1px solid var(--border);
	border-radius: var(--radius-card);
	overflow: hidden;
	background-color: var(--bg-code);
}

.article-body :deep(.code-figure) {
	margin: 0;
}

.article-body :deep(.code-header) {
	display: flex;
	align-items: center;
	justify-content: space-between;
	padding: 6px 12px;
	border-bottom: 1px solid var(--border-subtle);
	background-color: var(--bg-code);
}

.article-body :deep(.code-lang) {
	font-family: var(--font-mono);
	font-size: var(--text-caption);
	line-height: 16px;
	font-weight: 500;
	letter-spacing: 0.05em;
	text-transform: uppercase;
	color: var(--text-tertiary);
}

.article-body :deep(.code-copy) {
	display: inline-flex;
	align-items: center;
	justify-content: center;
	width: 28px;
	height: 28px;
	padding: 0;
	border: none;
	border-radius: var(--radius-btn);
	background-color: transparent;
	color: var(--text-tertiary);
	cursor: pointer;
	transition: background-color var(--transition-fast) ease, color var(--transition-fast) ease;
}

.article-body :deep(.code-copy:hover) {
	background-color: var(--bg-hover);
	color: var(--text-primary);
}

.article-body :deep(.code-copy .icon-check) {
	display: none;
}

.article-body :deep(.code-copy.copied .icon-copy) {
	display: none;
}

.article-body :deep(.code-copy.copied .icon-check) {
	display: block;
	color: var(--accent);
}

.article-body :deep(.code-scroll) {
	display: flex;
	overflow-x: auto;
	background-color: var(--bg-code);
	font-family: var(--font-mono);
	font-size: 14px;
	line-height: 22px;
}

.article-body :deep(.code-gutter) {
	position: sticky;
	left: 0;
	z-index: 1;
	flex-shrink: 0;
	padding: 12px var(--space-sm) 12px 14px;
	text-align: right;
	white-space: pre;
	color: var(--text-tertiary);
	background-color: var(--bg-code);
	border-right: 1px solid var(--border-subtle);
	user-select: none;
	font-family: var(--font-mono);
	font-size: 14px;
	line-height: 22px;
}

.article-body :deep(.code-pre) {
	margin: 0;
	padding: 12px var(--space-md);
	flex: 1;
	min-width: 0;
	overflow: visible;
	background: transparent;
}

.article-body :deep(.code-pre code) {
	display: block;
	padding: 0;
	border-radius: 0;
	background: transparent;
	font-family: var(--font-mono);
	font-size: 14px;
	line-height: 22px;
	color: var(--code-text);
	white-space: pre;
}

/* highlight.js token colors mapped to theme tokens */
.article-body :deep(.hljs) {
	color: var(--code-text);
}

.article-body :deep(.hljs-keyword),
.article-body :deep(.hljs-selector-tag),
.article-body :deep(.hljs-literal),
.article-body :deep(.hljs-doctag) {
	color: var(--code-keyword);
}

.article-body :deep(.hljs-string),
.article-body :deep(.hljs-regexp),
.article-body :deep(.hljs-char.escape_) {
	color: var(--code-string);
}

.article-body :deep(.hljs-comment),
.article-body :deep(.hljs-quote) {
	color: var(--code-comment);
	font-style: italic;
}

.article-body :deep(.hljs-number),
.article-body :deep(.hljs-symbol),
.article-body :deep(.hljs-bullet) {
	color: var(--code-number);
}

.article-body :deep(.hljs-title),
.article-body :deep(.hljs-title.function_),
.article-body :deep(.hljs-section) {
	color: var(--code-function);
}

.article-body :deep(.hljs-type),
.article-body :deep(.hljs-title.class_),
.article-body :deep(.hljs-class .hljs-title),
.article-body :deep(.hljs-built_in) {
	color: var(--code-type);
}

.article-body :deep(.hljs-attr),
.article-body :deep(.hljs-attribute),
.article-body :deep(.hljs-selector-attr),
.article-body :deep(.hljs-selector-class),
.article-body :deep(.hljs-selector-id),
.article-body :deep(.hljs-selector-pseudo) {
	color: var(--code-attr);
}

.article-body :deep(.hljs-variable),
.article-body :deep(.hljs-template-variable),
.article-body :deep(.hljs-params) {
	color: var(--code-variable);
}

.article-body :deep(.hljs-tag),
.article-body :deep(.hljs-name) {
	color: var(--code-tag);
}

.article-body :deep(.hljs-meta),
.article-body :deep(.hljs-meta .hljs-keyword) {
	color: var(--code-meta);
}

.article-body :deep(.hljs-meta .hljs-string) {
	color: var(--code-string);
}

.article-body :deep(.hljs-addition) {
	color: var(--status-active-text);
	background-color: var(--code-addition-bg);
}

.article-body :deep(.hljs-deletion) {
	color: var(--status-wip-text);
	background-color: var(--code-deletion-bg);
}

/* TOC */
.toc {
	position: sticky;
	top: 80px;
	align-self: start;
	max-height: calc(100vh - 104px);
	overflow-y: auto;
}

.toc-title {
	margin-bottom: var(--space-sm);
	font-size: var(--text-caption);
	line-height: 16px;
	font-weight: 500;
	letter-spacing: 0.05em;
	text-transform: uppercase;
	color: var(--text-tertiary);
}

.toc-list {
	list-style: none;
	margin: 0;
	padding: 0;
	border-left: 1px solid var(--border);
}

.toc-item {
	margin: 0;
}

.toc-link {
	display: block;
	padding: 6px 0 6px 12px;
	margin-left: -1px;
	border-left: 2px solid transparent;
	font-size: var(--text-small);
	line-height: var(--leading-small);
	color: var(--text-secondary);
	text-decoration: none;
	transition: color var(--transition-fast) ease, border-color var(--transition-fast) ease;
}

.toc-link:hover {
	color: var(--text-primary);
}

.toc-level-3 .toc-link {
	padding-left: 28px;
}

.toc-item.is-active .toc-link {
	color: var(--accent);
	border-left-color: var(--accent);
	font-weight: 500;
}

@media (max-width: 1199px) {
	.article-layout {
		grid-template-columns: minmax(0, var(--article-width));
	}

	.toc {
		display: none;
	}
}

@media (max-width: 599px) {
	.article-body :deep(p) {
		margin-bottom: var(--space-md);
	}

	.article-body :deep(h2) {
		margin-top: var(--space-lg);
	}

	.article-body :deep(.heading-anchor) {
		display: none;
	}
}
</style>
