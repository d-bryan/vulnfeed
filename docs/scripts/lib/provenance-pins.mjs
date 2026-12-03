// Provenance pins: `src/data/provenance.json` maps each repo to the commit the sync read it at.
// Authored pages link sources on GitHub pinned to a commit (`github.com/d-bryan/<repo>/blob/<sha>/...`).
// `pinMismatches` finds authored links that pin a different commit than provenance.json names.

const PIN = /github\.com\/d-bryan\/([A-Za-z0-9._-]+)\/(?:blob|tree)\/([0-9a-f]{7,40})\b/g;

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
