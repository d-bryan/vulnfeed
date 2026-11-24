# ADR-008: No auth in the MVP; loopback by default

- Status: Accepted (no auth); Proposed (loopback default)
- Date: 2026-11-24
- Requirement IDs: OOS-002, NFR-005
- Supersedes: none

## Context

This is an MVP for local users; authentication and token access come later [explicit]. An API with no auth that listens on every interface would be reachable from any network the laptop joins.

## Decision drivers

- Ship the MVP without auth.
- Avoid accidental exposure.
- Make adding auth later a small change.

## Options considered

1. No auth, binding 127.0.0.1 by default.
2. No auth, binding 0.0.0.0.
3. Add a token now.

## Decision and rationale

Option 1:
- **`serve`:** binds 127.0.0.1 by default.
- **Compose:** publishes the port on 127.0.0.1 only.
- **Routes:** every `/v1` route registers through one function, so auth middleware is a single change later.

## Consequences

- Positive: safe default; little work now.
- Negative: anyone sharing the machine can query it.
- New risks: users overriding the bind address without realising there is no auth. The docs warn about this.

## Validation and reversal trigger

- Remote-connection test (TEST-018).
- Revisit, by adding auth, before any deployment beyond one machine. Auth adds `securitySchemes`: an additive spec change and a minor SDK version.
