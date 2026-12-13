// vf-operation-id: present, lower camel case (acronyms allowed), unique.
const METHODS = ['get', 'put', 'post', 'delete', 'options', 'head', 'patch', 'trace'];
const PATTERN = /^[a-z][a-zA-Z0-9]*$/;

function pointer(path) {
  return '/' + path.map((s) => String(s).replace(/~/g, '~0').replace(/\//g, '~1')).join('/');
}

export default function vfOperationId(doc) {
  const results = [];
  const seen = new Map();
  for (const [p, item] of Object.entries((doc && doc.paths) || {})) {
    for (const m of METHODS) {
      const op = item && item[m];
      if (!op) continue;
      const path = ['paths', p, m];
      const id = op.operationId;
      if (typeof id !== 'string' || id === '') {
        results.push({ message: 'operation has no operationId', path });
        continue;
      }
      if (!PATTERN.test(id)) {
        results.push({ message: `operationId "${id}" is not lower camel case`, path: [...path, 'operationId'] });
      }
      if (!seen.has(id)) seen.set(id, []);
      seen.get(id).push(path);
    }
  }
  for (const [id, paths] of seen) {
    if (paths.length > 1) {
      results.push({
        message: `operationId "${id}" is used by ${paths.length} operations: ${paths.map(pointer).join(', ')}`,
        path: paths[paths.length - 1],
      });
    }
  }
  return results;
}
