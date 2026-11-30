// vf-one-tag: every operation has exactly one tag from the allowed list.
const METHODS = ['get', 'put', 'post', 'delete', 'options', 'head', 'patch', 'trace'];

export default function vfOneTag(doc, options) {
  const allowed = (options && options.allowed) || [];
  const results = [];
  for (const [p, item] of Object.entries((doc && doc.paths) || {})) {
    for (const m of METHODS) {
      const op = item && item[m];
      if (!op) continue;
      const path = ['paths', p, m];
      const tags = Array.isArray(op.tags) ? op.tags : [];
      if (tags.length !== 1) {
        results.push({ message: `operation has ${tags.length} tags; it needs exactly one of ${allowed.join(', ')}`, path });
      } else if (!allowed.includes(tags[0])) {
        results.push({ message: `operation has tag "${tags[0]}", not one of ${allowed.join(', ')}`, path });
      }
    }
  }
  return results;
}
