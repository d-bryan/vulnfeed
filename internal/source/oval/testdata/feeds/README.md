# Sample feed files (TEST-009)

Small excerpts of the real upstream feeds, for the build-step golden tests
(`glue_*_test.go`; add-oval-module design D10). No test reads the network.

Each XML sample keeps the source's generator block, the definitions listed
below, and every test, object, state and variable they reference (directly or
through another), with nothing else removed or changed. Namespace prefixes are
those the source declares. The samples are decompressed; upstream's fetcher
decompresses before the build step too.

| File | Source | Fetched | Kept |
|---|---|---|---|
| `debian/oval-definitions-bookworm.xml` | https://www.debian.org/security/oval/oval-definitions-bookworm.xml.bz2 | 2026-11-26 | 5 of 64,132 definitions: CVE-2001-1534 apache2 (fixed version `0`), CVE-2006-10002 and CVE-2006-10003 libxml-parser-perl (DSA-6182), and the two definitions carrying DSA-5936 and DSA-5527 |
| `alpine/v3.24-main.yaml` | https://secdb.alpinelinux.org/v3.24/main.yaml | 2026-11-26 | the header and 3 package blocks: 7zip, ack, busybox (whose secfixes include a `"0"` version and the non-CVE ID ALPINE-13661) |
| `alpine/v3.24-community.yaml` | https://secdb.alpinelinux.org/v3.24/community.yaml | 2026-11-26 | the header and 3 package blocks: comrak (only a GHSA ID), connman, zziplib |
| `ubuntu/oci.com.ubuntu.noble.cve.oval.xml` | https://security-metadata.canonical.com/oval/oci.com.ubuntu.noble.cve.oval.xml.bz2 | 2026-11-26 | 3 definitions: CVE-2002-2439 (three packages "might be affected and may need fixing"), CVE-2006-10002 and CVE-2006-10003 ("is affected and has been fixed", USN-8174-1) |
