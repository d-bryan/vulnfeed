// A node:http middleware that looks a CVE up in vulnfeed,
// attaches it to the request and leaves the reply to the
// handler. Usage: node server.ts
import { createServer } from 'node:http';
import type { IncomingMessage, ServerResponse } from 'node:http';
import {
  Configuration,
  CveApi,
  ResponseError,
} from '@d-bryan/vulnfeed-sdk-fetch';
import type { CveDetail } from '@d-bryan/vulnfeed-sdk-fetch';

type Handler = (
  req: IncomingMessage,
  res: ServerResponse,
) => unknown;

const basePath =
  process.env.VULNFEED_URL || 'http://127.0.0.1:8080';
const api = new CveApi(new Configuration({ basePath }));
// Keyed by the request, so the CVE is dropped with it and no
// one else sees it.
const attached = new WeakMap<IncomingMessage, CveDetail>();

function reply(
  res: ServerResponse,
  status: number,
  body: unknown,
): void {
  res.writeHead(status, { 'content-type': 'application/json' });
  res.end(JSON.stringify(body));
}

/**
 * Reads ?cve=, calls getCve with a 5 second timeout and attaches
 * the result. A vulnfeed 404 is a 404 here; any other failure, a
 * timeout included, is a 502. The call also stops if the client
 * hangs up.
 */
function enrich(next: Handler): Handler {
  return async (req, res) => {
    const url = new URL(req.url ?? '/', 'http://localhost');
    const id = url.searchParams.get('cve');
    if (!id) return reply(res, 400, { error: 'cve is required' });
    const hangup = new AbortController();
    res.on('close', () => hangup.abort());
    const signal = AbortSignal.any([
      AbortSignal.timeout(5_000),
      hangup.signal,
    ]);
    try {
      const cve = await api.getCve({ cveId: id }, { signal });
      attached.set(req, cve);
    } catch (e) {
      const notFound =
        e instanceof ResponseError && e.response.status === 404;
      if (notFound) {
        return reply(res, 404, { error: `${id} not found` });
      }
      console.error('getCve:', String(e));
      return reply(res, 502, { error: 'vulnfeed lookup failed' });
    }
    return next(req, res);
  };
}

/** Answers from the CVE that enrich attached. */
const triage: Handler = (req, res) => {
  const cve = attached.get(req);
  if (!cve) return reply(res, 500, { error: 'no CVE attached' });
  const nvd = cve.nvd?.[0];
  reply(res, 200, {
    cve: cve.cveId,
    summary: nvd?.descriptions?.[0]?.value ?? '',
    published: nvd?.publishedDate ?? null,
  });
};

const routes: Record<string, Handler> = {
  'GET /triage': enrich(triage),
};

createServer(async (req, res) => {
  const url = new URL(req.url ?? '/', 'http://localhost');
  const handler = routes[`${req.method} ${url.pathname}`];
  if (handler) await handler(req, res);
  else reply(res, 404, { error: 'no such route' });
}).listen(9090, '127.0.0.1');
