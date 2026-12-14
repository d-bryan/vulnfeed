import type { ErrorModel } from '@d-bryan/vulnfeed-sdk-fetch';

/** A JSON response, as vulnfeed sends for a successful call. */
export function json(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });
}

/** An RFC 9457 problem document, as vulnfeed sends for a failed call. */
export function problem(status: number, model: Partial<ErrorModel>): Response {
  return new Response(JSON.stringify({ status, ...model }), {
    status,
    headers: { 'Content-Type': 'application/problem+json' },
  });
}

const CVE_SOURCES = ['nvd', 'mitre', 'vulncheck', 'euvd', 'cisco', 'paloalto', 'fortinet', 'jvn'];

/** A CveDetail body with every source array empty, unless overridden. */
export function cveDetail(cveId: string, overrides: Record<string, unknown> = {}) {
  return {
    cveId,
    ...Object.fromEntries(CVE_SOURCES.map((s) => [s, []])),
    ...overrides,
  };
}

/** A paged body. */
export function page<T>(items: T[] | null, nextCursor?: string) {
  return nextCursor === undefined ? { items } : { items, nextCursor };
}
