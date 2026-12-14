import { parse } from 'yaml';

const METHODS = ['get', 'put', 'post', 'delete', 'options', 'head', 'patch', 'trace'];

const byCodePoint = (a, b) => (a < b ? -1 : a > b ? 1 : 0);
const sorted = (list) => [...list].sort(byCodePoint);
const refName = (ref) => ref.slice(ref.lastIndexOf('/') + 1);

/**
 * Describe a schema as `{ type, ref, nullable }`.
 * `$ref` gives its last path segment; `type: [T, "null"]` gives T, nullable; arrays render `T[]`;
 * `format` is appended as `T<format>`; a bare `additionalProperties` schema renders `map<string, T>`.
 */
export function typeOf(schema) {
  if (!schema || typeof schema !== 'object') return { type: 'any', ref: null, nullable: false };
  if (schema.$ref) {
    const name = refName(schema.$ref);
    return { type: name, ref: name, nullable: false };
  }
  for (const keyword of ['allOf', 'oneOf', 'anyOf']) {
    if (schema[keyword]) throw new Error(`unsupported schema keyword ${keyword}`);
  }
  const kinds = [].concat(schema.type ?? []);
  const nullable = kinds.includes('null');
  const kind = kinds.find((k) => k !== 'null');

  if (kind === 'array') {
    const items = typeOf(schema.items);
    return { type: `${items.type}[]`, ref: items.ref, nullable };
  }
  const extra = schema.additionalProperties;
  if (extra && typeof extra === 'object' && !schema.properties) {
    const value = typeOf(extra);
    return { type: `map<string, ${value.type}>`, ref: value.ref, nullable };
  }
  // No `type` means any value, unless the schema describes an object's members.
  const base = kind ?? (schema.properties || extra ? 'object' : 'any');
  return { type: schema.format ? `${base}<${schema.format}>` : base, ref: null, nullable };
}

/** The first media type of a `content` map, as `{ contentType, type, ref }`. */
function bodyOf(content) {
  const [contentType, media] = Object.entries(content ?? {})[0] ?? [];
  if (!contentType) return { contentType: null, type: null, ref: null };
  const { type, ref } = typeOf(media.schema);
  return { contentType, type, ref };
}

function paramOf(p) {
  const { type, ref } = typeOf(p.schema);
  return {
    name: p.name,
    in: p.in,
    required: p.required === true,
    description: p.description ?? p.schema?.description ?? '',
    type,
    ref,
    example: p.schema?.examples?.[0] ?? null,
  };
}

function operationOf(path, method, op) {
  if (!op.tags?.length) throw new Error(`operation ${op.operationId} has no tag`);
  let requestBody = null;
  if (op.requestBody) {
    const { type, ref } = bodyOf(op.requestBody.content);
    requestBody = { type, ref, required: op.requestBody.required === true };
  }
  const responses = Object.entries(op.responses ?? {})
    .map(([status, r]) => ({ status, description: r.description ?? '', ...bodyOf(r.content) }))
    .sort((a, b) => byCodePoint(a.status, b.status));
  return {
    id: op.operationId,
    tag: op.tags[0],
    method: method.toUpperCase(),
    path,
    summary: op.summary ?? '',
    description: op.description ?? '',
    parameters: (op.parameters ?? []).map(paramOf),
    requestBody,
    responses,
  };
}

function propertyOf(name, schema, required) {
  return { name, required: required.includes(name), description: schema.description ?? '', ...typeOf(schema) };
}

/** Every operation in `doc`, as `[path, method, operation]`. Each must carry an operationId. */
function* operationsIn(doc) {
  for (const [path, item] of Object.entries(doc.paths ?? {})) {
    for (const method of METHODS) {
      if (!item[method]) continue;
      if (!item[method].operationId) throw new Error(`operation ${method.toUpperCase()} ${path} has no operationId`);
      yield [path, method, item[method]];
    }
  }
}

/** The sorted operationIds of an OpenAPI document's text. */
function operationIds(specText) {
  return sorted([...operationsIn(parse(specText))].map(([, , op]) => op.operationId));
}

/** Parse an OpenAPI 3.1 document into the shape `src/data/api.json` holds. */
export function buildApi(specText) {
  const doc = parse(specText);
  const operations = {};
  const byTag = {};
  for (const [path, method, op] of operationsIn(doc)) {
    const built = operationOf(path, method, op);
    if (operations[built.id]) throw new Error(`duplicate operationId ${built.id}`);
    operations[built.id] = built;
    (byTag[built.tag] ??= []).push(built.id);
  }
  const schemas = {};
  for (const name of sorted(Object.keys(doc.components?.schemas ?? {}))) {
    const schema = doc.components.schemas[name];
    const required = schema.required ?? [];
    schemas[name] = {
      description: schema.description ?? '',
      properties: Object.entries(schema.properties ?? {}).map(([n, s]) => propertyOf(n, s, required)),
    };
  }
  return {
    info: { title: doc.info?.title ?? '', version: String(doc.info?.version ?? '') },
    tags: sorted(Object.keys(byTag)).map((name) => ({ name, operations: sorted(byTag[name]) })),
    operations: Object.fromEntries(sorted(Object.keys(operations)).map((id) => [id, operations[id]])),
    schemas,
  };
}

/** Which operationIds only the server spec has, and which only the SDK spec has. */
export function compareOperations(serverSpecText, sdkSpecText) {
  const server = operationIds(serverSpecText);
  const sdk = new Set(operationIds(sdkSpecText));
  const serverSet = new Set(server);
  return {
    serverOnly: server.filter((id) => !sdk.has(id)),
    sdkOnly: [...sdk].filter((id) => !serverSet.has(id)).sort(byCodePoint),
  };
}
