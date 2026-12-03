import test from 'node:test';
import assert from 'node:assert/strict';
import { existsSync, readFileSync, readdirSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { api } from '../../src/lib/api.mjs';
import { LANGS, curlPath, snippetPath } from '../../src/lib/examples.mjs';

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
