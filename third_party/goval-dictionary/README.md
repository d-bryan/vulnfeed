# goval-dictionary

`LICENSE` is goval-dictionary's Apache License 2.0, copied unchanged from
github.com/vulsio/goval-dictionary v0.15.3 (tag commit `2f5e347e8c3a`). It
has no NOTICE file.

The `oval` source module embeds goval-dictionary as a library (ADR-001) and
also copies some of its code, each file with a header saying what it copies
and what it changes (add-oval-module design D3, D4):

- `internal/source/oval/glue_*.go`: the bodies of `commands/fetch-<distro>.go`,
  split into a fetch and a build step;
- `internal/source/oval/fedora.go`: the non-modular half of `fetcher/fedora`
  (owner decision S3 D1);
- `internal/source/oval/ubuntu.go`: the `models/ubuntu` converter, with
  Canonical's current status phrases added (owner decision O8).
