// vf-camel-path-params: path parameter names are lower camel case with no run of
// capitals (cveId, not cveID), so every generator derives the same parameter name.
const METHODS = ['get', 'put', 'post', 'delete', 'options', 'head', 'patch', 'trace'];
const CAMEL = /^[a-z][a-z0-9]*([A-Z][a-z0-9]+)*$/;

// suggest lowers every capital that follows another capital: cveID -> cveId.
function suggest(name) {
  return name.replace(/([A-Z])([A-Z]+)/g, (_, first, rest) => first + rest.toLowerCase());
}

function check(params, path, results) {
  (params || []).forEach((param, i) => {
    if (!param || param.in !== 'path' || typeof param.name !== 'string') return;
    if (!CAMEL.test(param.name)) {
      results.push({ message: `path parameter "${param.name}" is not lower camel case; use "${suggest(param.name)}"`, path: [...path, i] });
    }
  });
}

export default function vfCamelPathParams(doc) {
  const results = [];
  for (const [p, item] of Object.entries((doc && doc.paths) || {})) {
    if (!item) continue;
    check(item.parameters, ['paths', p, 'parameters'], results);
    for (const m of METHODS) {
      if (item[m]) check(item[m].parameters, ['paths', p, m, 'parameters'], results);
    }
  }
  return results;
}
