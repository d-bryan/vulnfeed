# ADR-008: No auth in the MVP; loopback by default

- Status: Accepted (no auth; loopback default as a configurable setting, owner sign-off 2026-11-24)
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

Option 1, with the bind address as configuration rather than a fixed value (owner decision, 2026-11-24):
- **`serve`:** listens on the configured `server.listen` address, which the user can change in the config file or through an environment variable. The default is `127.0.0.1:8080`.
- **Compose:** publishes the port on a configurable host address that defaults to `127.0.0.1`, so out of the box the port is published on the host's loopback interface only. Inside the container, compose sets `server.listen` to `0.0.0.0:8080`; that override is required, because a container's loopback can't be reached from the host. The publish address on the host is what keeps the default safe.
- **Routes:** every `/v1` route registers through one function, so auth middleware is a single change later.

The environment variable names: `VULNFEED_SERVER_LISTEN` for `server.listen` (`add-service-foundation`), and `VULNFEED_PUBLISH_ADDR` (default `127.0.0.1`) and `VULNFEED_PUBLISH_PORT` (default `8080`) for compose's host publish address (`add-local-deployment`).

## Consequences

- Positive: safe default; little work now; the user can expose the API deliberately, for example to a LAN or a reverse proxy, without a code change.
- Negative: anyone sharing the machine can query it.
- New risks: users changing the bind address without realising there is no auth. The docs warn about this. Recommended default, for `add-service-foundation` to confirm: `serve` logs a warning at startup when the listen address is not a loopback address.
- *Implementation note 2026-11-27 (`harden-serve-http` D3, O1 c):* `serve` also checks the `Host` header of every request, on every listen address, and answers 421 to a name that is not `localhost`, an IP literal or listed in `server.allowed_hosts`. It is a mitigation for DNS rebinding against the loopback default, and it covers compose's in-container `0.0.0.0` listener, where the loopback safety comes from the host publish address alone. No bind default and no decision above changes, and the one route registration function for auth is untouched.

## Validation and reversal trigger

- Remote-connection test (TEST-018), run with the default configuration.
- Revisit, by adding auth, before any deployment beyond one machine. Auth adds `securitySchemes`: an additive spec change and a minor SDK version.
