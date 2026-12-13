/**
 * Writes an SDK call the way an app would type it, for the "SDK call" card:
 * `formatCall('CveApi.getCve', { cveId: 'CVE-2024-3400' })` gives
 * `cveApi.getCve({ cveId: "CVE-2024-3400" })`.
 */
export function formatCall(label: string, params: Record<string, unknown>): string {
  const [apiClass, method] = label.split('.');
  const instance = apiClass.charAt(0).toLowerCase() + apiClass.slice(1);
  const entries = Object.entries(params).filter(([, v]) => v !== undefined);
  if (entries.length === 0) return `${instance}.${method}()`;
  const args = entries.map(([k, v]) => `${k}: ${JSON.stringify(v)}`).join(', ');
  return `${instance}.${method}({ ${args} })`;
}
