// vf-named-schemas: request and response media type schemas are a $ref to components/schemas.
const METHODS = ['get', 'put', 'post', 'delete', 'options', 'head', 'patch', 'trace'];

function checkContent(content, path, results) {
  for (const [type, media] of Object.entries(content || {})) {
    if (!media || media.schema === undefined) continue;
    const ref = media.schema && media.schema.$ref;
    if (typeof ref !== 'string' || !ref.startsWith('#/components/schemas/')) {
      results.push({ message: `${type} body schema is inline; reference a schema under components/schemas`, path: [...path, type, 'schema'] });
    }
  }
}

export default function vfNamedSchemas(doc) {
  const results = [];
  for (const [p, item] of Object.entries((doc && doc.paths) || {})) {
    for (const m of METHODS) {
      const op = item && item[m];
      if (!op) continue;
      const base = ['paths', p, m];
      if (op.requestBody && op.requestBody.content) {
        checkContent(op.requestBody.content, [...base, 'requestBody', 'content'], results);
      }
      for (const [code, resp] of Object.entries(op.responses || {})) {
        if (resp && resp.content) {
          checkContent(resp.content, [...base, 'responses', code, 'content'], results);
        }
      }
    }
  }
  return results;
}
