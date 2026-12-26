import type { GlobalThemeOverrides } from 'naive-ui'

export type ThemeTokens = {
	'--bg-base': string
	'--bg-surface': string
	'--bg-elevated': string
	'--bg-hover': string
	'--bg-active': string
	'--bg-code': string
	'--border': string
	'--border-subtle': string
	'--border-strong': string
	'--text-primary': string
	'--text-secondary': string
	'--text-tertiary': string
	'--text-inverse': string
	'--text-link': string
	'--accent': string
	'--accent-hover': string
	'--accent-soft': string
	'--accent-contrast': string
	'--status-active-bg': string
	'--status-active-text': string
	'--status-archived-bg': string
	'--status-archived-text': string
	'--status-wip-bg': string
	'--status-wip-text': string
	'--shadow-sm': string
	'--shadow-md': string
	'--shadow-lg': string
	'--code-text': string
	'--code-keyword': string
	'--code-string': string
	'--code-comment': string
	'--code-number': string
	'--code-function': string
	'--code-type': string
	'--code-attr': string
	'--code-builtin': string
	'--code-variable': string
	'--code-tag': string
	'--code-meta': string
	'--code-addition-bg': string
	'--code-deletion-bg': string
	'--lang-go': string
	'--lang-typescript': string
	'--lang-vue': string
	'--lang-python': string
	'--lang-rust': string
	'--lang-shell': string
	'--lang-docker': string
	'--lang-other': string
}

const languageColors: Pick<
	ThemeTokens,
	| '--lang-go'
	| '--lang-typescript'
	| '--lang-vue'
	| '--lang-python'
	| '--lang-rust'
	| '--lang-shell'
	| '--lang-docker'
	| '--lang-other'
> = {
	'--lang-go': '#00ADD8',
	'--lang-typescript': '#3178C6',
	'--lang-vue': '#3178C6',
	'--lang-python': '#3776AB',
	'--lang-rust': '#DEA584',
	'--lang-shell': '#89E051',
	'--lang-docker': '#2496ED',
	'--lang-other': '#94A3B8',
}

export const lightTokens: ThemeTokens = {
	'--bg-base': '#FFFFFF',
	'--bg-surface': '#F8FAFC',
	'--bg-elevated': '#FFFFFF',
	'--bg-hover': '#F1F5F9',
	'--bg-active': '#E0E7FF',
	'--bg-code': '#F8FAFC',
	'--border': '#E2E8F0',
	'--border-subtle': '#F1F5F9',
	'--border-strong': '#CBD5E1',
	'--text-primary': '#0F172A',
	'--text-secondary': '#475569',
	'--text-tertiary': '#94A3B8',
	'--text-inverse': '#FFFFFF',
	'--text-link': '#4F46E5',
	'--accent': '#4F46E5',
	'--accent-hover': '#4338CA',
	'--accent-soft': '#EEF2FF',
	'--accent-contrast': '#FFFFFF',
	'--status-active-bg': '#DCFCE7',
	'--status-active-text': '#166534',
	'--status-archived-bg': '#F1F5F9',
	'--status-archived-text': '#475569',
	'--status-wip-bg': '#FEF3C7',
	'--status-wip-text': '#92400E',
	'--shadow-sm': '0 1px 2px rgba(15,23,42,0.04)',
	'--shadow-md': '0 4px 12px rgba(15,23,42,0.08)',
	'--shadow-lg': '0 12px 32px rgba(15,23,42,0.12)',
	'--code-text': '#24292F',
	'--code-keyword': '#CF222E',
	'--code-string': '#0A3069',
	'--code-comment': '#6E7781',
	'--code-number': '#0550AE',
	'--code-function': '#8250DF',
	'--code-type': '#953800',
	'--code-attr': '#0550AE',
	'--code-builtin': '#0550AE',
	'--code-variable': '#953800',
	'--code-tag': '#116329',
	'--code-meta': '#57606A',
	'--code-addition-bg': '#DAFBE1',
	'--code-deletion-bg': '#FFEBE9',
	...languageColors,
}

export const darkTokens: ThemeTokens = {
	'--bg-base': '#0F172A',
	'--bg-surface': '#1E293B',
	'--bg-elevated': '#273549',
	'--bg-hover': '#334155',
	'--bg-active': '#3730A3',
	'--bg-code': '#0B1220',
	'--border': '#334155',
	'--border-subtle': '#1E293B',
	'--border-strong': '#475569',
	'--text-primary': '#F1F5F9',
	'--text-secondary': '#94A3B8',
	'--text-tertiary': '#64748B',
	'--text-inverse': '#0F172A',
	'--text-link': '#818CF8',
	'--accent': '#4F46E5',
	'--accent-hover': '#4338CA',
	'--accent-soft': '#1E1B4B',
	'--accent-contrast': '#FFFFFF',
	'--status-active-bg': '#14532D',
	'--status-active-text': '#86EFAC',
	'--status-archived-bg': '#1E293B',
	'--status-archived-text': '#94A3B8',
	'--status-wip-bg': '#713F12',
	'--status-wip-text': '#FDE68A',
	'--shadow-sm': '0 1px 2px rgba(0,0,0,0.3)',
	'--shadow-md': '0 4px 12px rgba(0,0,0,0.4)',
	'--shadow-lg': '0 12px 32px rgba(0,0,0,0.5)',
	'--code-text': '#E6EDF3',
	'--code-keyword': '#FF7B72',
	'--code-string': '#A5D6FF',
	'--code-comment': '#8B949E',
	'--code-number': '#79C0FF',
	'--code-function': '#D2A8FF',
	'--code-type': '#FFA657',
	'--code-attr': '#79C0FF',
	'--code-builtin': '#79C0FF',
	'--code-variable': '#FFA657',
	'--code-tag': '#7EE787',
	'--code-meta': '#8B949E',
	'--code-addition-bg': '#033A16',
	'--code-deletion-bg': '#67060C',
	...languageColors,
}

