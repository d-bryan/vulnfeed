import { SourceListFromJSON } from '@d-bryan/vulnfeed-sdk-fetch';
import { ovalReleases, preferredOvalRelease } from './ovalReleases';

describe('ovalReleases', () => {
  it('lists the enabled OVAL family/release pairs, sorted', () => {
    const list = SourceListFromJSON({
      items: [
        { source: 'cve', feed: 'paloalto', status: 'ok', enabled: true },
        { source: 'oval', feed: 'debian', release: '12', status: 'ok', enabled: true },
        { source: 'oval', feed: 'alpine', release: '3.24', status: 'ok', enabled: true },
        { source: 'oval', feed: 'debian', release: '13', status: 'never-loaded', enabled: true },
        { source: 'oval', feed: 'redhat', release: '9', status: 'disabled', enabled: false },
      ],
    });
    expect(ovalReleases(list)).toEqual([
      { family: 'alpine', release: '3.24', loaded: true },
      { family: 'debian', release: '12', loaded: true },
      { family: 'debian', release: '13', loaded: false },
    ]);
  });

  it('prefers a release whose data is loaded', () => {
    const list = SourceListFromJSON({
      items: [
        { source: 'oval', feed: 'alpine', release: '3.23', status: 'never-loaded', enabled: true },
        { source: 'oval', feed: 'alpine', release: '3.24', status: 'stale', enabled: true },
        { source: 'oval', feed: 'debian', release: '12', status: 'ok', enabled: true },
      ],
    });
    expect(preferredOvalRelease(ovalReleases(list))).toEqual({
      family: 'alpine',
      release: '3.24',
      loaded: true,
    });
    expect(
      preferredOvalRelease(
        ovalReleases(
          SourceListFromJSON({
            items: [
              {
                source: 'oval',
                feed: 'alpine',
                release: '3.23',
                status: 'never-loaded',
                enabled: true,
              },
            ],
          }),
        ),
      )?.release,
    ).toBe('3.23');
    expect(preferredOvalRelease([])).toBeUndefined();
  });

  it('treats a missing list or null items as none', () => {
    expect(ovalReleases(null)).toEqual([]);
    expect(ovalReleases(undefined)).toEqual([]);
    expect(ovalReleases(SourceListFromJSON({ items: null }))).toEqual([]);
  });
});
