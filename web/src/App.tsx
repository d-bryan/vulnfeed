import { Route, Routes } from 'react-router';
import { Layout } from './components/Layout';
import { CpePage } from './features/cpe/CpePage';
import { CveAdvisoriesPage } from './features/cve/CveAdvisoriesPage';
import { CveBatchPage } from './features/cve/CveBatchPage';
import { CveBrowsePage } from './features/cve/CveBrowsePage';
import { CveLookupPage } from './features/cve/CveLookupPage';
import { MsrcPage } from './features/msrc/MsrcPage';
import { OvalPage } from './features/oval/OvalPage';
import { SourcesPage } from './features/sources/SourcesPage';

/** Every screen. Inputs live in the URL, so each view can be linked to. */
export default function App() {
  return (
    <Layout>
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
    </Layout>
  );
}
