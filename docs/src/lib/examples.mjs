// Where the runnable examples live: one curl file per operation, and one SDK snippet per language
// and operation. Paths are relative to the repo root.
import { api } from './api.mjs';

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

/** Operations the five SDKs leave out: the liveness and readiness probes (`excludeOperations` in the SDK's config/sdk-common.yaml). */
export const SDK_EXCLUDED = ['health', 'ready'];

/** The operations of a tag that an SDK can call, in `api.tags` order. */
export function sdkOperations(tag) {
  const entry = api.tags.find((t) => t.name === tag);
  if (!entry) throw new Error(`unknown tag ${tag}`);
  return entry.operations.filter((id) => !SDK_EXCLUDED.includes(id));
}

/** `examples/setup/<lang>/<file>`: the client setup the SDK overview shows. */
export function setupPath(langId) {
  const file = { 'typescript-fetch': 'client.ts', 'typescript-angular': 'app.config.ts', go: 'client.go', java: 'Client.java', python: 'client.py' }[langId];
  if (!file) throw new Error(`unknown language ${langId}`);
  return `examples/setup/${langId}/${file}`;
}
