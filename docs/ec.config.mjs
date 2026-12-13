// Expressive Code: one dark code-well theme in both site themes, built from the design system's
// dark token values (code wells stay dark in light mode, and their text uses the code-* tokens).
import { defineEcConfig, ExpressiveCodeTheme } from '@astrojs/starlight/expressive-code';
import { readTokens } from './src/lib/tokens.mjs';

/** Expressive Code only parses hex colours: turn the tokens' rgba() literals into #rrggbbaa. */
function hex(value) {
	const m = value.match(/^rgba?\(\s*(\d+)\s*,\s*(\d+)\s*,\s*(\d+)\s*(?:,\s*([\d.]+)\s*)?\)$/);
	if (!m) return value;
	const [r, g, b] = m.slice(1, 4).map(Number);
	const a = Math.round((m[4] === undefined ? 1 : Number(m[4])) * 255);
	return `#${[r, g, b, a].map((n) => n.toString(16).padStart(2, '0')).join('')}`;
}

const t = Object.fromEntries(Object.entries(readTokens('dark')).map(([k, v]) => [k, hex(v)]));

const obsidianCode = new ExpressiveCodeTheme({
	name: 'obsidian-code',
	type: 'dark',
	colors: {
		'editor.background': t['surface-deep'],
		'editor.foreground': t['code-ink'],
		'editor.selectionBackground': t['code-hairline-strong'],
		'editorLineNumber.foreground': t['code-mute'],
		'editorLineNumber.activeForeground': t['code-ink'],
		'editorGroupHeader.tabsBackground': t['surface-deep'],
		'editorGroupHeader.tabsBorder': t['code-hairline'],
		'tab.activeBackground': t['code-tab-active'],
		'tab.activeForeground': t['code-ink'],
		'tab.activeBorder': '#00000000',
		'tab.activeBorderTop': '#00000000',
		'titleBar.activeBackground': t['surface-deep'],
		'titleBar.activeForeground': t['code-mute'],
		'titleBar.border': t['code-hairline'],
		'terminal.background': t['surface-deep'],
		'terminal.foreground': t['code-ink'],
		'focusBorder': t['code-ink'],
		'scrollbarSlider.background': t['code-hairline-strong'],
		'scrollbarSlider.hoverBackground': t['code-charcoal'],
		'widget.shadow': '#00000000',
	},
	tokenColors: [
		{ settings: { foreground: t['code-ink'] } },
		{
			scope: ['keyword', 'storage', 'storage.type', 'storage.modifier', 'keyword.operator', 'keyword.control'],
			settings: { foreground: t['code-ink'] },
		},
		{
			scope: [
				'entity.name.function',
				'support.function',
				'meta.function-call',
				'variable.function',
				'meta.object-literal.key',
				'meta.property-name',
				'support.type.property-name',
				'entity.other.attribute-name',
				'entity.name.tag',
				'variable.other.property',
				'meta.mapping.key',
				'string.unquoted.key',
			],
			settings: { foreground: t['code-fn'] },
		},
		{
			scope: ['string', 'punctuation.definition.string', 'string.quoted', 'string.template', 'markup.inline.raw'],
			settings: { foreground: t['code-string'] },
		},
		{
			scope: [
				'constant',
				'constant.numeric',
				'constant.language',
				'constant.character',
				'constant.other',
				'entity.name.constant',
				'variable.other.constant',
				'support.constant',
				'variable.other.enummember',
			],
			settings: { foreground: t['code-value'] },
		},
		{
			scope: ['comment', 'punctuation.definition.comment', 'string.comment'],
			settings: { foreground: t['code-mute'], fontStyle: '' },
		},
		{
			scope: ['punctuation', 'meta.brace', 'punctuation.separator', 'punctuation.terminator'],
			settings: { foreground: t['code-charcoal'] },
		},
		{
			scope: ['markup.heading', 'markup.bold', 'entity.name.section'],
			settings: { foreground: t['code-ink'] },
		},
		{ scope: ['markup.inserted'], settings: { foreground: t['code-string'] } },
		{ scope: ['markup.deleted'], settings: { foreground: t['code-value'] } },
	],
});

/** The terminal frame's three pips: the one place red, yellow and green appear together. */
const pips = {
	name: 'obsidian-pips',
	baseStyles: `
		.frame.is-terminal .header::before {
			width: 36px;
			height: 8px;
			opacity: 1;
			background: radial-gradient(circle at 4px 50%, ${t['accent-red']} 3.5px, transparent 4px),
				radial-gradient(circle at 18px 50%, ${t['accent-yellow']} 3.5px, transparent 4px),
				radial-gradient(circle at 32px 50%, ${t['accent-green']} 3.5px, transparent 4px);
			-webkit-mask-image: none;
			mask-image: none;
		}
	`,
};

export default defineEcConfig({
	themes: [obsidianCode],
	useStarlightDarkModeSwitch: false,
	useStarlightUiThemeColors: false,
	plugins: [pips],
	// Pinned: the 66-column rule in scripts/test/examples.test.mjs counts a tab as 2.
	tabWidth: 2,
	styleOverrides: {
		borderRadius: t['radius-lg'],
		borderWidth: '1px',
		borderColor: t['code-hairline-strong'],
		codeBackground: t['surface-deep'],
		codeForeground: t['code-ink'],
		codeFontFamily: t['font-mono'],
		codeFontSize: '13px',
		codeLineHeight: '1.6',
		uiFontFamily: t['font-mono'],
		uiFontSize: '13px',
		frames: {
			shadowColor: '#00000000',
			frameBoxShadowCssValue: 'none',
			editorActiveTabIndicatorTopColor: '#00000000',
			editorActiveTabIndicatorBottomColor: t['code-hairline-strong'],
			terminalTitlebarBackground: t['surface-deep'],
			terminalTitlebarBorderBottomColor: t['code-hairline'],
			terminalBackground: t['surface-deep'],
			inlineButtonForeground: t['code-charcoal'],
			inlineButtonBorder: t['code-hairline-strong'],
			tooltipSuccessBackground: t['surface-card'],
			tooltipSuccessForeground: t['code-ink'],
		},
	},
});
