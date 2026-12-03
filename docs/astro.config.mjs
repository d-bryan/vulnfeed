// @ts-check
import { defineConfig } from 'astro/config';
import starlight from '@astrojs/starlight';
import starlightLinksValidator from 'starlight-links-validator';
import mermaid from 'astro-mermaid';
import { readTokens } from './src/lib/tokens.mjs';

// Mermaid diagrams are code wells: one fixed dark theme from the dark token values, in both modes.
const dark = readTokens('dark');

// https://astro.build/config
export default defineConfig({
  site: 'https://d-bryan.github.io',
  base: '/vulnfeed-docs',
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
        // Node labels wrap at 200px by default, which breaks names such as vulnfeed-charts mid-word
        // in Geist Mono. 400px keeps whole words; <br/> in a label still sets its line breaks.
        flowchart: { wrappingWidth: 400 },
        themeVariables: {
          darkMode: true,
          background: dark['surface-card'],
          primaryColor: dark['surface-card'],
          // Edges, arrowheads and borders carry meaning, so they meet WCAG 1.4.11 (3:1 against the
          // well): code-mute is 8.06:1 on surface-deep, 7.88:1 on node fills (surface-card) and
          // 7.57:1 on cluster fills (surface-elevated). hairline-strong was 1.39:1.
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
          fontFamily: dark['font-mono'],
          // The base theme derives these by rotating primaryColor's hue (an olive cluster fill on
          // near-black); pin them to the surface ramp instead.
          secondaryColor: dark['surface-elevated'],
          tertiaryColor: dark['surface-elevated'],
          clusterBkg: dark['surface-elevated'],
          clusterBorder: dark['code-mute'],
          edgeLabelBackground: dark['surface-deep'],
          noteBkgColor: dark['surface-elevated'],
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
          label: 'Reference',
          items: [
            { label: 'Server architecture', items: [{ autogenerate: { directory: 'reference/server/architecture' } }] },
            { label: 'Server ADRs', items: [{ autogenerate: { directory: 'reference/server/adr' } }] },
            { label: 'Server diagrams', items: [{ autogenerate: { directory: 'reference/server/diagrams' } }] },
            { label: 'SDK ADRs', items: [{ autogenerate: { directory: 'reference/sdk/adr' } }] },
            { label: 'SDK specs', items: [{ autogenerate: { directory: 'reference/sdk/specs' } }] },
            { label: 'Client design', items: [{ autogenerate: { directory: 'reference/client' } }] },
            { label: 'Charts design', items: [{ autogenerate: { directory: 'reference/charts' } }] },
          ],
        },
      ],
    }),
  ],
});
