// vf-nullable-type-lists: no oneOf or anyOf with a {type: 'null'} member;
// nullable values use a type list such as [string, 'null'].
const SKIP = new Set(['example', 'examples']);

function walk(node, path, results) {
  if (Array.isArray(node)) {
    node.forEach((v, i) => walk(v, [...path, i], results));
    return;
  }
  if (!node || typeof node !== 'object') return;
  for (const key of ['oneOf', 'anyOf']) {
    const members = node[key];
    if (Array.isArray(members) && members.some((s) => s && s.type === 'null')) {
      results.push({ message: `${key} with a null member; use a type list that includes "null" instead`, path });
    }
  }
  for (const [k, v] of Object.entries(node)) {
    if (SKIP.has(k)) continue;
    walk(v, [...path, k], results);
  }
}

export default function vfNullableTypeLists(doc) {
  const results = [];
  walk(doc, [], results);
  return results;
}
