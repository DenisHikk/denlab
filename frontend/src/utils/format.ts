const monthsShort = [
	'янв',
	'фев',
	'мар',
	'апр',
	'мая',
	'июн',
	'июл',
	'авг',
	'сен',
	'окт',
	'ноя',
	'дек',
]

export function formatDate(isoDate: string): string {
	const date = new Date(`${isoDate}T00:00:00Z`)
	if (Number.isNaN(date.getTime())) return isoDate
	const month = monthsShort[date.getUTCMonth()] ?? ''
	return `${date.getUTCDate()} ${month} ${date.getUTCFullYear()}`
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
	active: 'Активен',
	archived: 'В архиве',
	wip: 'В работе',
}

export function statusLabel(status: string): string {
	return statusLabels[status] ?? status
}
