const REPO = 'https://github.com/d-bryan/vulnfeed';

// SERVER_TAG is `vX.Y.Z` only when the SDK's spec is that server release's,
// else `vX.Y.Z+<short commit>` of the last commit that changed the spec, plus
// `-dirty` for uncommitted edits (sdk/docs/requirements/sdk-customization.md).
const SERVER_TAG_FORMAT = /^v(\d+\.\d+\.\d+)(?:\+([0-9a-f]{7,40})(-dirty)?)?$/;

export interface ServerTagTarget {
  url: string;
  title: string;
}

/**
 * Where the footer's server version points: the `server/vX.Y.Z` release for a
 * release version, else the commit the SDK's spec comes from. A dirty tag
 * links the commit too, the closest thing GitHub has; the title says the
 * edits on top of it are not there. null for any other text, which the footer
 * then shows without a link.
 */
export function serverTagTarget(tag: string): ServerTagTarget | null {
  const match = SERVER_TAG_FORMAT.exec(tag);
  if (!match) return null;
  const [, version, commit, dirty] = match;
  if (!commit) {
    return {
      url: `${REPO}/releases/tag/server/v${version}`,
      title: `Release server/v${version} on GitHub`,
    };
  }
  const short = commit.slice(0, 7);
  return {
    url: `${REPO}/commit/${commit}`,
    title: dirty
      ? `Commit ${short} on GitHub; the SDK was generated from uncommitted edits on top of it`
      : `Commit ${short} on GitHub`,
  };
}
