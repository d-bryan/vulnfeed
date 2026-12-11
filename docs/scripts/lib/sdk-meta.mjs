import { posix } from 'node:path';
import { parse } from 'yaml';

/** The directory `buildSdkMeta` needs listed, and the metadata files it reads, all repo-relative. */
export const JAVA_SRC = 'sdks/java/src/main/java';
const FETCH = 'sdks/typescript-fetch/package.json';
const ANGULAR = 'sdks/typescript-angular/package.json';
const GO = 'sdks/go/go.mod';
const POM = 'sdks/java/pom.xml';
const PYTHON = 'sdks/python/pyproject.toml';
const CONFIG = 'config/sdk-common.yaml';
// The spec the SDKs are generated from, derived from the server release spec/spec.lock pins (00-INDEX rule 7).
const SPEC = 'spec/derived/openapi-3.0.yaml';
export const SDK_FILES = [FETCH, ANGULAR, GO, POM, PYTHON, CONFIG, SPEC];

const fail = (file, what) => new Error(`${file}: ${what}`);

function fromPackageJson(file, text) {
  let pkg;
  try {
    pkg = JSON.parse(text);
  } catch (err) {
    throw fail(file, `invalid JSON (${err.message})`);
  }
  for (const key of ['name', 'version']) {
    if (typeof pkg[key] !== 'string' || !pkg[key]) throw fail(file, `no ${key}`);
  }
  return { package: pkg.name, version: pkg.version, import: pkg.name };
}

function fromGoMod(file, text) {
  const module = /^module\s+(\S+)\s*$/m.exec(text)?.[1];
  if (!module) throw fail(file, 'no module line');
  return { package: module, version: null, import: module };
}

/** Text of the direct children of the root element, so `<parent>`, `<build>` and `<dependencies>` contents never count. */
function projectChildren(text) {
  const children = {};
  let depth = 0;
  let open = null;
  const tags = /<!--[\s\S]*?-->|<\?[\s\S]*?\?>|<(\/?)([\w:.-]+)[^>]*?(\/?)>|([^<]+)/g;
  for (const [, closing, name, selfClosing, chars] of text.matchAll(tags)) {
    if (chars !== undefined) {
      if (depth === 2 && open) children[open] = (children[open] ?? '') + chars;
    } else if (name) {
      if (closing) {
        depth -= 1;
        if (depth === 1) open = null;
      } else if (!selfClosing) {
        depth += 1;
        if (depth === 2) open = name;
      }
    }
  }
  return Object.fromEntries(Object.entries(children).map(([k, v]) => [k, v.trim()]));
}

function fromPom(file, text, paths) {
  const { groupId, artifactId, version } = projectChildren(text);
  for (const [key, value] of Object.entries({ groupId, artifactId, version })) {
    if (!value) throw fail(file, `no project-level ${key}`);
  }
  const clients = paths.filter((p) => p.endsWith('/ApiClient.java'));
  if (clients.length === 0) throw fail(POM, `no ApiClient.java under ${JAVA_SRC}`);
  if (clients.length > 1) throw fail(POM, `more than one ApiClient.java under ${JAVA_SRC}`);
  const pkg = posix.relative(JAVA_SRC, posix.dirname(clients[0])).split('/').join('.');
  return { package: `${groupId}:${artifactId}`, version, import: pkg };
}

function fromPyproject(file, text) {
  const section = /^\[project\]\s*$([\s\S]*?)(?=^\[|(?![\s\S]))/m.exec(text)?.[1] ?? '';
  const field = (key) => new RegExp(`^${key}\\s*=\\s*"([^"]+)"`, 'm').exec(section)?.[1];
  const name = field('name');
  const version = field('version');
  if (!name) throw fail(file, 'no [project] name');
  if (!version) throw fail(file, 'no [project] version');
  return { package: name, version, import: name };
}

/** The operations every SDK leaves out (`excludeOperations`), sorted. A missing key is an error: an empty list says none. */
function fromConfig(file, text) {
  let config;
  try {
    config = parse(text);
  } catch (err) {
    throw fail(file, `invalid YAML (${err.message})`);
  }
  const ids = config?.excludeOperations;
  if (ids === undefined) throw fail(file, 'no excludeOperations list');
  if (!Array.isArray(ids) || ids.some((id) => typeof id !== 'string' || !id)) {
    throw fail(file, 'excludeOperations must be a list of operation ids');
  }
  return [...new Set(ids)].sort();
}

/** The `info.version` of the SDK's pinned spec, which can lag the server's current spec until the SDK re-pins. */
function fromSpec(file, text) {
  let spec;
  try {
    spec = parse(text);
  } catch (err) {
    throw fail(file, `invalid YAML (${err.message})`);
  }
  const version = spec?.info?.version;
  if (version === undefined || version === null || version === '') throw fail(file, 'no info.version');
  return String(version);
}

/**
 * The API version the SDKs were generated against, the SDK table and the excluded operations, from the packages' own metadata, in tab order.
 * `read(path)` returns the text of a repo-relative path at the synced commit; `paths` lists every blob under `JAVA_SRC`.
 */
export function buildSdkMeta(read, paths) {
  const sdks = [
    { id: 'typescript-fetch', label: 'TypeScript', ...fromPackageJson(FETCH, read(FETCH)) },
    { id: 'typescript-angular', label: 'Angular', ...fromPackageJson(ANGULAR, read(ANGULAR)) },
    { id: 'go', label: 'Go', ...fromGoMod(GO, read(GO)) },
    { id: 'java', label: 'Java', ...fromPom(POM, read(POM), paths) },
    { id: 'python', label: 'Python', ...fromPyproject(PYTHON, read(PYTHON)) },
  ];
  return { apiVersion: fromSpec(SPEC, read(SPEC)), sdks, excludedOperations: fromConfig(CONFIG, read(CONFIG)) };
}
