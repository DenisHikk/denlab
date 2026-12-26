import type { GlobalThemeOverrides } from 'naive-ui'

declare module 'naive-ui' {
	interface CustomThemeCommonVars {
		borderStrongColor: string
		textLinkColor: string
		textInverseColor: string
		accentSoftColor: string
		accentContrastColor: string
		statusActiveBg: string
		statusActiveText: string
		statusArchivedBg: string
		statusArchivedText: string
		statusWipBg: string
		statusWipText: string
		codeText: string
		codeKeyword: string
		codeString: string
		codeComment: string
		codeNumber: string
		codeFunction: string
		codeType: string
		codeAttr: string
		codeBuiltin: string
		codeVariable: string
		codeTag: string
		codeMeta: string
		codeAdditionBg: string
		codeDeletionBg: string
		langGo: string
		langTypeScript: string
		langVue: string
		langPython: string
		langRust: string
		langShell: string
		langDocker: string
		langOther: string
	}
}

const languageColors = {
	langGo: '#00ADD8',
	langTypeScript: '#3178C6',
	langVue: '#3178C6',
	langPython: '#3776AB',
	langRust: '#DEA584',
	langShell: '#89E051',
	langDocker: '#2496ED',
	langOther: '#94A3B8',
}

const baseCommon = {
	fontFamily: "'Inter', -apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif",
	fontFamilyMono: "'JetBrains Mono', ui-monospace, SFMono-Regular, Menlo, monospace",
	fontSize: '14px',
	fontSizeMini: '12px',
	fontSizeTiny: '12px',
	fontSizeSmall: '13px',
	fontSizeMedium: '14px',
	fontSizeLarge: '16px',
	fontSizeHuge: '20px',
	lineHeight: '1.6',
	fontWeight: '400',
	fontWeightStrong: '600',
	borderRadius: '6px',
	borderRadiusSmall: '4px',
	heightTiny: '28px',
	heightSmall: '32px',
	heightMedium: '36px',
	heightLarge: '40px',
}

