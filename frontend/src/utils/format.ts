const dateFormatter = new Intl.DateTimeFormat('en-GB', {
	day: 'numeric',
	month: 'short',
	year: 'numeric',
})

export function formatDate(isoDate: string): string {
	const date = new Date(`${isoDate}T00:00:00Z`)
	if (Number.isNaN(date.getTime())) return isoDate
	return dateFormatter.format(date)
}

export function yearOf(isoDate: string): string {
	const date = new Date(`${isoDate}T00:00:00Z`)
	if (Number.isNaN(date.getTime())) return isoDate.slice(0, 4)
	return String(date.getUTCFullYear())
}

const languageTokenMap: Record<string, string> = {
	go: '--lang-go',
	typescript: '--lang-typescript',
	ts: '--lang-typescript',
	javascript: '--lang-typescript',
	js: '--lang-typescript',
	vue: '--lang-vue',
	'vue 3': '--lang-vue',
	python: '--lang-python',
	rust: '--lang-rust',
	shell: '--lang-shell',
	bash: '--lang-shell',
	sh: '--lang-shell',
	docker: '--lang-docker',
}

export function languageColorToken(languageOrTag: string): string {
	const key = languageOrTag.trim().toLowerCase()
	return `var(${languageTokenMap[key] ?? '--lang-other'})`
}

const statusLabels: Record<string, string> = {
	active: 'Active',
	archived: 'Archived',
	wip: 'WIP',
}

export function statusLabel(status: string): string {
	return statusLabels[status] ?? status
}

export function sourceLabel(source: string): string {
	if (source === 'github') return 'GitHub'
	if (source === 'forgejo') return 'Forgejo'
	return source
}
