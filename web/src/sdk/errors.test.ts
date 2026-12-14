import { Configuration, CveApi } from '@d-bryan/vulnfeed-sdk-fetch';
import { problem } from '../test/fixtures';
import { describeError } from './errors';

/** Runs a real SDK call against a stub and returns what it threw. */
async function failureFrom(fetchApi: typeof fetch): Promise<unknown> {
  const api = new CveApi(new Configuration({ basePath: '', fetchApi }));
  try {
    await api.getCve({ cveId: 'CVE-2099-0001' });
  } catch (e) {
    return e;
  }
  throw new Error('expected the call to fail');
}

describe('describeError', () => {
  it('reads a problem document', async () => {
    const e = await failureFrom(async () =>
      problem(404, { title: 'Not Found', detail: 'no enabled CVE feed has CVE-2099-0001' }),
    );
    expect(await describeError(e)).toMatchObject({
      kind: 'problem',
      status: 404,
      error: { title: 'Not Found', detail: 'no enabled CVE feed has CVE-2099-0001' },
    });
  });

  it('keeps the field errors of a problem document', async () => {
    const e = await failureFrom(async () =>
      problem(400, {
        title: 'Bad Request',
        errors: [{ location: 'body.cveIds[0]', message: 'expected pattern' }],
      }),
    );
    const ui = await describeError(e);
    expect(ui.kind === 'problem' && ui.error?.errors?.[0].message).toBe('expected pattern');
  });

  it('treats a proxy 502 with an HTML body as unreachable', async () => {
    const e = await failureFrom(
      async () => new Response('<html>Bad Gateway</html>', { status: 502 }),
    );
    expect(await describeError(e)).toEqual({ kind: 'unreachable', status: 502 });
  });

  it('treats an empty 500 as unreachable', async () => {
    const e = await failureFrom(async () => new Response(null, { status: 500 }));
    expect(await describeError(e)).toEqual({ kind: 'unreachable', status: 500 });
  });

  it('treats a network failure as unreachable', async () => {
    const e = await failureFrom(async () => {
      throw new TypeError('Failed to fetch');
    });
    expect(await describeError(e)).toEqual({ kind: 'unreachable' });
  });

  it('reports a non-problem 404 by status only', async () => {
    const e = await failureFrom(async () => new Response('not here', { status: 404 }));
    const ui = await describeError(e);
    expect(ui).toMatchObject({ kind: 'problem', status: 404 });
    expect(ui.kind === 'problem' && ui.error).toBeUndefined();
  });

  it('reports anything else by its message', async () => {
    expect(await describeError(new Error('boom'))).toEqual({ kind: 'unknown', message: 'boom' });
  });
});
