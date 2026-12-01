import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import App from '../../App';
import { cveDetail, json, page } from '../../test/fixtures';
import { renderWithProviders, requestedUrls } from '../../test/render';

describe('CveBatchPage', () => {
  it('sends the IDs from the URL and marks the ones not found', async () => {
    const fetchApi = vi.fn<typeof fetch>(async (url) =>
      String(url) === '/v1/cves/batch'
        ? json({ cves: [cveDetail('CVE-2024-3400')] })
        : json({ items: [] }),
    );
    renderWithProviders(<App />, {
      route: '/cves/batch?ids=CVE-2024-3400,CVE-2099-0001',
      fetchApi,
    });
    const missing = await screen.findByRole('row', { name: /CVE-2099-0001/ });
    expect(within(missing).getByText('Not in the loaded feeds')).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'CVE-2024-3400' })).toBeInTheDocument();
    const call = fetchApi.mock.calls.find((c) => String(c[0]) === '/v1/cves/batch')!;
    expect(call[1]?.method).toBe('POST');
    expect(JSON.parse(String(call[1]?.body))).toEqual({
      cveIds: ['CVE-2024-3400', 'CVE-2099-0001'],
    });
  });

  it('refuses invalid IDs before calling', async () => {
    const fetchApi = vi.fn<typeof fetch>(async () => json({ items: [] }));
    renderWithProviders(<App />, { route: '/cves/batch', fetchApi });
    await userEvent.type(screen.getByLabelText('CVE IDs'), 'CVE-2024-3400 nope');
    expect(screen.getByText('Not CVE IDs: nope')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Look up' })).toBeDisabled();
    expect(requestedUrls(fetchApi)).not.toContain('/v1/cves/batch');
  });
});

describe('forms follow the URL', () => {
  it('fills the CPE filter when a Try chip changes the URL', async () => {
    const fetchApi = vi.fn<typeof fetch>(async () => json(page([])));
    renderWithProviders(<App />, { route: '/cves/browse', fetchApi });
    await userEvent.click(await screen.findByText('Try: cpe:/o:paloaltonetworks:pan-os'));
    expect(await screen.findByLabelText('CPE filter (optional)')).toHaveValue(
      'cpe:/o:paloaltonetworks:pan-os',
    );
  });

  it('fills the batch list when a Try chip changes the URL', async () => {
    const fetchApi = vi.fn<typeof fetch>(async () => json({ cves: [] }));
    renderWithProviders(<App />, { route: '/cves/batch', fetchApi });
    await userEvent.click(await screen.findByText(/^Try: CVE-2024-3400, /));
    expect(screen.getByLabelText('CVE IDs')).toHaveValue(
      'CVE-2024-3400\nCVE-2024-38063\nCVE-2099-0001',
    );
  });

  it('shows the invalid IDs of a batch URL instead of dropping them', async () => {
    const fetchApi = vi.fn<typeof fetch>(async () => json({ items: [] }));
    renderWithProviders(<App />, { route: '/cves/batch?ids=CVE-2024-3400,foo', fetchApi });
    expect(await screen.findByText('Not CVE IDs: foo')).toBeInTheDocument();
    expect(requestedUrls(fetchApi)).not.toContain('/v1/cves/batch');
  });
});

describe('Raw JSON on paged results', () => {
  it('offers the pages the SDK returned', async () => {
    const fetchApi = vi.fn<typeof fetch>(async (url) =>
      String(url).startsWith('/v1/cves/ids')
        ? json(page(['CVE-2024-0001'], 'c1'))
        : json({ items: [] }),
    );
    renderWithProviders(<App />, { route: '/cves/browse', fetchApi });
    await screen.findByRole('link', { name: 'CVE-2024-0001' });
    await userEvent.click(screen.getByRole('button', { name: 'Raw JSON' }));
    expect(screen.getByText(/"nextCursor": "c1"/)).toBeInTheDocument();
  });
});

describe('CveBrowsePage', () => {
  it('pages through CVE IDs with the cursor', async () => {
    const fetchApi = vi.fn<typeof fetch>(async (url) => {
      const u = String(url);
      if (!u.startsWith('/v1/cves/ids')) return json({ items: [] });
      return u.includes('cursor=c1')
        ? json(page(['CVE-2024-0003']))
        : json(page(['CVE-2024-0001', 'CVE-2024-0002'], 'c1'));
    });
    renderWithProviders(<App />, { route: '/cves/browse', fetchApi });
    expect(await screen.findByRole('link', { name: 'CVE-2024-0002' })).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Load more' }));
    expect(await screen.findByRole('link', { name: 'CVE-2024-0003' })).toBeInTheDocument();
    expect(requestedUrls(fetchApi)).toContain('/v1/cves/ids?limit=50&cursor=c1');
    expect(screen.queryByRole('button', { name: 'Load more' })).not.toBeInTheDocument();
  });

  it('filters by CPE from the URL', async () => {
    const fetchApi = vi.fn<typeof fetch>(async () => json(page([])));
    renderWithProviders(<App />, {
      route: '/cves/browse?cpe=cpe%3A%2Fa%3Apaloaltonetworks%3Apan-os',
      fetchApi,
    });
    expect(await screen.findByText(/No CVE IDs/)).toBeInTheDocument();
    expect(requestedUrls(fetchApi)).toContain(
      '/v1/cves/ids?cpe=cpe%3A%2Fa%3Apaloaltonetworks%3Apan-os&limit=50',
    );
  });
});

describe('CveAdvisoriesPage', () => {
  it("lists a feed's advisories with their CVEs", async () => {
    const fetchApi = vi.fn<typeof fetch>(async (url) =>
      String(url).startsWith('/v1/cves/advisories/')
        ? json(page([{ advisoryId: 'PAN-SA-2024-0015', cveIds: ['CVE-2024-3400'] }]))
        : json({ items: [] }),
    );
    renderWithProviders(<App />, { route: '/cves/advisories/paloalto', fetchApi });
    expect(await screen.findByText('PAN-SA-2024-0015')).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'CVE-2024-3400' })).toBeInTheDocument();
    expect(requestedUrls(fetchApi)).toContain('/v1/cves/advisories/paloalto?limit=25');
  });

  it('asks for a feed when none is chosen', async () => {
    const fetchApi = vi.fn<typeof fetch>(async () => json({ items: [] }));
    renderWithProviders(<App />, { route: '/cves/advisories', fetchApi });
    expect(await screen.findByText(/Pick a feed/)).toBeInTheDocument();
    expect(requestedUrls(fetchApi).some((u) => u.startsWith('/v1/cves/advisories'))).toBe(false);
  });
});
