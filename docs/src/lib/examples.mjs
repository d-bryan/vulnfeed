// Where the runnable examples live: one curl file per operation, and one SDK snippet per language
// and operation. Paths are relative to the repo root.

/** The SDK languages in tab order. `lang` is the Expressive Code language of the snippet. */
export const LANGS = [
  { id: 'typescript-fetch', label: 'TypeScript', ext: 'ts', lang: 'ts' },
  { id: 'typescript-angular', label: 'Angular', ext: 'ts', lang: 'ts' },
  { id: 'go', label: 'Go', ext: 'go', lang: 'go' },
  { id: 'java', label: 'Java', ext: 'java', lang: 'java' },
  { id: 'python', label: 'Python', ext: 'py', lang: 'python' },
];

/** `examples/sdk/<lang>/<file>`; the file is PascalCase for Java, where it names the class. */
export function snippetPath(langId, op) {
  const lang = LANGS.find((l) => l.id === langId);
  if (!lang) throw new Error(`unknown language ${langId}`);
  const name = langId === 'java' ? op[0].toUpperCase() + op.slice(1) : op;
  return `examples/sdk/${langId}/${name}.${lang.ext}`;
}

/** `examples/curl/<operationId>.sh`. */
export const curlPath = (op) => `examples/curl/${op}.sh`;
