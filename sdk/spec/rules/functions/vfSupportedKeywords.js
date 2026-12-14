// vf-supported-keywords: none of the 3.1 keywords SPEC-001 section 4.2 disallows,
// no webhooks or components/pathItems, and no $ref sibling other than
// description and summary. Keys of a properties map are names, not keywords.
const DISALLOWED = new Set(['$defs', 'if', 'then', 'else', 'prefixItems', 'unevaluatedProperties',
  'dependentSchemas', 'dependentRequired', 'contentEncoding', 'contentMediaType']);
const NAME_MAPS = new Set(['properties', 'patternProperties', 'paths', 'responses', 'content',
  'schemas', 'parameters', 'headers', 'securitySchemes', 'callbacks', 'links', 'requestBodies']);
const SKIP = new Set(['example', 'examples']);
const REF_SIBLINGS = new Set(['$ref', 'description', 'summary']);

function walk(node, path, isNameMap, results) {
  if (Array.isArray(node)) {
    node.forEach((v, i) => walk(v, [...path, i], false, results));
    return;
  }
  if (!node || typeof node !== 'object') return;
  if (!isNameMap) {
    const found = Object.keys(node).filter((k) => DISALLOWED.has(k));
    if (found.length) {
      results.push({ message: `unsupported keyword ${found.map((k) => `"${k}"`).join(', ')}`, path });
    }
    if (typeof node.$ref === 'string') {
      const extra = Object.keys(node).filter((k) => !REF_SIBLINGS.has(k));
      if (extra.length) {
        results.push({ message: `$ref has sibling ${extra.map((k) => `"${k}"`).join(', ')}; only description and summary are allowed`, path });
      }
    }
  }
  for (const [k, v] of Object.entries(node)) {
    if (SKIP.has(k) && !isNameMap) continue;
    walk(v, [...path, k], !isNameMap && NAME_MAPS.has(k), results);
  }
}

export default function vfSupportedKeywords(doc) {
  const results = [];
  if (doc && doc.webhooks) results.push({ message: 'unsupported keyword "webhooks"', path: ['webhooks'] });
  if (doc && doc.components && doc.components.pathItems) {
    results.push({ message: 'unsupported keyword "pathItems"', path: ['components', 'pathItems'] });
  }
  walk(doc, [], false, results);
  return results;
}
