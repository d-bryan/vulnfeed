import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import App from '../../App';
import { cveDetail, json, page } from '../../test/fixtures';
import { renderWithProviders, requestedUrls } from '../../test/render';

const panos = {
  uri: 'cpe:/a:paloaltonetworks:pan-os:10.2.9',
  formattedString: 'cpe:2.3:a:paloaltonetworks:pan-os:10.2.9:*:*:*:*:*:*:*',
  deprecated: false,
};

function server(routes: Record<string, unknown>) {
  return vi.fn<typeof fetch>(async (url) => {
    const u = String(url);
    const hit = Object.keys(routes).find((prefix) => u.startsWith(prefix));
    return json(hit ? routes[hit] : { items: [] });
  });
}

describe('CpePage', () => {
  it("lists a vendor/product pair's CPEs, each linking to its CVEs by URI", async () => {
    const fetchApi = server({ '/v1/cpes/paloaltonetworks/pan-os': page([panos]) });
    renderWithProviders(<App />, {
      route: '/cpes?tab=browse&vendor=paloaltonetworks&product=pan-os',
      fetchApi,
    });
    const link = await screen.findByRole('link', { name: panos.formattedString });
    expect(new URLSearchParams(link.getAttribute('href')!.split('?')[1]).get('cpe')).toBe(
      panos.uri,
    );
    expect(requestedUrls(fetchApi)).toContain('/v1/cpes/paloaltonetworks/pan-os?limit=50');
  });

  it('pages vendor/product pairs and opens one, keeping the escaped name for the call', async () => {
    const fetchApi = server({
      '/v1/cpes/vendor-products': page([{ vendor: 'paloaltonetworks', product: 'pan\\-os' }]),
      '/v1/cpes/paloaltonetworks/pan%5C-os': page([panos]),
    });
    renderWithProviders(<App />, { route: '/cpes', fetchApi });
    await userEvent.click(await screen.findByRole('link', { name: 'paloaltonetworks / pan-os' }));
    expect(await screen.findByRole('link', { name: panos.formattedString })).toBeInTheDocument();
    expect(screen.getByRole('heading', { name: 'paloaltonetworks / pan-os' })).toBeInTheDocument();
    expect(requestedUrls(fetchApi)).toContain('/v1/cpes/paloaltonetworks/pan%5C-os?limit=50');
  });

  it('searches CPE titles and shows the scores', async () => {
    const fetchApi = server({
      '/v1/cpes/search': {
        matches: [{ ...panos, title: 'Palo Alto Networks PAN-OS 10.2.9', score: 0.9312 }],
      },
    });
    renderWithProviders(<App />, { route: '/cpes?tab=search&q=pan-os', fetchApi });
    expect(await screen.findByText('0.93')).toBeInTheDocument();
    expect(screen.getByText('Palo Alto Networks PAN-OS 10.2.9')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Raw JSON' })).toBeInTheDocument();
    expect(requestedUrls(fetchApi)).toContain('/v1/cpes/search?title=pan-os&limit=50');
  });

  it('lists the CVEs matching a CPE URI', async () => {
    const fetchApi = server({ '/v1/cves/by-cpe': page([cveDetail('CVE-2024-3400')]) });
    renderWithProviders(<App />, {
      route: '/cpes?tab=cves&cpe=cpe%3A%2Fa%3Apaloaltonetworks%3Apan-os',
      fetchApi,
    });
    expect(await screen.findByRole('link', { name: 'CVE-2024-3400' })).toBeInTheDocument();
    expect(requestedUrls(fetchApi)).toContain(
      '/v1/cves/by-cpe?cpe=cpe%3A%2Fa%3Apaloaltonetworks%3Apan-os&limit=25',
    );
  });

  it('does not search for an empty title', async () => {
    const fetchApi = server({});
    renderWithProviders(<App />, { route: '/cpes?tab=search', fetchApi });
    expect(await screen.findByLabelText('CPE title')).toBeInTheDocument();
    expect(requestedUrls(fetchApi).some((u) => u.startsWith('/v1/cpes/search'))).toBe(false);
  });
});
