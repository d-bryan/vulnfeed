import test from 'node:test';
import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';
import { fileURLToPath } from 'node:url';
import { buildSdkMeta } from '../lib/sdk-meta.mjs';

const EXPECTED = [
  { id: 'typescript-fetch', label: 'TypeScript', package: '@d-bryan/vulnfeed-sdk-fetch', version: '0.1.4', import: '@d-bryan/vulnfeed-sdk-fetch' },
  { id: 'typescript-angular', label: 'Angular', package: '@d-bryan/vulnfeed-sdk-angular', version: '0.1.4', import: '@d-bryan/vulnfeed-sdk-angular' },
  { id: 'go', label: 'Go', package: 'github.com/d-bryan/vulnfeed/sdk/go', version: null, import: 'github.com/d-bryan/vulnfeed/sdk/go' },
  { id: 'java', label: 'Java', package: 'io.github.dbryan:vulnfeed-sdk', version: '0.1.4', import: 'io.github.dbryan.vulnfeed' },
  { id: 'python', label: 'Python', package: 'vulnfeed_sdk', version: '0.1.4', import: 'vulnfeed_sdk' },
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
  <version>0.1.4</version>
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
version = "0.1.4"
description = "vulnfeed"

[project.urls]
name = "not-this-either"
`;

const FILES = {
  'typescript-fetch/package.json': JSON.stringify({ name: '@d-bryan/vulnfeed-sdk-fetch', version: '0.1.4' }),
  'typescript-angular/package.json': JSON.stringify({ name: '@d-bryan/vulnfeed-sdk-angular', version: '0.1.4' }),
  'go/go.mod': 'module github.com/d-bryan/vulnfeed/sdk/go\n\ngo 1.22\n',
  'java/pom.xml': POM,
  'python/pyproject.toml': PYPROJECT,
  'codegen/config/sdk-common.yaml': 'normalizer:\n  KEEP_ONLY_FIRST_TAG_IN_OPERATION: true\nexcludeOperations: [ready, health]\n',
  'spec/derived/openapi-3.0.yaml': 'openapi: 3.0.3\ninfo:\n  title: vulnfeed\n  version: 0.1.1\npaths: {}\n',
};

const JAVA = 'java/src/main/java';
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
  assert.deepEqual(build({ ...FILES, 'codegen/config/sdk-common.yaml': 'excludeOperations: []\n' }).excludedOperations, []);
});

test('apiVersion is the info.version of the spec the SDKs were generated from', () => {
  assert.equal(build().apiVersion, '0.1.1');
  const spec = 'openapi: 3.0.3\ninfo:\n  version: 2.0.0\npaths: {}\n';
  assert.equal(build({ ...FILES, 'spec/derived/openapi-3.0.yaml': spec }).apiVersion, '2.0.0');
});

test('a spec without info.version names the file', () => {
  const bad = { ...FILES, 'spec/derived/openapi-3.0.yaml': 'openapi: 3.0.3\ninfo:\n  title: x\npaths: {}\n' };
  assert.throws(() => build(bad), /spec\/derived\/openapi-3\.0\.yaml: no info\.version/);
});

test('a missing excludeOperations list names the file', () => {
  const bad = { ...FILES, 'codegen/config/sdk-common.yaml': 'other: 1\n' };
  assert.throws(() => build(bad), /config\/sdk-common\.yaml: no excludeOperations list/);
});

test('a malformed excludeOperations names the file', () => {
  const bad = { ...FILES, 'codegen/config/sdk-common.yaml': 'excludeOperations: health\n' };
  assert.throws(() => build(bad), /config\/sdk-common\.yaml: excludeOperations must be a list/);
});

// The real file is generated from the checkout at build time, so it moves with every SDK and server release (DEV-56):
// these checks hold its shape, not a release's version numbers. The fixtures above hold the exact values.
test('the generated sdk.json lists the five SDKs and the excluded operations', async () => {
  const text = await readFile(fileURLToPath(new URL('../../src/data/sdk.json', import.meta.url)), 'utf8');
  const data = JSON.parse(text);
  const stable = ({ version, ...rest }) => rest;
  assert.deepEqual(data.sdks.map(stable), EXPECTED.map(stable));
  for (const sdk of data.sdks) {
    if (sdk.id === 'go') assert.equal(sdk.version, null, 'the Go SDK is versioned by tag, not by a file');
    else assert.match(sdk.version, /^\d+\.\d+\.\d+/, sdk.id);
  }
  assert.ok(data.excludedOperations.every((id) => typeof id === 'string'));
  assert.deepEqual(data.excludedOperations, [...data.excludedOperations].sort());
  assert.match(data.apiVersion, /^\d+\.\d+\.\d+/);
});

test('a package.json without a version names the file', () => {
  const files = { ...FILES, 'typescript-fetch/package.json': JSON.stringify({ name: 'x' }) };
  assert.throws(() => build(files), /typescript-fetch\/package\.json: no version/);
});

test('a pom without project-level coordinates names the file', () => {
  const pom = '<project><parent><groupId>g</groupId><artifactId>a</artifactId><version>1</version></parent></project>';
  assert.throws(() => build({ ...FILES, 'java/pom.xml': pom }), /java\/pom\.xml: no project-level groupId/);
});

test('a go.mod without a module line names the file', () => {
  assert.throws(() => build({ ...FILES, 'go/go.mod': 'go 1.22\n' }), /go\/go\.mod: no module line/);
});

test('a pyproject without a [project] name names the file', () => {
  const toml = '[tool.x]\nname = "nope"\n';
  assert.throws(() => build({ ...FILES, 'python/pyproject.toml': toml }), /python\/pyproject\.toml: no \[project\] name/);
});

test('exactly one ApiClient.java is required for the Java import', () => {
  assert.throws(() => build(FILES, [`${JAVA}/x/Other.java`]), /no ApiClient\.java under java\/src\/main\/java/);
  const twice = [...PATHS, `${JAVA}/y/ApiClient.java`];
  assert.throws(() => build(FILES, twice), /more than one ApiClient\.java/);
});
