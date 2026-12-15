import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { paths } from '../src/paths';
import { renderAt } from './stack';

// Every test waits for the server's real answer, with real timers. Each looks
// for text only that answer can put on the page: the CVE ID in a search field,
// in the URL chip or in the SDK call card is there before the answer arrives.
const ANSWER = { timeout: 10_000 };

describe('every screen, through nginx, against the real server', () => {
  it('Sources lists the feeds the server has, and paloalto as loaded', async () => {
    renderAt(paths.sources());
    // The table names every configured feed even with no data loaded, so the
    // row's status is what the dataset decides.
    const row = await screen.findByRole('row', { name: /paloalto/ }, ANSWER);
    expect(within(row).getByText('ok')).toBeInTheDocument();
  });

  it('CVE lookup shows the Palo Alto advisory of CVE-2099-1001', async () => {
    renderAt(paths.cve('CVE-2099-1001'));
    // The advisory is on the Palo Alto tab, which exists only once the answer is in.
    await userEvent.click(await screen.findByRole('tab', { name: 'Palo Alto' }, ANSWER));
    // The heading is the advisory ID, a middle dot and the title.
    expect(
      await screen.findByText(/^EXAMPLE-SA-2099-0001 \u00b7 /, undefined, ANSWER),
    ).toBeVisible();
  });

  it('CVE batch finds one CVE and reports the other missing', async () => {
    renderAt(paths.cveBatch(['CVE-2099-1001', 'CVE-2099-9999']));
    expect(await screen.findByText('1 of 2 found.', undefined, ANSWER)).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'CVE-2099-1001' })).toBeInTheDocument();
    const missing = screen.getByRole('row', { name: /CVE-2099-9999/ });
    expect(within(missing).getByText('Not in the loaded feeds')).toBeInTheDocument();
    expect(within(missing).queryByRole('link')).toBeNull();
  });

  it('CVE browse lists the CVEs matching a CPE', async () => {
    renderAt(paths.cveBrowse('cpe:/a:examplecorp:widget_server'));
    expect(await screen.findByRole('link', { name: 'CVE-2099-1004' }, ANSWER)).toBeInTheDocument();
  });

  it('CVE advisories lists the Palo Alto advisory', async () => {
    renderAt(paths.cveAdvisories('paloalto'));
    expect(await screen.findByText('EXAMPLE-SA-2099-0001', undefined, ANSWER)).toBeInTheDocument();
  });

  it('CPE search finds the invented dictionary entry', async () => {
    renderAt(paths.cpeSearch('Example Corp Widget Server 1.0'));
    // The page shows the CPE 2.3 string and links the 2.2 URI.
    const link = await screen.findByRole(
      'link',
      { name: 'cpe:2.3:a:examplecorp:widget_server:1.0:*:*:*:*:*:*:*' },
      ANSWER,
    );
    expect(link).toHaveAttribute(
      'href',
      expect.stringContaining('cpe%3A%2Fa%3Aexamplecorp%3Awidget_server%3A1.0'),
    );
  });

  it('OVAL finds the Debian 12 definition for widget-utils', async () => {
    renderAt(paths.oval({ family: 'debian', release: '12', tab: 'package', name: 'widget-utils' }));
    expect(
      await screen.findByText('oval:org.debian:def:9001', undefined, ANSWER),
    ).toBeInTheDocument();
  });

  it('MSRC shows the product CVE-2099-2001 affects', async () => {
    renderAt(paths.msrcVuln('CVE-2099-2001'));
    expect(
      await screen.findByText('Example OS 1 for x64-based Systems', undefined, ANSWER),
    ).toBeInTheDocument();
  });

  it('KB supersedence shows the newest update of KB9000001', async () => {
    renderAt(paths.kb('9000001'));
    expect(await screen.findByText('KB9000003', undefined, ANSWER)).toBeInTheDocument();
    expect(screen.getByText('newest')).toBeInTheDocument();
  });

  it('a CVE the server does not have shows the not-found message', async () => {
    // The server's 404 is the answer the page turns into its message.
    renderAt(paths.cve('CVE-2099-9999'), { allow: [404] });
    expect(
      await screen.findByText('No loaded CVE feed has CVE-2099-9999.', undefined, ANSWER),
    ).toBeInTheDocument();
    // The 404 came from the server, through the proxy: the call card shows it.
    expect(screen.getByLabelText('SDK call')).toHaveTextContent(
      /GET \S*\/v1\/cves\/CVE-2099-9999 \u2192 404/,
    );
  });
});
