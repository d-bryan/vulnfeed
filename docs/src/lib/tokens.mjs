// Literal token values read from the vendored design system's tokens.css.
// Expressive Code and Mermaid need literal colours (they compute contrast and derive shades at build
// time), so they read them here instead of copying hex values that could drift from the design system.
import { existsSync, readFileSync } from 'node:fs';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';

// Next to this file's source tree. The <Code> component re-imports ec.config.mjs inside the SSR bundle,
// where import.meta.url points into dist/, so fall back to the project root (the build's working directory).
const FROM_SOURCE = fileURLToPath(new URL('../../obsidian-portfolio-design-system/tokens.css', import.meta.url));
const TOKENS_CSS = existsSync(FROM_SOURCE) ? FROM_SOURCE : join(process.cwd(), 'obsidian-portfolio-design-system', 'tokens.css');

/** Selector of each theme's colour block in tokens.css. */
const THEME_SELECTORS = {
  dark: ':root, [data-theme="dark"]',
  light: '[data-theme="light"]',
};

/** Parse `--name: value;` declarations from a block body into { name: value }. */
function declarations(body) {
  const out = {};
  for (const [, name, value] of body.matchAll(/--([\w-]+)\s*:\s*([^;]+);/g)) out[name] = value.trim();
  return out;
}

/** Every top-level `selector { body }` block in the file, keyed by its normalised selector. */
function blocks(css) {
  const out = {};
  const stripped = css.replace(/\/\*[\s\S]*?\*\//g, '');
  for (const [, selector, body] of stripped.matchAll(/([^{}]+)\{([^{}]*)\}/g)) {
    out[selector.trim().replace(/\s+/g, ' ')] = body;
  }
  return out;
}

/**
 * Custom-property names (without `--`) mapped to literal values for one theme: the theme's colour
 * block, on top of the theme-independent `:root` block (space, radius, layout and font stacks).
 * @param {'dark' | 'light'} theme
 * @returns {Record<string, string>}
 */
export function readTokens(theme) {
  const selector = THEME_SELECTORS[theme];
  if (!selector) throw new Error(`readTokens: unknown theme "${theme}" (expected dark or light)`);
  const all = blocks(readFileSync(TOKENS_CSS, 'utf8'));
  if (!(selector in all)) throw new Error(`readTokens: no "${selector}" block in ${TOKENS_CSS}`);
  return { ...declarations(all[':root'] ?? ''), ...declarations(all[selector]) };
}
