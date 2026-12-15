// The repository's latest release, from its tags. There is one version series since 0.4.0, so only a plain
// `vX.Y.Z` tag counts. Another tag is never what the landing page should call released: a pre-release, one of
// the per-component tags of earlier releases (`sdk/v0.1.4`) or the Go module's `sdk/go/vX.Y.Z`, which is made
// together with the release's own tag.
const VERSION = /^v(\d+)\.(\d+)\.(\d+)$/;

const parts = (version) => VERSION.exec(version).slice(1).map(Number);
const compare = (a, b) => {
  const [x, y] = [parts(a), parts(b)];
  return x[0] - y[0] || x[1] - y[1] || x[2] - y[2];
};

/** The highest plain `vX.Y.Z` in `tags`, compared by number, or null. */
export function latestRelease(tags) {
  return tags.filter((t) => VERSION.test(t)).sort(compare).at(-1) ?? null;
}
