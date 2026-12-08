# Spec Delta

## ADDED Requirements

### Requirement: TypeScript gates install from the committed lockfile
The `typescript-fetch` and `typescript-angular` build gates SHALL install their build dependencies at the versions in the committed root `pnpm-lock.yaml` and fail, without changing the lockfile, when it does not match the generated `package.json`.

#### Scenario: Locked versions
- **GIVEN** a clean checkout whose root `pnpm-lock.yaml` matches the generated `sdks/typescript-angular/package.json`
- **WHEN** `make build LANG=typescript-angular` is run
- **THEN** the gate installs exactly the versions in `pnpm-lock.yaml`, builds, exits zero, and `git status` shows no change

#### Scenario: Lockfile out of date
- **GIVEN** a generated `sdks/typescript-fetch/package.json` whose dependencies differ from the root `pnpm-lock.yaml`
- **WHEN** `make build LANG=typescript-fetch` is run
- **THEN** it exits non-zero, names `typescript-fetch`, and `pnpm-lock.yaml` is unchanged

#### Scenario: No lockfile inside the generated SDK
- **WHEN** either TypeScript gate runs
- **THEN** no `pnpm-lock.yaml` or `package-lock.json` is written under `sdks/`
