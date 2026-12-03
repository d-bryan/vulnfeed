import test from 'node:test';
import assert from 'node:assert/strict';
import { existsSync, readFileSync, readdirSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { api } from '../../src/lib/api.mjs';
import { LANGS, SDK_EXCLUDED, curlPath, sdkOperations, setupPath, snippetPath } from '../../src/lib/examples.mjs';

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

test('the SDKs leave out the probe routes and nothing else', () => {
  assert.deepEqual(SDK_EXCLUDED, ['health', 'ready']);
  assert.deepEqual(sdkOperations('meta'), ['listSources']);
  assert.deepEqual(sdkOperations('cve'), api.tags.find((t) => t.name === 'cve').operations);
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
    for (const id of SDK_EXCLUDED) {
      assert.ok(!page.includes(`<SdkExample op="${id}" />`), `${file}: ${id} is not in the SDKs`);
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
      const id = lang.id === 'java' ? stem[0].toLowerCase() + stem.slice(1) : stem;
      assert.ok(api.operations[id], `${lang.id}/${file} names no known operation`);
      assert.ok(!SDK_EXCLUDED.includes(id), `${lang.id}/${file}: ${id} is not in the SDKs`);
    }
  }
});

// Go cannot do it in 15: package, a five-line import block and func main take 11 lines before the call.
const MAX_LINES = { go: 22 };

test('every snippet is short and opens with a one-line comment', () => {
  const comment = { go: '//', java: '//', python: '#', 'typescript-fetch': '//', 'typescript-angular': '//' };
  for (const lang of LANGS) {
    const dir = join(ROOT, 'examples', 'sdk', lang.id);
    for (const file of readdirSync(dir)) {
      const lines = readFileSync(join(dir, file), 'utf8').trimEnd().split('\n');
      const max = MAX_LINES[lang.id] ?? 15;
      assert.ok(lines.length >= 5 && lines.length <= max, `${lang.id}/${file}: ${lines.length} lines, want 5 to ${max}`);
      assert.ok(lines[0].startsWith(`${comment[lang.id]} `), `${lang.id}/${file}: first line is not a comment`);
      assert.ok(!lines[1].startsWith(comment[lang.id]), `${lang.id}/${file}: comment spans more than one line`);
    }
  }
});

test('every setup file exists', () => {
  for (const lang of LANGS) {
    assert.ok(existsSync(join(ROOT, setupPath(lang.id))), `missing ${setupPath(lang.id)}`);
  }
});