const lightComponentOverrides: GlobalThemeOverrides = {
	Card: {
		borderColor: '#E2E8F0',
		borderRadius: '8px',
		paddingMedium: '24px',
		color: '#F8FAFC',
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

const darkComponentOverrides: GlobalThemeOverrides = {
	Card: {
		borderColor: '#334155',
		borderRadius: '8px',
		paddingMedium: '24px',
		color: '#1E293B',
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

export const themeOverrides: GlobalThemeOverrides = {
	...lightComponentOverrides,
	common: {
		...baseCommon,
		baseColor: '#FFFFFF',
		primaryColor: '#4F46E5',
		primaryColorHover: '#4338CA',
		primaryColorPressed: '#3730A3',
		primaryColorSuppl: '#4F46E5',
		infoColor: '#4F46E5',
		infoColorHover: '#4338CA',
		infoColorPressed: '#3730A3',
		infoColorSuppl: '#4F46E5',
		successColor: '#16A34A',
		successColorHover: '#15803D',
		successColorPressed: '#166534',
		successColorSuppl: '#16A34A',
		warningColor: '#D97706',
		warningColorHover: '#B45309',
		warningColorPressed: '#92400E',
		warningColorSuppl: '#D97706',
		errorColor: '#DC2626',
		errorColorHover: '#B91C1C',
		errorColorPressed: '#991B1B',
		errorColorSuppl: '#DC2626',
		bodyColor: '#FFFFFF',
		cardColor: '#F8FAFC',
		popoverColor: '#FFFFFF',
		modalColor: '#FFFFFF',
		tableColor: '#FFFFFF',
		inputColor: '#FFFFFF',
		actionColor: '#F8FAFC',
		tagColor: '#F1F5F9',
		codeColor: '#F8FAFC',
		hoverColor: '#F1F5F9',
		pressedColor: '#E0E7FF',
		tableColorHover: '#F1F5F9',
		tableHeaderColor: '#F8FAFC',
		borderColor: '#E2E8F0',
		dividerColor: '#F1F5F9',
		textColorBase: '#0F172A',
		textColor1: '#0F172A',
		textColor2: '#475569',
		textColor3: '#94A3B8',
		textColorDisabled: '#CBD5E1',
		placeholderColor: '#94A3B8',
		placeholderColorDisabled: '#CBD5E1',
		iconColor: '#64748B',
		iconColorHover: '#475569',
		iconColorPressed: '#0F172A',
		iconColorDisabled: '#CBD5E1',
		boxShadow1: '0 1px 2px rgba(15,23,42,0.04)',
		boxShadow2: '0 4px 12px rgba(15,23,42,0.08)',
		boxShadow3: '0 12px 32px rgba(15,23,42,0.12)',
		borderStrongColor: '#CBD5E1',
		textLinkColor: '#4F46E5',
		textInverseColor: '#FFFFFF',
		accentSoftColor: '#EEF2FF',
		accentContrastColor: '#FFFFFF',
		statusActiveBg: '#DCFCE7',
		statusActiveText: '#166534',
		statusArchivedBg: '#F1F5F9',
		statusArchivedText: '#475569',
		statusWipBg: '#FEF3C7',
		statusWipText: '#92400E',
		codeText: '#24292F',
		codeKeyword: '#CF222E',
		codeString: '#0A3069',
		codeComment: '#6E7781',
		codeNumber: '#0550AE',
		codeFunction: '#8250DF',
		codeType: '#953800',
		codeAttr: '#0550AE',
		codeBuiltin: '#0550AE',
		codeVariable: '#953800',
		codeTag: '#116329',
		codeMeta: '#57606A',
		codeAdditionBg: '#DAFBE1',
		codeDeletionBg: '#FFEBE9',
		...languageColors,
	},
}

export const darkThemeOverrides: GlobalThemeOverrides = {
	...darkComponentOverrides,
	common: {
		...baseCommon,
		baseColor: '#FFFFFF',
		primaryColor: '#4F46E5',
		primaryColorHover: '#4338CA',
		primaryColorPressed: '#3730A3',
		primaryColorSuppl: '#4F46E5',
		infoColor: '#818CF8',
		infoColorHover: '#6366F1',
		infoColorPressed: '#4F46E5',
		infoColorSuppl: '#818CF8',
		successColor: '#86EFAC',
		successColorHover: '#4ADE80',
		successColorPressed: '#22C55E',
		successColorSuppl: '#86EFAC',
		warningColor: '#FDE68A',
		warningColorHover: '#FCD34D',
		warningColorPressed: '#FBBF24',
		warningColorSuppl: '#FDE68A',
		errorColor: '#FCA5A5',
		errorColorHover: '#F87171',
		errorColorPressed: '#EF4444',
		errorColorSuppl: '#FCA5A5',
		bodyColor: '#0F172A',
		cardColor: '#1E293B',
		popoverColor: '#273549',
		modalColor: '#273549',
		tableColor: '#1E293B',
		inputColor: '#1E293B',
		actionColor: '#1E293B',
		tagColor: '#334155',
		codeColor: '#0B1220',
		hoverColor: '#334155',
		pressedColor: '#3730A3',
		tableColorHover: '#334155',
		tableHeaderColor: '#1E293B',
		borderColor: '#334155',
		dividerColor: '#1E293B',
		textColorBase: '#F1F5F9',
		textColor1: '#F1F5F9',
		textColor2: '#94A3B8',
		textColor3: '#64748B',
		textColorDisabled: '#475569',
		placeholderColor: '#64748B',
		placeholderColorDisabled: '#475569',
		iconColor: '#94A3B8',
		iconColorHover: '#F1F5F9',
		iconColorPressed: '#E2E8F0',
		iconColorDisabled: '#475569',
		boxShadow1: '0 1px 2px rgba(0,0,0,0.3)',
		boxShadow2: '0 4px 12px rgba(0,0,0,0.4)',
		boxShadow3: '0 12px 32px rgba(0,0,0,0.5)',
		borderStrongColor: '#475569',
		textLinkColor: '#818CF8',
		textInverseColor: '#0F172A',
		accentSoftColor: '#1E1B4B',
		accentContrastColor: '#FFFFFF',
		statusActiveBg: '#14532D',
		statusActiveText: '#86EFAC',
		statusArchivedBg: '#1E293B',
		statusArchivedText: '#94A3B8',
		statusWipBg: '#713F12',
		statusWipText: '#FDE68A',
		codeText: '#E6EDF3',
		codeKeyword: '#FF7B72',
		codeString: '#A5D6FF',
		codeComment: '#8B949E',
		codeNumber: '#79C0FF',
		codeFunction: '#D2A8FF',
		codeType: '#FFA657',
		codeAttr: '#79C0FF',
		codeBuiltin: '#79C0FF',
		codeVariable: '#FFA657',
		codeTag: '#7EE787',
		codeMeta: '#8B949E',
		codeAdditionBg: '#033A16',
		codeDeletionBg: '#67060C',
		...languageColors,
	},
}
