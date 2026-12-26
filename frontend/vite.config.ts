import { fileURLToPath, URL } from 'node:url'

import { defineConfig } from 'vite'
import type { Plugin } from 'vite'
import vue from '@vitejs/plugin-vue'

function devMetaDefaults(): Plugin {
	const defaults: Record<string, string> = {
		'__META_TITLE__': 'DenLab — Денис, Go-разработчик и энтузиаст self-hosted',
		'__META_DESCRIPTION__':
			'Личное портфолио и технический блог Дениса: инструменты на Go, self-hosted инфраструктура и заметки о разработке.',
		'__META_URL__': 'http://localhost:5173/',
		'__META_TYPE__': 'website',
	}
	return {
		name: 'dev-meta-defaults',
		apply: 'serve',
		transformIndexHtml(html) {
			let result = html
			for (const [token, value] of Object.entries(defaults)) {
				result = result.replaceAll(token, value)
			}
			return result
		},
	}
}

// https://vite.dev/config/
export default defineConfig({
	plugins: [vue(), devMetaDefaults()],
	server: {
		proxy: {
			'/api': {
				target: 'http://localhost:8081/',
				changeOrigin: true,
			},
		},
	},
	resolve: {
		alias: {
			'@': fileURLToPath(new URL('./src', import.meta.url)),
		},
	},
})
