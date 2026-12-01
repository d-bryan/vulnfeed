import { LinearProgress } from '@mui/material';
import { lazy, Suspense } from 'react';
import { Route, Routes } from 'react-router';
import { Layout } from './components/Layout';
import { SourcesPage } from './features/sources/SourcesPage';

// Every screen but the landing one is its own chunk, fetched the first time
// it is opened. Sources stays in the entry chunk: it is the first screen and
// the fallback route, so a cold load never waits on a second request.
const CveLookupPage = lazy(() =>
  import('./features/cve/CveLookupPage').then((m) => ({ default: m.CveLookupPage })),
);
const CveBatchPage = lazy(() =>
  import('./features/cve/CveBatchPage').then((m) => ({ default: m.CveBatchPage })),
);
const CveBrowsePage = lazy(() =>
  import('./features/cve/CveBrowsePage').then((m) => ({ default: m.CveBrowsePage })),
);
const CveAdvisoriesPage = lazy(() =>
  import('./features/cve/CveAdvisoriesPage').then((m) => ({ default: m.CveAdvisoriesPage })),
);
const CpePage = lazy(() => import('./features/cpe/CpePage').then((m) => ({ default: m.CpePage })));
const OvalPage = lazy(() =>
  import('./features/oval/OvalPage').then((m) => ({ default: m.OvalPage })),
);
const MsrcPage = lazy(() =>
  import('./features/msrc/MsrcPage').then((m) => ({ default: m.MsrcPage })),
);

/** Every screen. Inputs live in the URL, so each view can be linked to. */
export default function App() {
  return (
    <Layout>
      {/* Inside Layout, so the app bar and nav stay up while a screen loads. */}
      <Suspense fallback={<LinearProgress aria-label="Loading screen" />}>
        <Routes>
          <Route path="/" element={<SourcesPage />} />
          <Route path="/cves/batch" element={<CveBatchPage />} />
          <Route path="/cves/browse" element={<CveBrowsePage />} />
          <Route path="/cves/advisories/:feed?" element={<CveAdvisoriesPage />} />
          <Route path="/cves/:cveId?" element={<CveLookupPage />} />
          <Route path="/cpes" element={<CpePage />} />
          <Route path="/oval" element={<OvalPage />} />
          <Route path="/msrc" element={<MsrcPage />} />
          <Route path="*" element={<SourcesPage />} />
        </Routes>
      </Suspense>
    </Layout>
  );
}
