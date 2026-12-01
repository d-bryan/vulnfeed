import { screen } from '@testing-library/react';
import App from './App';
import { json, problem } from './test/fixtures';
import { renderWithProviders } from './test/render';

describe('App routes', () => {
  it.each([
    ['/', 'Sources'],
    ['/cves', 'CVE lookup'],
    ['/cves/CVE-2024-3400', 'CVE lookup'],
    ['/cves/batch', 'CVE batch'],
    ['/cves/browse', 'Browse CVE IDs'],
    ['/cves/advisories', 'CVE advisories'],
    ['/cves/advisories/paloalto', 'CVE advisories'],
    ['/cpes', 'CPE'],
    ['/oval', 'OVAL'],
    ['/msrc', 'MSRC'],
  ])('%s shows the %s screen', async (route, heading) => {
    renderWithProviders(<App />, { route });
    expect(await screen.findByRole('heading', { level: 1, name: heading })).toBeInTheDocument();
  });

  it('has a navigation entry for every screen', () => {
    renderWithProviders(<App />);
    const nav = screen.getAllByRole('navigation')[0];
    for (const name of [
      'Sources',
      'Lookup',
      'Batch',
      'Browse',
      'Advisories',
      'CPE',
      'OVAL',
      'MSRC',
    ]) {
      expect(nav).toHaveTextContent(name);
    }
  });

  it('shows the server as reachable when listSources succeeds', async () => {
    renderWithProviders(<App />, {
      fetchApi: vi.fn<typeof fetch>(async () => json({ items: [] })),
    });
    expect(await screen.findByLabelText('vulnfeed server: reachable')).toBeInTheDocument();
  });

  it('shows the server as unreachable when the proxy fails', async () => {
    renderWithProviders(<App />, {
      fetchApi: vi.fn<typeof fetch>(async () => new Response('', { status: 502 })),
    });
    expect(
      await screen.findByLabelText('vulnfeed server: unreachable', {}, { timeout: 5000 }),
    ).toBeInTheDocument();
  });

  it('shows the server as answering with an error for a problem document', async () => {
    renderWithProviders(<App />, {
      fetchApi: vi.fn<typeof fetch>(async () => problem(503, { title: 'Service Unavailable' })),
    });
    expect(
      await screen.findByLabelText('vulnfeed server: error', {}, { timeout: 5000 }),
    ).toBeInTheDocument();
  });
});
