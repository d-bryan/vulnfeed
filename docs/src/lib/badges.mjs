// The landing page's hero badges, built from the synced data so they move with every `make sync`:
// the server's latest release tag (releases.json), the SDK package version and the API version the
// SDKs were generated against (both sdk.json; the API version is the info.version of the SDK's pinned
// spec, not the server's current one, which can move ahead until the SDK re-pins).
const WORDS = ['No', 'One', 'Two', 'Three', 'Four', 'Five', 'Six', 'Seven', 'Eight', 'Nine'];

export function heroBadges({ releases, sdk }) {
  const badges = [];
  if (releases.vulnfeed) badges.push({ label: `Server ${releases.vulnfeed} released`, status: 'healthy' });

  // Go modules carry no version of their own, so only the packages that do are compared.
  const versions = [...new Set(sdk.sdks.map((s) => s.version).filter(Boolean))];
  if (versions.length !== 1) throw new Error(`SDK versions differ: ${versions.join(', ')}`);
  if (!sdk.apiVersion) throw new Error('sdk.json has no apiVersion: re-run the sync');
  const count = sdk.sdks.length;
  const noun = count === 1 ? 'SDK' : 'SDKs';
  badges.push({ label: `${WORDS[count] ?? count} ${noun} at ${versions[0]} (API ${sdk.apiVersion})` });

  badges.push({ label: 'Four repos' });
  return badges;
}
