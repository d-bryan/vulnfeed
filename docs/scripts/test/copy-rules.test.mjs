// The design system's character rules for long-form copy: no em dash, no en dash, no `%` and no
// emoji in prose. Code (fenced and inline), frontmatter and link URLs are not prose, so they are
// skipped. Reference pages are synced from the source repos and are not checked here.
import test from 'node:test';
import assert from 'node:assert/strict';
import { readdir, readFile, stat } from 'node:fs/promises';
import { dirname, join, relative, sep } from 'node:path';
import { fileURLToPath } from 'node:url';
import { copyViolations } from '../lib/copy-rules.mjs';

const ROOT = join(dirname(fileURLToPath(import.meta.url)), '..', '..');
const DOCS = join(ROOT, 'src', 'content', 'docs');
const TARGETS = ['index.mdx', 'system', 'getting-started', 'server', 'sdk'];

async function exists(path) {
  try {
    return await stat(path);
  } catch {
    return null;
  }
}

async function walk(dir) {
  const out = [];
  for (const entry of await readdir(dir, { withFileTypes: true })) {
    const path = join(dir, entry.name);
    if (entry.isDirectory()) out.push(...(await walk(path)));
    else if (/\.mdx?$/.test(entry.name)) out.push(path);
  }
  return out;
}

async function copyFiles() {
  const files = [];
  for (const target of TARGETS) {
    const path = join(DOCS, target);
    const info = await exists(path);
    if (!info) continue;
    files.push(...(info.isDirectory() ? await walk(path) : [path]));
  }
  return files;
}

test('flags each forbidden character in prose and nothing inside code', () => {
  const text = [
    '---',
    'slug: other-keys — are skipped',
    '---',
    'An em dash — here.',
    'An en dash – here.',
    'A percent sign: 50%.',
    'An emoji \u{1F680} here.',
    'Inline `code — – % \u{1F680}` is skipped.',
    'A [link](https://example.com/a%20b) keeps its text but not its URL.',
    '```sh',
    'echo "— – % \u{1F680}"',
    '```',
    '~~~',
    '50% — inside a tilde fence',
    '~~~',
  ].join('\n');
  assert.deepEqual(copyViolations(text), [
    { line: 4, char: '—' },
    { line: 5, char: '–' },
    { line: 6, char: '%' },
    { line: 7, char: '\u{1F680}' },
  ]);
});

test('a fence closes only on a matching marker at least as long', () => {
  const text = ['````md', '```', '50%', '```', '````', 'after 1%'].join('\n');
  assert.deepEqual(copyViolations(text), [{ line: 6, char: '%' }]);
});

test('frontmatter title and description are copy; other keys are not', () => {
  const text = [
    '---',
    'title: "A title — with a dash"',
    "description: '50% of a description'",
    'slug: a–b',
    'sidebar:',
    '  label: 100%',
    '---',
    'Clean prose.',
  ].join('\n');
  assert.deepEqual(copyViolations(text), [
    { line: 2, char: '—' },
    { line: 3, char: '%' },
  ]);
});

test('site copy follows the character rules', async () => {
  const files = await copyFiles();
  assert.ok(files.length > 0, 'no copy files found: the check would pass vacuously');
  const problems = [];
  for (const file of files) {
    const rel = relative(ROOT, file).split(sep).join('/');
    for (const { line, char } of copyViolations(await readFile(file, 'utf8'))) {
      problems.push(`${rel}:${line}: ${char}`);
    }
  }
  assert.deepEqual(problems, [], `copy-rule violations:\n${problems.join('\n')}`);
});
