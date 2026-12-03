import test from 'node:test';
import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';
import { fileURLToPath } from 'node:url';
import { buildSdkMeta } from '../lib/sdk-meta.mjs';

const EXPECTED = [
  { id: 'typescript-fetch', label: 'TypeScript', package: '@d-bryan/vulnfeed-sdk-fetch', version: '0.1.0', import: '@d-bryan/vulnfeed-sdk-fetch' },
  { id: 'typescript-angular', label: 'Angular', package: '@d-bryan/vulnfeed-sdk-angular', version: '0.1.0', import: '@d-bryan/vulnfeed-sdk-angular' },
  { id: 'go', label: 'Go', package: 'github.com/d-bryan/vulnfeed-sdk/sdks/go', version: null, import: 'github.com/d-bryan/vulnfeed-sdk/sdks/go' },
  { id: 'java', label: 'Java', package: 'io.github.dbryan:vulnfeed-sdk', version: '0.1.0', import: 'io.github.dbryan.vulnfeed' },
  { id: 'python', label: 'Python', package: 'vulnfeed_sdk', version: '0.1.0', import: 'vulnfeed_sdk' },
];

const POM = `<?xml version="1.0"?>
<project xmlns="http://maven.apache.org/POM/4.0.0">
  <modelVersion>4.0.0</modelVersion>
  <parent>
    <groupId>org.example.parent</groupId>
    <artifactId>parent-pom</artifactId>
    <version>9</version>
  </parent>
  <!-- <version>8</version> -->
  <groupId>io.github.dbryan</groupId>
  <artifactId>vulnfeed-sdk</artifactId>
  <packaging>jar</packaging>
  <version>0.1.0</version>
  <build>
    <plugins>
      <plugin><groupId>org.apache.maven.plugins</groupId><artifactId>maven-jar-plugin</artifactId><version>3.3.0</version></plugin>
    </plugins>
  </build>
  <dependencies>
    <dependency><groupId>com.example</groupId><artifactId>dep</artifactId><version>1.2.3</version></dependency>
  </dependencies>
</project>
`;

const PYPROJECT = `[build-system]
name = "not-this"
version = "9.9.9"

[project]
name = "vulnfeed_sdk"
version = "0.1.0"
description = "vulnfeed"

[project.urls]
name = "not-this-either"
`;

const FILES = {
  'sdks/typescript-fetch/package.json': JSON.stringify({ name: '@d-bryan/vulnfeed-sdk-fetch', version: '0.1.0' }),
  'sdks/typescript-angular/package.json': JSON.stringify({ name: '@d-bryan/vulnfeed-sdk-angular', version: '0.1.0' }),
  'sdks/go/go.mod': 'module github.com/d-bryan/vulnfeed-sdk/sdks/go\n\ngo 1.22\n',
  'sdks/java/pom.xml': POM,
  'sdks/python/pyproject.toml': PYPROJECT,
  'config/sdk-common.yaml': 'normalizer:\n  KEEP_ONLY_FIRST_TAG_IN_OPERATION: true\nexcludeOperations: [ready, health]\n',
};

const JAVA = 'sdks/java/src/main/java';
const PATHS = [`${JAVA}/io/github/dbryan/vulnfeed/ApiClient.java`, `${JAVA}/io/github/dbryan/vulnfeed/api/CveApi.java`];

const build = (files = FILES, paths = PATHS) =>
  buildSdkMeta((path) => {
    if (!(path in files)) throw new Error(`no fixture for ${path}`);
    return files[path];
  }, paths);

test('reads each package', () => {
  assert.deepEqual(build().sdks, EXPECTED);
});

test('excludedOperations comes from the SDK config, sorted', () => {
  assert.deepEqual(build().excludedOperations, ['health', 'ready']);
  assert.deepEqual(build({ ...FILES, 'config/sdk-common.yaml': 'excludeOperations: []\n' }).excludedOperations, []);
});

test('a missing excludeOperations list names the file', () => {
  const bad = { ...FILES, 'config/sdk-common.yaml': 'other: 1\n' };
  assert.throws(() => build(bad), /config\/sdk-common\.yaml: no excludeOperations list/);
});

test('a malformed excludeOperations names the file', () => {
  const bad = { ...FILES, 'config/sdk-common.yaml': 'excludeOperations: health\n' };
  assert.throws(() => build(bad), /config\/sdk-common\.yaml: excludeOperations must be a list/);
});

test('the committed sdk.json matches the real SDKs', async () => {
  const text = await readFile(fileURLToPath(new URL('../../src/data/sdk.json', import.meta.url)), 'utf8');
  const data = JSON.parse(text);
  assert.deepEqual(data.sdks, EXPECTED);
  assert.deepEqual(data.excludedOperations, ['health', 'ready']);
});

test('a package.json without a version names the file', () => {
  const files = { ...FILES, 'sdks/typescript-fetch/package.json': JSON.stringify({ name: 'x' }) };
  assert.throws(() => build(files), /sdks\/typescript-fetch\/package\.json: no version/);
});

test('a pom without project-level coordinates names the file', () => {
  const pom = '<project><parent><groupId>g</groupId><artifactId>a</artifactId><version>1</version></parent></project>';
  assert.throws(() => build({ ...FILES, 'sdks/java/pom.xml': pom }), /sdks\/java\/pom\.xml: no project-level groupId/);
});

test('a go.mod without a module line names the file', () => {
  assert.throws(() => build({ ...FILES, 'sdks/go/go.mod': 'go 1.22\n' }), /sdks\/go\/go\.mod: no module line/);
});

test('a pyproject without a [project] name names the file', () => {
  const toml = '[tool.x]\nname = "nope"\n';
  assert.throws(() => build({ ...FILES, 'sdks/python/pyproject.toml': toml }), /sdks\/python\/pyproject\.toml: no \[project\] name/);
});

test('exactly one ApiClient.java is required for the Java import', () => {
  assert.throws(() => build(FILES, [`${JAVA}/x/Other.java`]), /no ApiClient\.java under sdks\/java\/src\/main\/java/);
  const twice = [...PATHS, `${JAVA}/y/ApiClient.java`];
  assert.throws(() => build(FILES, twice), /more than one ApiClient\.java/);
});
