# goval-dictionary

`LICENSE` is goval-dictionary's Apache License 2.0, copied unchanged from
github.com/vulsio/goval-dictionary v0.15.3 (tag commit `2f5e347e8c3a`). It
has no NOTICE file.

The `oval` source module embeds goval-dictionary as a library (ADR-001) and
also copies some of its code, each file with a header saying what it copies
and what it changes (add-oval-module design D3, D4; harden-deployment-config D7):

- `internal/source/oval/glue_alpine.go`: the body of `commands/fetch-alpine.go`, split into a fetch and a build step;
- `internal/source/oval/glue_amazon.go`: the body of `commands/fetch-amazon.go`, split into a fetch and a build step;
- `internal/source/oval/glue_debian.go`: the body of `commands/fetch-debian.go`, split into a fetch and a build step;
- `internal/source/oval/glue_fedora.go`: the body of `commands/fetch-fedora.go`, split into a fetch and a build step;
- `internal/source/oval/glue_oracle.go`: the body of `commands/fetch-oracle.go`, split into a fetch and a build step;
- `internal/source/oval/glue_redhat.go`: the body of `commands/fetch-redhat.go`, split into a fetch and a build step;
- `internal/source/oval/glue_suse.go`: the body of `commands/fetch-suse.go`, split into a fetch and a build step;
- `internal/source/oval/glue_ubuntu.go`: the body of `commands/fetch-ubuntu.go`, split into a fetch and a build step;
- `internal/source/oval/fedora.go`: the non-modular half of `fetcher/fedora`
  (owner decision S3 D1);
- `internal/source/oval/ubuntu.go`: the `models/ubuntu` converter, with
  Canonical's current status phrases added (owner decision O8).
- `internal/source/oval/pages.go`: `major`, `filterByRedHatMajor` and the release
  rules of `formatFamilyAndOSVer` (`db/db.go`), which the paged package reads
  use (add-oval-module O9, D16).
