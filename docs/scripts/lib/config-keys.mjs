// The dotted path of every leaf key in a YAML file whose settings are all commented out (the synced
// deploy/config.yaml), in file order. A key line is `#`, an indent, then `key:`. A line whose text
// after the first `#` starts, after spaces, with another `#` is a comment, and so is any line whose
// text is not `key:`. Nesting comes from indentation, and a leaf is a key with an inline value.

const KEY_LINE = /^#( *)([A-Za-z0-9_.-]+):(.*)$/;

/** @param {string} yamlText @returns {string[]} */
export function configKeys(yamlText) {
  const keys = [];
  const parents = []; // { indent, key } of the open, value-less keys
  for (const line of yamlText.split('\n')) {
    const match = line.match(KEY_LINE);
    if (!match) continue;
    const [, spaces, key, rest] = match;
    const indent = spaces.length;
    while (parents.length > 0 && parents[parents.length - 1].indent >= indent) parents.pop();
    const value = rest.replace(/(^|\s)#.*$/, '').trim();
    if (value === '') parents.push({ indent, key });
    else keys.push([...parents.map((p) => p.key), key].join('.'));
  }
  return keys;
}
