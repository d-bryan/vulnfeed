// Package dbtest starts a throwaway PostgreSQL for integration tests
// (build tag "integration"): the image pinned in the add-local-deployment
// design, initialised by the same deploy/initdb and deploy/sql files compose
// uses, so tests exercise the real first-run path.
//
// Locally it runs on Podman with the DOCKER_HOST and
// TESTCONTAINERS_RYUK_DISABLED settings from CLAUDE.md; in CI on Docker.
package dbtest
