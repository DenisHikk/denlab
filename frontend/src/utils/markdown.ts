import MarkdownIt from 'markdown-it'
import hljs from 'highlight.js/lib/core'
import go from 'highlight.js/lib/languages/go'
import typescript from 'highlight.js/lib/languages/typescript'
import javascript from 'highlight.js/lib/languages/javascript'
import xml from 'highlight.js/lib/languages/xml'
import css from 'highlight.js/lib/languages/css'
import bash from 'highlight.js/lib/languages/bash'
import yaml from 'highlight.js/lib/languages/yaml'
import json from 'highlight.js/lib/languages/json'
import dockerfile from 'highlight.js/lib/languages/dockerfile'
import python from 'highlight.js/lib/languages/python'
import rust from 'highlight.js/lib/languages/rust'
import sql from 'highlight.js/lib/languages/sql'
import markdown from 'highlight.js/lib/languages/markdown'
import nginx from 'highlight.js/lib/languages/nginx'
import ini from 'highlight.js/lib/languages/ini'

hljs.registerLanguage('go', go)
hljs.registerLanguage('typescript', typescript)
hljs.registerLanguage('javascript', javascript)
hljs.registerLanguage('xml', xml)
hljs.registerLanguage('html', xml)
hljs.registerLanguage('css', css)
hljs.registerLanguage('bash', bash)
hljs.registerLanguage('shell', bash)
hljs.registerLanguage('sh', bash)
hljs.registerLanguage('yaml', yaml)
hljs.registerLanguage('yml', yaml)
hljs.registerLanguage('json', json)
hljs.registerLanguage('dockerfile', dockerfile)
hljs.registerLanguage('docker', dockerfile)
hljs.registerLanguage('python', python)
hljs.registerLanguage('rust', rust)
hljs.registerLanguage('sql', sql)
hljs.registerLanguage('markdown', markdown)
hljs.registerLanguage('md', markdown)
hljs.registerLanguage('nginx', nginx)
hljs.registerLanguage('ini', ini)
hljs.registerLanguage('toml', ini)

export interface TocItem {
	id: string
	text: string
	level: number
}

interface RenderEnv {
	toc: TocItem[]
	slugCounts: Record<string, number>
	[key: string | symbol]: unknown
}

const copyIconSvg =
	'<svg class="icon-copy" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect width="14" height="14" x="8" y="8" rx="2" ry="2"/><path d="M4 16c-1.1 0-2-.9-2-2V4c0-1.1.9-2 2-2h10c1.1 0 2 .9 2 2"/></svg>'
const checkIconSvg =
	'<svg class="icon-check" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M20 6 9 17l-5-5"/></svg>'

function escapeHtml(value: string): string {
	return value
		.replaceAll('&', '&amp;')
		.replaceAll('<', '&lt;')
		.replaceAll('>', '&gt;')
		.replaceAll('"', '&quot;')
		.replaceAll("'", '&#39;')
}

function slugifyHeading(text: string): string {
	const base = text
		.toLowerCase()
		.trim()
		.replace(/[^\p{L}\p{N}]+/gu, '-')
		.replace(/^-+|-+$/g, '')
	return base || 'section'
}

function uniqueSlug(text: string, env: RenderEnv): string {
	const base = slugifyHeading(text)
	const count = env.slugCounts[base] ?? 0
	env.slugCounts[base] = count + 1
	return count === 0 ? base : `${base}-${count}`
}

function highlightCode(code: string, lang: string): string {
	const language = lang ? lang.toLowerCase() : ''
	if (language && hljs.getLanguage(language)) {
		try {
			return hljs.highlight(code, { language, ignoreIllegals: true }).value
		} catch {
			return escapeHtml(code)
		}
	}
	return escapeHtml(code)
}

const markdownIt = new MarkdownIt({
	html: false,
	linkify: true,
	breaks: false,
	typographer: false,
})

markdownIt.renderer.rules.heading_open = (tokens, idx, _options, env, _self) => {
	const token = tokens[idx]!
	const level = Number(token.tag.slice(1)) || 2
	const inline = tokens[idx + 1]
	const text = inline?.content ?? ''
	const renderEnv = env as unknown as RenderEnv
	const id = uniqueSlug(text, renderEnv)
	if (level === 2 || level === 3) {
		renderEnv.toc.push({ id, text, level })
	}
	return `<h${level} id="${id}" class="article-heading"><a class="heading-anchor" href="#${id}" aria-hidden="true" tabindex="-1">#</a>`
}

markdownIt.renderer.rules.heading_close = (tokens, idx, _options, _env, _self) => {
	const tag = tokens[idx]?.tag ?? 'h2'
	return `</${tag}>`
}

markdownIt.renderer.rules.fence = (tokens, idx) => {
	const token = tokens[idx]!
	const info = token.info ? token.info.trim() : ''
	const lang = (info.split(/\s+/)[0] ?? '').toLowerCase()
	const code = token.content.replace(/\n$/, '')
	const highlighted = highlightCode(code, lang)
	const lineCount = Math.max(1, code.split('\n').length)
	const gutter = Array.from({ length: lineCount }, (_, i) => String(i + 1)).join('\n')
	const languageLabel = lang || 'text'
	return `<div class="code-block">
<figure class="code-figure">
<figcaption class="code-header"><span class="code-lang">${escapeHtml(languageLabel)}</span><button class="code-copy" type="button" aria-label="Скопировать код" title="Скопировать код">${copyIconSvg}${checkIconSvg}</button></figcaption>
<div class="code-scroll"><div class="code-gutter" aria-hidden="true">${gutter}</div><pre class="code-pre"><code class="hljs language-${escapeHtml(languageLabel)}">${highlighted}</code></pre></div>
</figure>
</div>`
}

markdownIt.renderer.rules.link_open = (tokens, idx, options, _env, self) => {
	const token = tokens[idx]!
	const href = String(token.attrGet('href') ?? '')
	if (/^https?:\/\//i.test(href)) {
		token.attrSet('target', '_blank')
		token.attrSet('rel', 'noopener noreferrer')
		token.attrJoin('class', 'article-external')
	}
	return self.renderToken(tokens, idx, options)
}

export function renderArticle(markdown: string): { html: string; toc: TocItem[] } {
	const env: RenderEnv = { toc: [], slugCounts: {} }
	const html = markdownIt.render(markdown, env)
	return { html, toc: env.toc }
}
