# go-cpe-dictionary

`LICENSE` is go-cpe-dictionary's Apache License 2.0, copied unchanged from
github.com/vulsio/go-cpe-dictionary v0.10.0 (tag commit `4c08b72efe18`). It
has no NOTICE file.

The `cpe` source module embeds go-cpe-dictionary as a library (ADR-001) and
copies none of its code. The licence is here because the binary links the
library and both images carry this folder (CON-004; harden-deployment-config
D7). `TestThirdPartyLicences` fails when go.mod pins another version until the
licence has been checked again.
