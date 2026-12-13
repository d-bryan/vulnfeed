// The latest release of a repo, from its tags. Only plain vX.Y.Z tags count: a pre-release or any
// other tag is never what the landing page should call released.
const RELEASE = /^v(\d+)\.(\d+)\.(\d+)$/;

const parts = (tag) => RELEASE.exec(tag).slice(1).map(Number);
const compare = (a, b) => {
  const [x, y] = [parts(a), parts(b)];
  return x[0] - y[0] || x[1] - y[1] || x[2] - y[2];
};

/** The highest vX.Y.Z tag in `tags`, compared by number, or null when none is a release. */
export function latestRelease(tags) {
  const releases = tags.filter((t) => RELEASE.test(t)).sort(compare);
  return releases.at(-1) ?? null;
}
