# Changelog

The history before 0.4.0 is in the components' own changelogs, `sdk/CHANGELOG.md` and `web/CHANGELOG.md`, and in the GitHub Releases of the earlier tags. From 0.4.0 on there is one history, for the whole repository.

## 0.4.1 - 2026-12-15

This release completes 0.4.0, whose release stopped before its last two steps: the charts did not reach `oci://ghcr.io/d-bryan/charts`, and the docs site was not deployed. The images and the files of 0.4.0 are complete. Nothing else changed.

### Fixes

- The release no longer stops after the GitHub Release is published (MONO-08).

## 0.4.0 - 2026-12-15

One version for the repository. The server, the five SDKs, the web client and the two charts now release together, under one tag, `vX.Y.Z`, and the file `VERSION` holds that number. A release publishes the images `vulnfeed`, `vulnfeed-ingest` and `vulnfeed-client`, both charts, and one GitHub Release.

### What a release contains

- The server as `vulnfeed_X.Y.Z_<os>_<arch>`: `tar.gz` for Linux and macOS, `zip` for Windows, on amd64 and arm64, with the licence files.
- Each SDK as `vulnfeed-sdk-<language>_X.Y.Z` in `tar.gz` and `zip`: the generated source, plus the wheel and sdist (Python), the jar (Java) or the built `dist/` (both TypeScript packages).
- The web client as `vulnfeed-client_X.Y.Z` in `tar.gz` and `zip`: the built site and the nginx template.
- Both charts, `vulnfeed-X.Y.Z.tgz` and `vulnfeed-client-X.Y.Z.tgz`, which also go to `oci://ghcr.io/d-bryan/charts`.
- `checksums.txt`, this file and `release-notes.txt`.

### The version jump

The components were at different versions: the server's last release is 0.1.3, the SDKs are at 0.1.4, the web client at 0.1.1 and the charts at 0.3.1. All of them move to 0.4.0, the first version above every one of them, so no component's version goes backwards.

### Changes that need your attention

- `go install` of the server by version no longer works, because Go would need a `server/vX.Y.Z` tag. Install the server from the archives or the images.
- The Go SDK's module is tagged `sdk/go/vX.Y.Z` together with every release.
- The integration tests of the SDKs and of the web client run against the server image built from the same commit, on data the server generates itself.
