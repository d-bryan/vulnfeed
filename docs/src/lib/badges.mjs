// The landing page's hero badges, built from the synced data so they move with every `make sync`:
// the server's latest release tag (releases.json), the SDK package version (sdk.json) and the API
// version the SDKs were generated against (api.json, the server spec's info.version).
const WORDS = ['No', 'One', 'Two', 'Three', 'Four', 'Five', 'Six', 'Seven', 'Eight', 'Nine'];

export function heroBadges({ releases, sdk, api }) {
  const badges = [];
  if (releases.vulnfeed) badges.push({ label: `Server ${releases.vulnfeed} released`, status: 'healthy' });

  // Go modules carry no version of their own, so only the packages that do are compared.
  const versions = [...new Set(sdk.sdks.map((s) => s.version).filter(Boolean))];
  if (versions.length !== 1) throw new Error(`SDK versions differ: ${versions.join(', ')}`);
  const count = sdk.sdks.length;
  const noun = count === 1 ? 'SDK' : 'SDKs';
  badges.push({ label: `${WORDS[count] ?? count} ${noun} at ${versions[0]} (API ${api.info.version})` });

  badges.push({ label: 'Four repos' });
  return badges;
}
