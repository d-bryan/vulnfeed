// vf-named-enums: no enum outside components/schemas.
// Example values are data, not schemas, so they are not searched.
const SKIP = new Set(['example', 'examples']);

function walk(node, path, param, results) {
  if (Array.isArray(node)) {
    node.forEach((v, i) => walk(v, [...path, i], param, results));
    return;
  }
  if (!node || typeof node !== 'object') return;
  // A parameter object: remember its name for the message.
  if (typeof node.name === 'string' && typeof node.in === 'string') {
    param = node.name;
  }
  const inComponents = path[0] === 'components' && path[1] === 'schemas';
  if (Array.isArray(node.enum) && !inComponents) {
    const owner = param ? `parameter "${param}"` : 'schema';
    results.push({ message: `${owner} declares an inline enum; move it to a named schema under components/schemas`, path });
  }
  for (const [k, v] of Object.entries(node)) {
    if (SKIP.has(k)) continue;
    walk(v, [...path, k], param, results);
  }
}

export default function vfNamedEnums(doc) {
  const results = [];
  walk(doc, [], '', results);
  return results;
}
