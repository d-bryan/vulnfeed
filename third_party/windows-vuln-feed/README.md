# windows-vuln-feed

`LICENSE` is windows-vuln-feed's MIT License, copied unchanged from
github.com/vulsio/windows-vuln-feed at commit `eaf98924d2a7`, the commit of
go.mod's pseudo-version v0.0.0-20261125090156-eaf98924d2a7 (the repository
publishes no tag). It has no NOTICE file.

The `msrc` source module imports only that module's two `model` packages and
copies none of its code. The licence is here because the binary links them and
both images carry this folder (CON-004; harden-deployment-config D7).
`TestThirdPartyLicences` fails when go.mod pins another version until the
licence has been checked again.
