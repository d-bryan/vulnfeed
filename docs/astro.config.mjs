// @ts-check
import { defineConfig } from 'astro/config';
import starlight from '@astrojs/starlight';
import starlightLinksValidator from 'starlight-links-validator';
import mermaid from 'astro-mermaid';

// https://astro.build/config
export default defineConfig({
  site: 'https://d-bryan.github.io',
  base: '/vulnfeed-docs',
  integrations: [
    // Must come before starlight() so Mermaid blocks are handled first.
    mermaid(),
    starlight({
      title: 'vulnfeed',
      plugins: [starlightLinksValidator()],
      customCss: [],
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
