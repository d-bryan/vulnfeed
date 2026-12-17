// Checks the code wells in the built site (`make build` first): what a reader sees depends on the Shiki
// grammars and on Expressive Code's own colour handling, not only on the theme in ec.config.mjs.
import test from 'node:test';
import assert from 'node:assert/strict';
import { readdir, readFile } from 'node:fs/promises';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { readTokens } from '../../src/lib/tokens.mjs';

const DIST = join(dirname(fileURLToPath(import.meta.url)), '..', '..', 'dist');
const tokens = readTokens('dark');
const SYNTAX = ['code-ink', 'code-kw', 'code-fn', 'code-string', 'code-value', 'code-mute'];
const tokenOf = Object.fromEntries(SYNTAX.map((name) => [tokens[name].toLowerCase(), name]));

const paths = await readdir(DIST, { recursive: true });
const read = async (ext) =>
  Promise.all(paths.filter((p) => p.endsWith(ext)).map((p) => readFile(join(DIST, p), 'utf8')));
const html = await read('.html');
const css = (await read('.css')).join('\n');
const js = await read('.js');

const ENTITIES = { lt: '<', gt: '>', amp: '&', quot: '"', apos: "'" };
const decode = (text) =>
  text.replace(/&(?:#x([0-9a-f]+)|#(\d+)|(\w+));/gi, (all, hex, dec, name) =>
    hex ? String.fromCodePoint(parseInt(hex, 16)) : dec ? String.fromCodePoint(Number(dec)) : (ENTITIES[name] ?? all),
  );

/** Every highlighted line on the site: its language, its text and the token (or raw colour) of each character. */
const lines = [];
for (const page of html) {
  for (const [, lang, body] of page.matchAll(/<pre\b[^>]*\bdata-language="?([\w-]+)"?[^>]*>([\s\S]*?)<\/pre>/g)) {
    for (const line of body.split('<div class="ec-line"').slice(1)) {
      let text = '';
      const colours = [];
      for (const [, colour, raw] of line.matchAll(/<span style="--0:(#[0-9a-f]{3,8})[^"]*">([^<]*)<\/span>/gi)) {
        const part = decode(raw);
        text += part;
        for (let i = 0; i < part.length; i++) colours.push(tokenOf[colour.toLowerCase()] ?? colour);
      }
      lines.push({ lang, text, colours });
    }
  }
}

/**
 * The colours of `word` in every `lang` line that contains `code`. `word` is looked up inside `code`. Spaces are
 * skipped: they carry a colour in the HTML, but nobody sees it.
 */
function coloursOf(lang, code, word) {
  const found = new Set();
  for (const line of lines) {
    const at = line.lang === lang ? line.text.indexOf(code) : -1;
    if (at === -1) continue;
    const start = at + code.indexOf(word);
    for (let i = start; i < start + word.length; i++) if (line.text[i].trim()) found.add(line.colours[i]);
  }
  return [...found];
}

test('the site has highlighted lines in every snippet language', () => {
  const langs = new Set(lines.map((l) => l.lang));
  for (const lang of ['ts', 'tsx', 'go', 'java', 'python', 'sh']) assert.ok(langs.has(lang), `no ${lang} lines`);
});

test('every code colour on the site is a syntax token, unaltered', () => {
  const others = new Set(lines.flatMap((l) => l.colours).filter((c) => !SYNTAX.includes(c)));
  assert.deepEqual([...others], []);
});

test('code wells, title bars and terminals sit on code-bg', () => {
  // Expressive Code paints file and terminal frames from their own variables, so codeBg alone is not enough.
  for (const name of ['codeBg', 'frm-edBg', 'frm-edTabBarBg', 'frm-trmBg', 'frm-trmTtbBg']) {
    const declared = css.matchAll(new RegExp(`--ec-${name}:\\s*([^;}]+)`, 'g'));
    const backgrounds = new Set([...declared].map((m) => m[1].toLowerCase()));
    assert.deepEqual([...backgrounds], [tokens['code-bg']], name);
  }
});

test('the terminal pips are code-kw, code-fn and code-string', () => {
  const rule = css.match(/\.frame\.is-terminal \.header::before\s*\{[^}]*radial-gradient[^}]*\}/)?.[0] ?? '';
  const pips = [...rule.matchAll(/circle at [^,]+,\s*(#[0-9a-f]+)/gi)].map((m) => tokenOf[m[1].toLowerCase()] ?? m[1]);
  assert.deepEqual(pips, ['code-kw', 'code-fn', 'code-string']);
});

// [language, code as it appears in a snippet, { token: words in that code }]
const CASES = [
  ['ts', "import { createServer } from 'node:http';", { 'code-kw': ['import', 'from'], 'code-ink': ['{ createServer }', ';'], 'code-string': ["'node:http'"] }],
  ['ts', 'const basePath =', { 'code-kw': ['const'], 'code-ink': ['basePath', '='] }],
  ['ts', 'const api = new CveApi(', { 'code-kw': ['const', 'new'], 'code-fn': ['CveApi'], 'code-ink': ['api'] }],
  ['ts', 'const cve = await api.getCve({ cveId: id }', { 'code-kw': ['await'], 'code-fn': ['getCve', 'cveId'], 'code-ink': ['cve', 'api.', ': id'] }],
  ['ts', 'res.writeHead(status', { 'code-fn': ['writeHead'], 'code-ink': ['res.', '(status'] }],
  ['ts', "console.error('getCve:'", { 'code-fn': ['error'], 'code-ink': ['console.'] }],
  ['ts', 'cve: cve.cveId,', { 'code-fn': ['cve'], 'code-ink': [': cve.cveId,'] }],
  ['ts', '`${id} not found`', { 'code-string': ['not found'], 'code-ink': ['${id}'] }],
  ['tsx', '<p role="alert">', { 'code-fn': ['p'], 'code-ink': ['<', 'role=', '>'], 'code-string': ['"alert"'] }],
  ['go', 'func page(', { 'code-kw': ['func'], 'code-fn': ['page'] }],
  ['go', 'const defaultURL = ', { 'code-kw': ['const'], 'code-ink': ['defaultURL'] }],
  ['go', 'cpe, cursor string,', { 'code-kw': ['string'], 'code-ink': ['cpe, cursor'] }],
  ['go', 'req := api.ListCvesByCpe(ctx).Cpe(cpe)', { 'code-fn': ['ListCvesByCpe', 'Cpe'], 'code-ink': ['req := api.', '(ctx)', '(cpe)'] }],
  ['go', 'return p, err', { 'code-kw': ['return'], 'code-ink': ['p, err'] }],
  ['java', 'import io.github.dbryan.vulnfeed.ApiClient;', { 'code-kw': ['import'], 'code-ink': ['io.github.dbryan.vulnfeed.ApiClient;'] }],
  ['java', 'public static void main(String[] args) throws Exception', { 'code-kw': ['public static void', 'throws'], 'code-fn': ['main'], 'code-ink': ['(String[] args)', 'Exception'] }],
  ['java', 'var items = page.getItems();', { 'code-kw': ['var'], 'code-fn': ['getItems'], 'code-ink': ['items', 'page.'] }],
  ['java', 'items.isEmpty() ? null', { 'code-fn': ['isEmpty'], 'code-ink': ['?'], 'code-value': ['null'] }],
  ['python', 'import vulnfeed_sdk as vf', { 'code-kw': ['import', 'as'], 'code-ink': ['vulnfeed_sdk', ' vf'] }],
  ['python', 'page = api.list_cpe_vendor_products(limit=5)', { 'code-fn': ['list_cpe_vendor_products'], 'code-value': ['5'], 'code-ink': ['page = api.', '(limit='] }],
  ['python', 'f"{first.vendor} {first.product}"', { 'code-string': ['f"', '"'], 'code-ink': ['{first.vendor}', '{first.product}'] }],
  ['sh', 'podman compose -f compose.published.yaml up -d', { 'code-fn': ['podman'], 'code-value': ['-f'], 'code-ink': ['compose', 'compose.published.yaml up'] }],
  ['sh', '"${VULNFEED_URL:-http://127.0.0.1:8080}/v1/cpes', { 'code-ink': ['${VULNFEED_URL:-http://127.0.0.1:8080}'], 'code-string': ['"', '/v1/cpes'] }],
];

for (const [lang, code, expected] of CASES) {
  test(`${lang}: ${code}`, () => {
    for (const [token, words] of Object.entries(expected)) {
      for (const phrase of words) {
        assert.ok(code.includes(phrase), `the case has no "${phrase}"`);
        assert.deepEqual(coloursOf(lang, code, phrase), [token], `"${phrase}"`);
      }
    }
  });
}

test('diagrams use the code well, with no shade Mermaid derived itself', () => {
  // The one script with our values is astro-mermaid's page script: `primaryBorderColor` set to code-mute.
  const ours = js.filter((text) => new RegExp(`primaryBorderColor:["'\`]${tokens['code-mute']}`, 'i').test(text));
  assert.equal(ours.length, 1, 'scripts with the site’s Mermaid theme');
  const value = (name) => ours[0].match(new RegExp(`\\b${name}:["'\`](#[0-9a-f]{6})["'\`]`, 'i'))?.[1].toLowerCase();
  for (const name of ['background', 'clusterBkg', 'edgeLabelBackground', 'rowOdd', 'rowEven']) {
    assert.equal(value(name), tokens['code-bg'], name);
  }
  for (const name of ['primaryColor', 'secondaryColor', 'tertiaryColor', 'noteBkgColor']) {
    assert.equal(value(name), tokens['code-tab-active'], name);
  }
  for (const name of ['primaryTextColor', 'textColor', 'titleColor', 'noteTextColor']) {
    assert.equal(value(name), tokens['code-ink'], name);
  }
});

test('the diagram well is painted with code-bg', () => {
  const rules = [...css.matchAll(/([^{}]*pre\.mermaid[^{}]*)\{([^{}]*)\}/g)].map((m) => m[2]);
  assert.ok(rules.some((body) => /background(-color)?:\s*var\(--code-bg\)/.test(body)), 'no pre.mermaid rule sets code-bg');
  for (const body of rules) assert.doesNotMatch(body, /--surface-deep/);
});
