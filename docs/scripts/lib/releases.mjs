// The latest release of a component, from the monorepo's tags. Only plain `<component>/vX.Y.Z` tags count
// (a pre-release or any other tag is never what the landing page should call released), so another
// component's tag, such as the server's legacy `v0.1.3`, is never reported for `sdk`.
const VERSION = /^v(\d+)\.(\d+)\.(\d+)$/;

const parts = (version) => VERSION.exec(version).slice(1).map(Number);
const compare = (a, b) => {
  const [x, y] = [parts(a), parts(b)];
  return x[0] - y[0] || x[1] - y[1] || x[2] - y[2];
};

/** The highest `vX.Y.Z` among the tags that start with `prefix`, compared by number, or null. */
function highest(tags, prefix) {
  return tags
    .filter((t) => t.startsWith(prefix) && VERSION.test(t.slice(prefix.length)))
    .map((t) => t.slice(prefix.length))
    .sort(compare)
    .at(-1) ?? null;
}

/**
 * The latest `vX.Y.Z` release of `component` in `tags`, looking only at `<component>/vX.Y.Z`; null when none.
 * With `legacy`, a component that has no prefixed release yet falls back to the plain `vX.Y.Z` tags: only the
 * server has those, from before the monorepo.
 */
export function latestRelease(tags, component, { legacy = false } = {}) {
  return highest(tags, `${component}/`) ?? (legacy ? highest(tags, '') : null);
}
