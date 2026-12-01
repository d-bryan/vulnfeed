import { screen } from '@testing-library/react';
import App from '../../App';
import { json, problem } from '../../test/fixtures';
import { renderWithProviders, requestedUrls } from '../../test/render';

const vulnerability = {
  cveId: 'CVE-2024-38063',
  title: 'Windows TCP/IP Remote Code Execution Vulnerability',
  description: '<p>Remote <b>code</b> execution<script>alert(1)</script></p>',
  url: 'https://msrc.microsoft.com/update-guide/vulnerability/CVE-2024-38063',
  exploitStatus: 'Publicly Disclosed:No;Exploited:No',
  acknowledgments: [],
  faqs: [],
  products: [
    {
      name: 'Windows 11 Version 23H2 for x64-based Systems',
      severity: 'Critical',
      impact: 'Remote Code Execution',
      kbs: [{ article: '5041585', fixedBuild: '10.0.22631.4037' }],
    },
  ],
  revisions: [
    { number: '1.0', date: '2024-08-13T07:00:00Z', description: 'Information published.' },
  ],
};

function server(route: string, response: () => Response) {
  return vi.fn<typeof fetch>(async (url) =>
    String(url).startsWith(route) ? response() : json({ items: [] }),
  );
}

describe('MsrcPage', () => {
  it('shows a vulnerability with its products and KBs, as text', async () => {
    const fetchApi = server('/v1/msrc/vulnerabilities/', () => json(vulnerability));
    const { container } = renderWithProviders(<App />, {
      route: '/msrc?tab=vuln&cve=CVE-2024-38063',
      fetchApi,
    });
    expect(
      await screen.findByText('Windows TCP/IP Remote Code Execution Vulnerability'),
    ).toBeInTheDocument();
    expect(screen.getByText('Windows 11 Version 23H2 for x64-based Systems')).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'KB5041585' })).toHaveAttribute(
      'href',
      '/msrc?tab=kb&kb=5041585',
    );
    expect(screen.getByText(/Remote code execution/)).toBeInTheDocument();
    expect(container.querySelector('script')).toBeNull();
    expect(requestedUrls(fetchApi)).toContain('/v1/msrc/vulnerabilities/CVE-2024-38063');
  });

  it("says when Microsoft's data has no record of a CVE", async () => {
    const fetchApi = server('/v1/msrc/vulnerabilities/', () =>
      problem(404, { title: 'Not Found' }),
    );
    renderWithProviders(<App />, { route: '/msrc?tab=vuln&cve=cve-2024-3400', fetchApi });
    expect(
      await screen.findByText("Microsoft's data has no record of CVE-2024-3400."),
    ).toBeInTheDocument();
  });

  it('strips a KB prefix and marks the newest superseding KB', async () => {
    const fetchApi = server('/v1/msrc/kbs/', () =>
      json({ kbId: '5034441', supersededBy: { kbIds: ['5035845', '5040442'] } }),
    );
    renderWithProviders(<App />, { route: '/msrc?tab=kb&kb=KB5034441', fetchApi });
    expect(await screen.findByText('newest')).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'KB5040442' })).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'KB5035845' })).toBeInTheDocument();
    expect(requestedUrls(fetchApi)).toContain('/v1/msrc/kbs/5034441/supersedence');
  });

  it('treats a KB with no supersedence entry as current', async () => {
    const fetchApi = server('/v1/msrc/kbs/', () => problem(404, { title: 'Not Found' }));
    renderWithProviders(<App />, { route: '/msrc?tab=kb&kb=5034441', fetchApi });
    expect(await screen.findByText(/Nothing supersedes KB5034441/)).toBeInTheDocument();
  });
});
