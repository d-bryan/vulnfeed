import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import App from '../../App';
import { cveDetail, json, problem } from '../../test/fixtures';
import { renderWithProviders, requestedUrls } from '../../test/render';

const nvdRecord = {
  cveId: 'CVE-2024-3400',
  certs: [],
  cpes: [],
  cvss2: [],
  cvss3: [
    {
      baseScore: 9.8,
      baseSeverity: 'CRITICAL',
      vectorString: 'CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:H/I:H/A:H',
      exploitabilityScore: 3.9,
      impactScore: 5.9,
    },
  ],
  cvss40: [],
  cwes: [{ cweId: 'CWE-77' }],
  descriptions: [{ lang: 'en', value: 'A command injection in GlobalProtect.' }],
  references: [{ link: 'https://security.paloaltonetworks.com/CVE-2024-3400' }],
};

/** Answers getCve from `cve` and everything else (listSources) with an empty list. */
function server(cve: () => Response) {
  return vi.fn<typeof fetch>(async (url) =>
    String(url).startsWith('/v1/cves/') ? cve() : json({ items: [] }),
  );
}

describe('CveLookupPage', () => {
  it('normalizes the ID from the URL and shows the CVE per feed', async () => {
    const fetchApi = server(() => json(cveDetail('CVE-2024-3400', { nvd: [nvdRecord] })));
    renderWithProviders(<App />, { route: '/cves/cve-2024-3400', fetchApi });
    expect(await screen.findByRole('tab', { name: 'NVD' })).toBeInTheDocument();
    expect(screen.getByText('9.8 CRITICAL')).toBeInTheDocument();
    expect(screen.getAllByText('A command injection in GlobalProtect.').length).toBeGreaterThan(0);
    expect(requestedUrls(fetchApi)).toContain('/v1/cves/CVE-2024-3400');
    expect(screen.getByRole('link', { name: /MSRC for this CVE/ })).toHaveAttribute(
      'href',
      '/msrc?tab=vuln&cve=CVE-2024-3400',
    );
  });

  it('links to the CVE in every OVAL release with data loaded', async () => {
    const fetchApi = vi.fn<typeof fetch>(async (url) =>
      String(url).startsWith('/v1/cves/')
        ? json(cveDetail('CVE-2023-38545', { nvd: [{ ...nvdRecord, cveId: 'CVE-2023-38545' }] }))
        : json({
            items: [
              {
                source: 'oval',
                feed: 'alpine',
                release: '3.23',
                status: 'never-loaded',
                enabled: true,
              },
              { source: 'oval', feed: 'alpine', release: '3.24', status: 'ok', enabled: true },
              { source: 'oval', feed: 'debian', release: '12', status: 'ok', enabled: true },
            ],
          }),
    );
    renderWithProviders(<App />, { route: '/cves/CVE-2023-38545', fetchApi });
    expect(await screen.findByRole('link', { name: 'debian 12' })).toHaveAttribute(
      'href',
      '/oval?family=debian&release=12&tab=cve&cve=CVE-2023-38545',
    );
    expect(screen.getByRole('link', { name: 'alpine 3.24' })).toBeInTheDocument();
    expect(screen.queryByRole('link', { name: 'alpine 3.23' })).not.toBeInTheDocument();
  });

  it('shows an empty state when no loaded feed has the CVE', async () => {
    const fetchApi = server(() =>
      problem(404, { title: 'Not Found', detail: 'no enabled CVE feed has CVE-2024-3400' }),
    );
    renderWithProviders(<App />, { route: '/cves/CVE-2024-3400', fetchApi });
    expect(await screen.findByText('No loaded CVE feed has CVE-2024-3400.')).toBeInTheDocument();
  });

  it('rejects a malformed ID without calling the API', async () => {
    const fetchApi = server(() => json(cveDetail('CVE-2024-3400')));
    renderWithProviders(<App />, { route: '/cves', fetchApi });
    await userEvent.type(screen.getByLabelText('CVE ID'), 'nope{Enter}');
    expect(await screen.findByText('Use the form CVE-2024-3400')).toBeInTheDocument();
    expect(requestedUrls(fetchApi).filter((u) => u.startsWith('/v1/cves/'))).toEqual([]);
  });

  it('navigates to a typed ID', async () => {
    const fetchApi = server(() => json(cveDetail('CVE-2024-3400', { nvd: [nvdRecord] })));
    renderWithProviders(<App />, { route: '/cves', fetchApi });
    await userEvent.type(screen.getByLabelText('CVE ID'), 'cve-2024-3400{Enter}');
    expect(await screen.findByRole('tab', { name: 'NVD' })).toBeInTheDocument();
  });
});
