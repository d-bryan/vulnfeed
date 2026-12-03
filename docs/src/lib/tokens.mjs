// Literal token values read from the vendored design system's tokens.css.
// Expressive Code and Mermaid need literal colours (they compute contrast and derive shades at build
// time), so they read them here instead of copying hex values that could drift from the design system.
import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';

// astro.config.mjs sets VF_TOKENS_CSS from its own location. The <Code> component re-imports
// ec.config.mjs inside the SSR bundle, where import.meta.url points into dist/ and this file's own
// relative path no longer exists, so the env var (inherited by that same process) comes first.
const tokensCss = () =>
  process.env.VF_TOKENS_CSS ||
  fileURLToPath(new URL('../../obsidian-portfolio-design-system/tokens.css', import.meta.url));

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
  const file = tokensCss();
  const all = blocks(readFileSync(file, 'utf8'));
  if (!(selector in all)) throw new Error(`readTokens: no "${selector}" block in ${file}`);
  return { ...declarations(all[':root'] ?? ''), ...declarations(all[selector]) };
}
