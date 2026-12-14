// vf-problem-responses: every 4xx, 5xx and default response has exactly one media
// type, application/problem+json, whose schema references ErrorModel.
const METHODS = ['get', 'put', 'post', 'delete', 'options', 'head', 'patch', 'trace'];
const ERROR_CODE = /^([45]\d\d|[45]XX|default)$/;
const WANT = '#/components/schemas/ErrorModel';

// resolveResponse follows a local $ref to components/responses.
function resolveResponse(doc, resp) {
  const ref = resp && resp.$ref;
  if (typeof ref !== 'string' || !ref.startsWith('#/components/responses/')) return resp;
  const name = ref.slice('#/components/responses/'.length);
  return ((doc.components || {}).responses || {})[name];
}

export default function vfProblemResponses(doc) {
  const results = [];
  for (const [p, item] of Object.entries((doc && doc.paths) || {})) {
    for (const m of METHODS) {
      const op = item && item[m];
      if (!op) continue;
      for (const [code, raw] of Object.entries(op.responses || {})) {
        if (!ERROR_CODE.test(code)) continue;
        const path = ['paths', p, m, 'responses', code];
        const resp = resolveResponse(doc, raw) || {};
        const types = Object.keys(resp.content || {});
        const schema = ((resp.content || {})['application/problem+json'] || {}).schema || {};
        if (types.length !== 1 || types[0] !== 'application/problem+json' || schema.$ref !== WANT) {
          results.push({
            message: `${code} response must be application/problem+json with ${WANT}; it has ${types.length ? types.join(', ') : 'no content'}`,
            path,
          });
        }
      }
    }
  }
  return results;
}
