# ADR-0007: Customization order of preference

- Status: Accepted
- Date: 2026-11-20

## Context

openapi-generator can be customized at several levels (its `docs/customization.md`): generator config options, name and schema mappings, the OpenAPI normalizer, inline schema options, user defined templates through a `files` node, overriding default templates, custom generators built with `meta`, and the `.openapi-generator-ignore` file.

Deeper levels cost more on every generator upgrade. Template overrides copy upstream template code and break silently when upstream changes it.

## Decision

Fix a problem at the first level that can fix it:

1. **The server spec** (tags, operationIds, named components, parameter names). Listed in `DEPENDENCIES.md` as server prerequisites.
2. **Generator config options** (`config-help -g <generator>` lists them).
3. **Mappings** (`enumNameMappings`, `parameterNameMappings`, `inlineSchemaNameMappings` and similar). These apply no validation, so every mapping needs a build or test that proves it.
4. **OpenAPI normalizer rules.**
5. **New supporting files** through the `files` node (`templateDir`). Adds files, replaces nothing.
6. **Template overrides.** Last resort. Each one is listed in SPEC-002 section 4.8 with its reason and the upstream template version it was copied from.

Custom generators (`meta`) and schema or import mappings are out of scope.

## Consequences

- Most customization lives in `config/` and in the server spec, both easy to review.
- A generator upgrade starts by reviewing the template override list in SPEC-002 section 4.8.
