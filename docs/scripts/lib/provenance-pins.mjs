// Provenance pins: `src/data/provenance.json` names the commit the sync read, `{ "commit": "<sha>" }`.
// Authored pages link sources on GitHub pinned to a commit (`github.com/d-bryan/vulnfeed/blob/<sha>/<component dir>/...`).
// `pinMismatches` finds authored links that pin a different commit than provenance.json names, or another repository.
import { REPO } from './github.mjs';

/**
 * A pinned GitHub link: repository, `blob` or `tree`, the SHA, and the path after it (with its leading `/`; absent
 * for a link to the root of the commit). `repin.mjs` rewrites the same links.
 */
export const PIN = /github\.com\/d-bryan\/([A-Za-z0-9._-]+)\/(blob|tree)\/([0-9a-f]{7,40})\b(\/[^\s)"'`>\]#?]*)?/g;

/** Every pinned GitHub link in `text` that is not a link to `commit` in this repository, with its line. */
export function pinMismatches(text, file, commit) {
  const out = [];
  text.split('\n').forEach((content, i) => {
    for (const [, repo, , actual] of content.matchAll(PIN)) {
      const expected = repo === REPO ? commit : undefined;
      if (expected && expected.startsWith(actual)) continue;
      out.push({ file, line: i + 1, repo, expected: expected ?? '(not synced)', actual });
    }
  });
  return out;
}
