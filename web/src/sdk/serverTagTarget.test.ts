import { SERVER_TAG } from './versions';
import { serverTagTarget } from './serverTagTarget';

describe('serverTagTarget', () => {
  // One version and one tag, vX.Y.Z (ADR-M009); the server's v0.1.3 is a plain tag too.
  it('links a release version to its vX.Y.Z release', () => {
    expect(serverTagTarget('v0.4.0')).toEqual({
      url: 'https://github.com/d-bryan/vulnfeed/releases/tag/v0.4.0',
      title: 'Release v0.4.0 on GitHub',
    });
    expect(serverTagTarget('v0.1.3')?.url).toBe(
      'https://github.com/d-bryan/vulnfeed/releases/tag/v0.1.3',
    );
  });

  it('links a version with a commit to the commit, not to the release it follows', () => {
    expect(serverTagTarget('v0.1.3+0a3515d')).toEqual({
      url: 'https://github.com/d-bryan/vulnfeed/commit/0a3515d',
      title: 'Commit 0a3515d on GitHub',
    });
  });

  it('links a dirty version to its commit and says the edits are not on GitHub', () => {
    const target = serverTagTarget('v0.1.3+0a3515d-dirty');
    expect(target?.url).toBe('https://github.com/d-bryan/vulnfeed/commit/0a3515d');
    expect(target?.title).toMatch(/uncommitted edits/);
  });

  it('accepts a full-length commit', () => {
    const sha = '0a3515d0a3515d0a3515d0a3515d0a3515d0a351';
    expect(serverTagTarget(`v1.20.300+${sha}`)?.url).toBe(
      `https://github.com/d-bryan/vulnfeed/commit/${sha}`,
    );
  });

  it.each([
    '',
    'v0.1',
    '0.1.3',
    'server/v0.1.3', // the old per-component tag is not a version the SDK reports
    'v0.1.3-dirty', // a dirty tag always carries its commit
    'v0.1.3+',
    'v0.1.3+0a3515', // shorter than a short commit
    'v0.1.3+0A3515D',
    'v0.1.3+zzzzzzz',
    'v0.1.3+0a3515d-dirty-x',
    'v0.1.3+0a3515d/../../x',
    ' v0.1.3',
  ])('shows %j as plain text: no link', (tag) => {
    expect(serverTagTarget(tag)).toBeNull();
  });

  it('understands the SERVER_TAG the linked SDK was generated with', () => {
    expect(serverTagTarget(SERVER_TAG)).not.toBeNull();
  });
});
