// @ts-check
import { defineConfig } from 'astro/config';
import starlight from '@astrojs/starlight';
import starlightLinksValidator from 'starlight-links-validator';
import mermaid from 'astro-mermaid';
import { fileURLToPath } from 'node:url';
import { readTokens } from './src/lib/tokens.mjs';

// Tell tokens.mjs where the design system is, for the copy of ec.config.mjs bundled into the SSR build.
process.env.VF_TOKENS_CSS ??= fileURLToPath(new URL('./obsidian-portfolio-design-system/tokens.css', import.meta.url));

// Mermaid diagrams are code wells: one fixed theme from the code-* tokens, in both modes.
const dark = readTokens('dark');

// https://astro.build/config
export default defineConfig({
  site: 'https://d-bryan.github.io',
  base: '/vulnfeed',
  integrations: [
    // Must come before starlight() so Mermaid blocks are handled first.
    mermaid({
      theme: 'base',
      autoTheme: false,
      enableLog: false,
      mermaidConfig: {
        // Mermaid 12's default "neo" look adds drop shadows and gradient strokes; the design
        // system allows no shadows, so draw flat.
        look: 'classic',
        themeVariables: {
          darkMode: true,
          background: dark['code-bg'],
          primaryColor: dark['code-tab-active'],
          // Edges, arrowheads and borders carry meaning, so they meet WCAG 1.4.11 (3:1): code-mute is
          // 4.90:1 on the well (code-bg) and 4.11:1 on node fills (code-tab-active).
          primaryBorderColor: dark['code-mute'],
          nodeBorder: dark['code-mute'],
          lineColor: dark['code-mute'],
          arrowheadColor: dark['code-mute'],
          defaultLinkColor: dark['code-mute'],
          transitionColor: dark['code-mute'],
          stateBorder: dark['code-mute'],
          compositeBorder: dark['code-mute'],
          primaryTextColor: dark['code-ink'],
          textColor: dark['code-ink'],
          titleColor: dark['code-ink'],
          fontFamily: dark['font-mono'],
          // The base theme derives these from primaryColor: a rotated hue for the first two, near-black
          // for every other table row. Pin them: boxes and notes are a step up from the well, and groups
          // and table rows share its background.
          secondaryColor: dark['code-tab-active'],
          tertiaryColor: dark['code-tab-active'],
          clusterBkg: dark['code-bg'],
          clusterBorder: dark['code-mute'],
          edgeLabelBackground: dark['code-bg'],
          rowOdd: dark['code-bg'],
          rowEven: dark['code-bg'],
          noteBkgColor: dark['code-tab-active'],
          noteBorderColor: dark['code-mute'],
          noteTextColor: dark['code-ink'],
        },
      },
    }),
    starlight({
      title: 'vulnfeed',
      plugins: [starlightLinksValidator()],
      customCss: [
        './obsidian-portfolio-design-system/tokens.css',
        './obsidian-portfolio-design-system/components/bundle.css',
        './src/styles/obsidian-starlight.css',
      ],
      components: {
        ThemeSelect: './src/components/overrides/ThemeSelect.astro',
        SiteTitle: './src/components/overrides/SiteTitle.astro',
        Head: './src/components/overrides/Head.astro',
        PageTitle: './src/components/overrides/PageTitle.astro',
      },
      sidebar: [
        { label: 'How it fits together', items: [{ autogenerate: { directory: 'system' } }] },
        { label: 'Getting started', items: [{ autogenerate: { directory: 'getting-started' } }] },
        {
          label: 'Server',
          items: [
            'server/feeds',
            { label: 'Routes', items: [{ autogenerate: { directory: 'server/routes' } }] },
            'server/schemas',
            { label: 'Database', items: [{ autogenerate: { directory: 'server/database' } }] },
            'server/config',
          ],
        },
        {
          label: 'SDK',
          items: [
            'sdk/overview',
            { label: 'Patterns', items: [{ autogenerate: { directory: 'sdk/patterns' } }] },
            { label: 'Operations', items: [{ autogenerate: { directory: 'sdk/operations' } }] },
          ],
        },
      ],
    }),
  ],
});
