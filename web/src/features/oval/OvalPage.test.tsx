import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import App from '../../App';
import { json, page, problem } from '../../test/fixtures';
import { renderWithProviders, requestedUrls } from '../../test/render';

const sources = {
  items: [
    { source: 'oval', feed: 'debian', release: '12', status: 'ok', enabled: true },
    { source: 'oval', feed: 'alpine', release: '3.24', status: 'ok', enabled: true },
    { source: 'oval', feed: 'amazon', release: '2023', status: 'ok', enabled: true },
  ],
};

const definition = {
  definitionId: 'oval:org.debian:def:1234',
  title: 'DSA-5764-1 openssl - security update',
  advisory: {
    severity: 'high',
    affectedCpes: [],
    affectedResolutions: [],
    bugzillas: [],
    cves: [{ cveId: 'CVE-2024-6119' }],
  },
  affectedPackages: [
    { name: 'openssl', version: '3.0.14-1~deb12u2', notFixedYet: false },
    { name: 'libssl3', version: '3.0.14-1~deb12u2', notFixedYet: false },
  ],
  references: [],
};

function server(routes: Record<string, () => Response>) {
  return vi.fn<typeof fetch>(async (url) => {
    const u = String(url);
    if (u === '/v1/sources') return json(sources);
    const hit = Object.keys(routes).find((p) => u.startsWith(p));
    return hit ? routes[hit]() : json(page([]));
  });
}

describe('OvalPage', () => {
  it("lists a package's definitions with fixed versions and CVEs", async () => {
    const fetchApi = server({
      '/v1/oval/debian/12/packages/openssl': () => json(page([definition])),
    });
    renderWithProviders(<App />, {
      route: '/oval?family=debian&release=12&tab=package&name=openssl',
      fetchApi,
    });
    expect(await screen.findByRole('link', { name: 'CVE-2024-6119' })).toBeInTheDocument();
    expect(screen.getByText('openssl 3.0.14-1~deb12u2')).toBeInTheDocument();
    expect(screen.queryByText(/libssl3/)).not.toBeInTheDocument();
    expect(requestedUrls(fetchApi)).toContain('/v1/oval/debian/12/packages/openssl?limit=25');
  });

  it('shows the 404 for an unconfigured release and keeps the pickers usable', async () => {
    const fetchApi = server({
      '/v1/oval/debian/11/advisories': () =>
        problem(404, { title: 'Not Found', detail: 'release 11 is not configured' }),
    });
    renderWithProviders(<App />, {
      route: '/oval?family=debian&release=11&tab=advisories',
      fetchApi,
    });
    expect(await screen.findByText('404 Not Found')).toBeInTheDocument();
    await userEvent.click(screen.getByLabelText('Release'));
    expect(within(screen.getByRole('listbox')).getByText('12')).toBeInTheDocument();
  });

  it('warns when the URL names a release the server does not have', async () => {
    const fetchApi = server({});
    renderWithProviders(<App />, { route: '/oval?family=debian&release=11', fetchApi });
    expect(
      await screen.findByText(
        'debian 11 is not an enabled OVAL release on this server, so its calls answer 404. Enabled: alpine 3.24, amazon 2023, debian 12.',
      ),
    ).toBeInTheDocument();
  });

  it('offers Raw JSON for a CVE lookup', async () => {
    const fetchApi = server({
      '/v1/oval/debian/12/cves/': () => json({ definitions: [definition] }),
    });
    renderWithProviders(<App />, {
      route: '/oval?family=debian&release=12&tab=cve&cve=CVE-2024-6119',
      fetchApi,
    });
    await screen.findByText('DSA-5764-1 openssl - security update');
    expect(screen.getByRole('button', { name: 'Raw JSON' })).toBeInTheDocument();
  });

  it('offers an arch filter only for families whose feeds give one', async () => {
    const fetchApi = server({});
    const { unmount } = renderWithProviders(<App />, {
      route: '/oval?family=amazon&release=2023&tab=package',
      fetchApi,
    });
    expect(await screen.findByLabelText('Architecture (optional)')).toBeInTheDocument();
    unmount();
    renderWithProviders(<App />, { route: '/oval?family=debian&release=12&tab=package', fetchApi });
    expect(await screen.findByLabelText('Package name')).toBeInTheDocument();
    expect(screen.queryByLabelText('Architecture (optional)')).not.toBeInTheDocument();
  });

  it('looks a CVE up in a release, normalizing the ID', async () => {
    const fetchApi = server({
      '/v1/oval/debian/12/cves/': () => json({ definitions: [definition] }),
    });
    renderWithProviders(<App />, {
      route: '/oval?family=debian&release=12&tab=cve&cve=cve-2024-6119',
      fetchApi,
    });
    expect(await screen.findByText('DSA-5764-1 openssl - security update')).toBeInTheDocument();
    expect(requestedUrls(fetchApi)).toContain('/v1/oval/debian/12/cves/CVE-2024-6119');
  });

  it("lists a release's advisories", async () => {
    const fetchApi = server({
      '/v1/oval/debian/12/advisories': () =>
        json(page([{ advisoryId: 'DSA-5764-1', cveIds: ['CVE-2024-6119'] }])),
    });
    renderWithProviders(<App />, {
      route: '/oval?family=debian&release=12&tab=advisories',
      fetchApi,
    });
    expect(await screen.findByText('DSA-5764-1')).toBeInTheDocument();
    expect(requestedUrls(fetchApi)).toContain('/v1/oval/debian/12/advisories?limit=25');
  });

  it('defaults to the first configured release', async () => {
    const fetchApi = server({});
    renderWithProviders(<App />, { route: '/oval', fetchApi });
    expect(await screen.findByLabelText('Package name')).toBeInTheDocument();
    expect(screen.getByLabelText('Family')).toHaveTextContent('alpine');
  });
});
