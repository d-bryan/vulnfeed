import { SourceListFromJSON } from '@d-bryan/vulnfeed-sdk-fetch';
import { ovalReleases } from './ovalReleases';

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
      { family: 'alpine', release: '3.24' },
      { family: 'debian', release: '12' },
      { family: 'debian', release: '13' },
    ]);
  });

  it('treats a missing list or null items as none', () => {
    expect(ovalReleases(null)).toEqual([]);
    expect(ovalReleases(undefined)).toEqual([]);
    expect(ovalReleases(SourceListFromJSON({ items: null }))).toEqual([]);
  });
});
