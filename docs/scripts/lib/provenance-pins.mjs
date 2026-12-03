// Provenance pins: each synced reference page carries a marker comment naming the repo and the
// commit it was copied from (`d-bryan/<repo>@<sha>`). Authored pages link sources on GitHub pinned
// to a commit (`github.com/d-bryan/<repo>/blob/<sha>/...`). These helpers find authored links that
// pin a different commit than the one the reference pages were synced from.

const MARKER = /d-bryan\/([A-Za-z0-9._-]+)@([0-9a-f]{40})\b/g;
const PIN = /github\.com\/d-bryan\/([A-Za-z0-9._-]+)\/(?:blob|tree)\/([0-9a-f]{7,40})\b/g;

/** Map each repo to the one SHA its synced pages name. Throws if a repo names more than one. */
export function syncedShas(texts) {
  const seen = {};
  for (const text of texts) {
    for (const [, repo, sha] of text.matchAll(MARKER)) (seen[repo] ??= new Set()).add(sha);
  }
  const out = {};
  for (const [repo, shas] of Object.entries(seen)) {
    if (shas.size > 1) throw new Error(`${repo} was synced from more than one commit: ${[...shas].join(', ')}`);
    out[repo] = [...shas][0];
  }
  return out;
}

/** Every pinned GitHub link in `text` whose SHA is not its repo's synced SHA, with its line. */
export function pinMismatches(text, file, shas) {
  const out = [];
  text.split('\n').forEach((content, i) => {
    for (const [, repo, actual] of content.matchAll(PIN)) {
      const expected = shas[repo];
      if (expected && expected.startsWith(actual)) continue;
      out.push({ file, line: i + 1, repo, expected: expected ?? '(not synced)', actual });
    }
  });
  return out;
}
