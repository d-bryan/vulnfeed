// Expressive Code: one code-well theme in both site themes, built from the design system's code-* tokens
// (a Darcula palette that holds the same value in light and dark).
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

/** One token for a list of TextMate scopes. The design system has no italic or bold code. */
const rule = (token, scope) => ({ scope, settings: { foreground: t[token], fontStyle: '' } });

const obsidianCode = new ExpressiveCodeTheme({
	name: 'obsidian-code',
	type: 'dark',
	colors: {
		'editor.background': t['code-bg'],
		'editor.foreground': t['code-ink'],
		'editor.selectionBackground': t['code-hairline-strong'],
		'editorLineNumber.foreground': t['code-mute'],
		'editorLineNumber.activeForeground': t['code-ink'],
		'editorGroupHeader.tabsBackground': t['code-bg'],
		'editorGroupHeader.tabsBorder': t['code-hairline'],
		'tab.activeBackground': t['code-tab-active'],
		'tab.activeForeground': t['code-ink'],
		'tab.activeBorder': '#00000000',
		'tab.activeBorderTop': '#00000000',
		'titleBar.activeBackground': t['code-bg'],
		'titleBar.activeForeground': t['code-mute'],
		'titleBar.border': t['code-hairline'],
		'terminal.background': t['code-bg'],
		'terminal.foreground': t['code-ink'],
		'focusBorder': t['code-ink'],
		'scrollbarSlider.background': t['code-hairline-strong'],
		'scrollbarSlider.hoverBackground': t['code-charcoal'],
		'widget.shadow': '#00000000',
	},
	// Plain text is the default and colour marks three things: keywords, what is called or keyed, and
	// literals. The most specific scope wins (`storage.modifier.import` over `storage.modifier`), so the
	// exceptions at the end name the scopes where a grammar files ordinary text under a coloured one.
	// scripts/site-test/code-wells.test.mjs checks the result in each language.
	tokenColors: [
		{ settings: { foreground: t['code-ink'] } },
		rule('code-ink', [
			'variable',
			'meta.function-call',
			'punctuation',
			'meta.brace',
			'keyword.operator',
			'entity.name.type',
			'support.type',
			'support.class',
			'markup.heading',
			'markup.bold',
		]),
		rule('code-kw', [
			'keyword',
			'storage',
			'variable.language',
			'support.type.primitive',
			'support.type.builtin',
			// Operators that are words: new, typeof, instanceof; Python's and, or, not.
			'keyword.operator.new',
			'keyword.operator.expression',
			'keyword.operator.instanceof.java',
			'keyword.operator.logical.python',
		]),
		rule('code-fn', [
			'entity.name.function',
			'support.function',
			'variable.function',
			'meta.function-call.generic.python',
			'meta.object-literal.key',
			'support.type.property-name',
			'entity.name.tag',
		]),
		rule('code-string', [
			'string',
			'punctuation.definition.string',
			'storage.type.string.python', // the f of an f-string
			'markup.inline.raw',
			'markup.inserted',
		]),
		rule('code-value', ['constant', 'support.constant', 'markup.deleted']),
		rule('code-mute', ['comment', 'punctuation.definition.comment']),
		rule('code-ink', [
			// Java: the path in an import or package line, type names, and the ternary's ? and :
			'storage.modifier.import',
			'storage.modifier.package',
			'variable.language.wildcard.java',
			'storage.type.java',
			'storage.type.generic.java',
			'storage.type.object.array.java',
			'keyword.control.ternary',
			// TypeScript: => and the code inside a template string
			'storage.type.function.arrow',
			'meta.template.expression',
			'punctuation.definition.template-expression',
			// Python: the braces in an f-string
			'constant.character.format.placeholder',
			// Shell: unquoted words, the whole of ${VAR:-default}, and the backslash that continues a line
			'string.unquoted.argument.shell',
			'meta.parameter-expansion',
			'constant.character.escape.line-continuation',
		]),
	],
});

/** The terminal frame's three pips, in the well's own colours. */
const pips = {
	name: 'obsidian-pips',
	baseStyles: `
		.frame.is-terminal .header::before {
			width: 36px;
			height: 8px;
			opacity: 1;
			background: radial-gradient(circle at 4px 50%, ${t['code-kw']} 3.5px, transparent 4px),
				radial-gradient(circle at 18px 50%, ${t['code-fn']} 3.5px, transparent 4px),
				radial-gradient(circle at 32px 50%, ${t['code-string']} 3.5px, transparent 4px);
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
	// The default (5.5) lightens the palette's strings, values, keywords and comments. The tokens are final:
	// scripts/test/tokens.test.mjs holds them at 4.5:1.
	minSyntaxHighlightingColorContrast: 0,
	styleOverrides: {
		borderRadius: t['radius-lg'],
		borderWidth: '1px',
		borderColor: t['code-hairline-strong'],
		codeBackground: t['code-bg'],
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
			terminalTitlebarBackground: t['code-bg'],
			terminalTitlebarBorderBottomColor: t['code-hairline'],
			terminalBackground: t['code-bg'],
			inlineButtonForeground: t['code-charcoal'],
			inlineButtonBorder: t['code-hairline-strong'],
			tooltipSuccessBackground: t['code-tab-active'],
			tooltipSuccessForeground: t['code-ink'],
		},
	},
});
