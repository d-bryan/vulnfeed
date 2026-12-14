import { defineCollection } from 'astro:content';
import { docsLoader } from '@astrojs/starlight/loaders';
import { docsSchema } from '@astrojs/starlight/schema';
import { decisionsLoader } from './lib/decisions.mjs';

// One collection, two sources: src/content/docs/ and the monorepo ADRs in docs/decisions/ (MR-DOC-040).
const pages = docsLoader();
const decisions = decisionsLoader();

export const collections = {
  docs: defineCollection({
    loader: {
      name: 'vulnfeed-docs-loader',
      async load(context) {
        await pages.load(context);
        await decisions.load(context);
      },
    },
    schema: docsSchema(),
  }),
};
