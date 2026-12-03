import test from 'node:test';
import assert from 'node:assert/strict';
import { existsSync, readFileSync, readdirSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { api } from '../../src/lib/api.mjs';
import sdk from '../../src/data/sdk.json' with { type: 'json' };
import { LANGS, curlPath, sdkOperations, setupPath, snippetPath } from '../../src/lib/examples.mjs';

const ROOT = join(dirname(fileURLToPath(import.meta.url)), '..', '..');

test('every operation has a curl example', () => {
  for (const id of Object.keys(api.operations)) {
    assert.ok(existsSync(join(ROOT, curlPath(id))), `missing ${curlPath(id)}`);
  }
  for (const file of readdirSync(join(ROOT, 'examples', 'curl')).filter((f) => f.endsWith('.sh'))) {
    const id = file.replace(/\.sh$/, '');
    assert.ok(api.operations[id], `${file} names no known operation`);
  }
});

test('every curl example is one curl command against the default base URL', () => {
  for (const id of Object.keys(api.operations)) {
    const text = readFileSync(join(ROOT, curlPath(id)), 'utf8').trim();
    assert.match(text, /^curl -sS /, `${id} must start with curl -sS`);
    assert.ok(text.includes('${VULNFEED_URL:-http://127.0.0.1:8080}'), `${id} must use VULNFEED_URL`);
    assert.ok(!text.includes('\n'), `${id} must be one line`);
  }
});

test('every operation is documented on its routes page', () => {
  for (const tag of api.tags) {
    const page = readFileSync(join(ROOT, 'src', 'content', 'docs', 'server', 'routes', `${tag.name}.mdx`), 'utf8');
    for (const id of tag.operations) {
      const heading = new RegExp(`^## ${id}\\n(\\n)+<Operation id="${id}"`, 'm');
      assert.match(page, heading, `${tag.name}.mdx: no "## ${id}" followed by <Operation>`);
      assert.ok(page.includes(`<CurlExample op="${id}" />`), `${tag.name}.mdx: no CurlExample for ${id}`);
    }
  }
});

test('LANGS lists the five SDK languages in tab order', () => {
  assert.deepEqual(
    LANGS.map((l) => l.id),
    ['typescript-fetch', 'typescript-angular', 'go', 'java', 'python'],
  );
  assert.deepEqual(LANGS.map((l) => l.ext), ['ts', 'ts', 'go', 'java', 'py']);
});

test('snippetPath and curlPath', () => {
  assert.equal(snippetPath('java', 'getCve'), 'examples/sdk/java/GetCve.java');
  assert.equal(snippetPath('go', 'getCve'), 'examples/sdk/go/getCve.go');
  assert.equal(snippetPath('typescript-fetch', 'getCve'), 'examples/sdk/typescript-fetch/getCve.ts');
  assert.equal(curlPath('getCve'), 'examples/curl/getCve.sh');
  assert.throws(() => snippetPath('cobol', 'getCve'), /unknown language/);
});

test('snippetPath is the inverse of the snippet file name', () => {
  assert.equal(snippetPath('java', 'listSources'), 'examples/sdk/java/ListSources.java');
  assert.equal(setupPath('java'), 'examples/setup/java/Client.java');
  assert.equal(setupPath('typescript-angular'), 'examples/setup/typescript-angular/app.config.ts');
  assert.equal(setupPath('go'), 'examples/setup/go/client.go');
});

const EXCLUDED = sdk.excludedOperations;

test('the SDKs leave out the operations the SDK config excludes, and nothing else', () => {
  assert.ok(EXCLUDED.length > 0);
  for (const id of EXCLUDED) assert.ok(api.operations[id], `${id} is excluded but is no known operation`);
  assert.deepEqual(sdkOperations('meta'), api.tags.find((t) => t.name === 'meta').operations.filter((id) => !EXCLUDED.includes(id)));
  assert.deepEqual(sdkOperations('cve'), api.tags.find((t) => t.name === 'cve').operations);
});

test('14 operations have an SDK method', () => {
  const all = api.tags.flatMap((t) => sdkOperations(t.name));
  assert.equal(all.length, 14);
  assert.equal(new Set(all).size, 14);
  assert.equal(all.length, Object.keys(api.operations).length - EXCLUDED.length);
});

test('snippets exist for every operation on a written SDK page', () => {
  const dir = join(ROOT, 'src', 'content', 'docs', 'sdk', 'operations');
  const pages = existsSync(dir) ? readdirSync(dir).filter((f) => f.endsWith('.mdx')) : [];
  assert.ok(pages.length > 0, 'no SDK operations page is written yet');
  for (const file of pages) {
    const tag = file.replace(/\.mdx$/, '');
    const page = readFileSync(join(dir, file), 'utf8');
    for (const id of sdkOperations(tag)) {
      const heading = new RegExp(`^## ${id}\\n(\\n)+<Operation id="${id}" link="route" />\\n(\\n)+<SdkExample op="${id}" />`, 'm');
      assert.match(page, heading, `${file}: no "## ${id}" with <Operation link="route"> then <SdkExample>`);
      for (const lang of LANGS) {
        assert.ok(existsSync(join(ROOT, snippetPath(lang.id, id))), `missing ${snippetPath(lang.id, id)}`);
      }
    }
    for (const id of EXCLUDED) {
      assert.ok(!page.includes(`<SdkExample op="${id}" />`), `${file}: ${id} is not in the SDKs`);
    }
  }
});

test('every operation is on its SDK page with all five languages', () => {
  const dir = join(ROOT, 'src', 'content', 'docs', 'sdk', 'operations');
  const all = [];
  for (const tag of api.tags) {
    const file = join(dir, `${tag.name}.mdx`);
    assert.ok(existsSync(file), `missing sdk/operations/${tag.name}.mdx`);
    const page = readFileSync(file, 'utf8');
    for (const id of sdkOperations(tag.name)) {
      all.push(id);
      const heading = new RegExp(`^## ${id}\\n(\\n)+<Operation id="${id}" link="route" />\\n(\\n)+<SdkExample op="${id}" />`, 'm');
      assert.match(page, heading, `${tag.name}.mdx: no "## ${id}" with <Operation link="route"> then <SdkExample>`);
      for (const lang of LANGS) assert.ok(existsSync(join(ROOT, snippetPath(lang.id, id))), `missing ${snippetPath(lang.id, id)}`);
    }
    for (const id of EXCLUDED) assert.ok(!page.includes(`<SdkExample op="${id}" />`), `${tag.name}.mdx: ${id} is not in the SDKs`);
  }
  assert.equal(all.length, Object.keys(api.operations).length - EXCLUDED.length);
  let files = 0;
  for (const lang of LANGS) files += readdirSync(join(ROOT, 'examples', 'sdk', lang.id)).length;
  assert.equal(files, all.length * LANGS.length);
  assert.equal(files, 70);
});

test('routes link to the SDK', () => {
  for (const tag of api.tags) {
    const page = readFileSync(join(ROOT, 'src', 'content', 'docs', 'server', 'routes', `${tag.name}.mdx`), 'utf8');
    for (const id of tag.operations) {
      const linked = page.includes(`<Operation id="${id}" link="sdk" />`);
      assert.equal(linked, !EXCLUDED.includes(id), `${tag.name}.mdx: ${id} ${EXCLUDED.includes(id) ? 'is not in the SDKs, so must not link to them' : 'must carry link="sdk"'}`);
    }
  }
});

test('no snippet for an unknown operation', () => {
  for (const lang of LANGS) {
    const dir = join(ROOT, 'examples', 'sdk', lang.id);
    assert.ok(existsSync(dir), `no examples/sdk/${lang.id}`);
    for (const file of readdirSync(dir)) {
      const stem = file.slice(0, -`.${lang.ext}`.length);
      assert.ok(file.endsWith(`.${lang.ext}`), `${lang.id}/${file}: wrong extension`);
      if (lang.id === 'java') assert.match(stem, /^[A-Z]/, `${lang.id}/${file}: a Java file is PascalCase`);
      const id = lang.id === 'java' ? stem[0].toLowerCase() + stem.slice(1) : stem;
      assert.ok(api.operations[id], `${lang.id}/${file} names no known operation`);
      assert.ok(!EXCLUDED.includes(id), `${lang.id}/${file}: ${id} is not in the SDKs`);
    }
  }
});

// The 66-column rule below breaks long lines, and each break costs a line, so some languages get a higher cap than the
// default of 18:
// - Go needs a package clause, an import block and func main before the call, and its early-return error block and
//   guarded print of a first item add more. The URL default, a ctx local and a wrapped call add a few: 29.
// - Java builds ApiClient one setter per line, and a null-safe first item takes a local, so a list call needs 22.
// - Angular wraps the pipe, map and join one per line, so a list call needs 20.
const MAX_LINES = { go: 29, java: 22, 'typescript-angular': 20 };
const MAX_COLUMNS = 66;

test('every snippet is short and opens with a one-line comment', () => {
  const comment = { go: '//', java: '//', python: '#', 'typescript-fetch': '//', 'typescript-angular': '//' };
  for (const lang of LANGS) {
    const dir = join(ROOT, 'examples', 'sdk', lang.id);
    for (const file of readdirSync(dir)) {
      const lines = readFileSync(join(dir, file), 'utf8').trimEnd().split('\n');
      const max = MAX_LINES[lang.id] ?? 18;
      assert.ok(lines.length >= 5 && lines.length <= max, `${lang.id}/${file}: ${lines.length} lines, want 5 to ${max}`);
      assert.ok(lines[0].startsWith(`${comment[lang.id]} `), `${lang.id}/${file}: first line is not a comment`);
      assert.ok(!lines[1].startsWith(comment[lang.id]), `${lang.id}/${file}: comment spans more than one line`);
    }
  }
});

test('every snippet, setup and pattern line fits in 66 columns', () => {
  const dirs = [];
  for (const kind of ['sdk', 'setup']) for (const lang of LANGS) dirs.push(join(ROOT, 'examples', kind, lang.id));
  dirs.push(join(ROOT, 'examples', 'patterns'));
  for (const dir of dirs) {
    for (const path of walk(dir)) {
      readFileSync(path, 'utf8')
        .split('\n')
        .forEach((line, i) => {
          // A tab counts as 2 columns, the width Expressive Code shows.
          const width = line.replaceAll('\t', '  ').length;
          assert.ok(width <= MAX_COLUMNS, `${path.slice(ROOT.length + 1)}:${i + 1} is ${width} columns, want at most ${MAX_COLUMNS}`);
        });
    }
  }
});

test('every setup file exists', () => {
  for (const lang of LANGS) {
    assert.ok(existsSync(join(ROOT, setupPath(lang.id))), `missing ${setupPath(lang.id)}`);
  }
});

/** Every file under `dir`, as absolute paths. */
function walk(dir) {
  return readdirSync(dir, { withFileTypes: true }).flatMap((e) => (e.isDirectory() ? walk(join(dir, e.name)) : [join(dir, e.name)]));
}

test('every pattern file is shown on its page', () => {
  const root = join(ROOT, 'examples', 'patterns');
  const names = readdirSync(root).sort();
  assert.deepEqual(names, ['cli', 'service', 'ui-component']);
  for (const name of names) {
    const page = join(ROOT, 'src', 'content', 'docs', 'sdk', 'patterns', `${name}.mdx`);
    assert.ok(existsSync(page), `missing sdk/patterns/${name}.mdx`);
    const text = readFileSync(page, 'utf8');
    for (const file of walk(join(root, name))) {
      const path = `examples/patterns/${file.slice(root.length + 1)}`;
      assert.ok(text.includes(`${path}?raw'`), `${name}.mdx: no raw import of ${path}`);
    }
  }
});