export const themeOverrides: GlobalThemeOverrides = {
	common: {
		primaryColor: '#4F46E5',
		primaryColorHover: '#4338CA',
		primaryColorPressed: '#3730A3',
		primaryColorSuppl: '#4F46E5',
		bodyColor: '#FFFFFF',
		cardColor: '#F8FAFC',
		textColorBase: '#0F172A',
		textColor2: '#475569',
		textColor3: '#94A3B8',
		borderColor: '#E2E8F0',
		dividerColor: '#F1F5F9',
		hoverColor: '#F1F5F9',
		fontFamily: "'Inter', -apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif",
		fontFamilyMono: "'JetBrains Mono', ui-monospace, SFMono-Regular, Menlo, monospace",
		fontSize: '14px',
		fontSizeMini: '12px',
		fontSizeTiny: '12px',
		fontSizeSmall: '13px',
		fontSizeMedium: '14px',
		fontSizeLarge: '16px',
		fontSizeHuge: '20px',
		borderRadius: '6px',
		borderRadiusSmall: '4px',
		heightTiny: '28px',
		heightSmall: '32px',
		heightMedium: '36px',
		heightLarge: '40px',
	},
	Card: {
		borderColor: '#E2E8F0',
		borderRadius: '8px',
		paddingMedium: '24px',
	},
	Button: {
		borderRadiusMedium: '6px',
		fontWeight: '500',
	},
	Tag: {
		borderRadius: '12px',
		fontSizeMedium: '12px',
	},
	Menu: {
		itemColorHover: '#F1F5F9',
		itemColorActive: '#E0E7FF',
		itemTextColorActive: '#4F46E5',
		itemIconColorActive: '#4F46E5',
		borderRadius: '6px',
	},
	Input: {
		heightMedium: '36px',
		borderRadius: '6px',
		border: '1px solid #E2E8F0',
		borderHover: '1px solid #4F46E5',
		borderFocus: '1px solid #4F46E5',
		boxShadowFocus: '0 0 0 2px #EEF2FF',
		color: '#FFFFFF',
		colorFocus: '#FFFFFF',
		textColor: '#0F172A',
		placeholderColor: '#94A3B8',
		caretColor: '#4F46E5',
	},
}

export const darkThemeOverrides: GlobalThemeOverrides = {
	common: {
		primaryColor: '#4F46E5',
		primaryColorHover: '#4338CA',
		primaryColorPressed: '#3730A3',
		primaryColorSuppl: '#4F46E5',
		bodyColor: '#0F172A',
		cardColor: '#1E293B',
		textColorBase: '#F1F5F9',
		textColor2: '#94A3B8',
		textColor3: '#64748B',
		borderColor: '#334155',
		dividerColor: '#1E293B',
		hoverColor: '#334155',
		fontFamily: "'Inter', -apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif",
		fontFamilyMono: "'JetBrains Mono', ui-monospace, SFMono-Regular, Menlo, monospace",
		fontSize: '14px',
		fontSizeMini: '12px',
		fontSizeTiny: '12px',
		fontSizeSmall: '13px',
		fontSizeMedium: '14px',
		fontSizeLarge: '16px',
		fontSizeHuge: '20px',
		borderRadius: '6px',
		borderRadiusSmall: '4px',
		heightTiny: '28px',
		heightSmall: '32px',
		heightMedium: '36px',
		heightLarge: '40px',
	},
	Card: {
		borderColor: '#334155',
		borderRadius: '8px',
		paddingMedium: '24px',
	},
	Button: {
		borderRadiusMedium: '6px',
		fontWeight: '500',
	},
	Tag: {
		borderRadius: '12px',
		fontSizeMedium: '12px',
	},
	Menu: {
		itemColorHover: '#334155',
		itemColorActive: '#3730A3',
		itemTextColorActive: '#818CF8',
		itemIconColorActive: '#818CF8',
		borderRadius: '6px',
	},
	Input: {
		heightMedium: '36px',
		borderRadius: '6px',
		border: '1px solid #334155',
		borderHover: '1px solid #4F46E5',
		borderFocus: '1px solid #4F46E5',
		boxShadowFocus: '0 0 0 2px #1E1B4B',
		color: '#1E293B',
		colorFocus: '#1E293B',
		textColor: '#F1F5F9',
		placeholderColor: '#64748B',
		caretColor: '#818CF8',
	},
}

export function getThemeTokens(isDark: boolean): ThemeTokens {
	return isDark ? darkTokens : lightTokens
}

export function applyThemeToDocument(isDark: boolean) {
	const root = document.documentElement
	const tokens = getThemeTokens(isDark)
	for (const [key, value] of Object.entries(tokens)) {
		root.style.setProperty(key, value)
	}
	root.dataset.theme = isDark ? 'dark' : 'light'
	root.style.colorScheme = isDark ? 'dark' : 'light'
}
