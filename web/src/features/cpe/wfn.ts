/**
 * CPE vendor and product names come back in WFN form, with punctuation
 * backslash-escaped (`pan\-os`). The raw value is what listCpes takes back;
 * this is only for showing it.
 */
export function unescapeWfn(s: string): string {
  return s.replace(/\\(.)/g, '$1');
}
