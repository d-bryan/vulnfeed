# Sample feed files (TEST-009)

Small excerpts of the real upstream feeds, for the build-step golden tests
(`glue_*_test.go`; add-oval-module design D10). No test reads the network.

Each XML sample keeps the source's generator block, the definitions listed
below, and every test, object, state and variable they reference (directly or
through another), with nothing else removed or changed. Namespace URIs are
unchanged and prefixes are those the source declares, except in the SUSE
files: they redeclare the default namespace on inner elements, which the
trimming tool (Python's ElementTree) writes as a generated `ns3:` prefix. The
samples are decompressed; upstream's fetcher decompresses before the build
step too.

| File | Source | Fetched | Kept |
|---|---|---|---|
| `amazon/al2023-core-updateinfo.xml` | `repodata/updateinfo.xml.gz` of the first mirror in https://cdn.amazonlinux.com/al2023/core/mirrors/latest/x86_64/mirror.list | 2026-11-26 | 2 updates: ALAS2023-2026-1710 (kernel, x86_64 and aarch64), ALAS2023-2026-2126 (criu) |
| `amazon/al2023-livepatch-updateinfo.xml` | as above, from https://cdn.amazonlinux.com/al2023/kernel-livepatch/mirrors/latest/x86_64/mirror.list | 2026-11-26 | 1 update: ALAS2023LIVEPATCH-2025-065 |
| `amazon/al2-core-updateinfo.xml` | as above, from https://cdn.amazonlinux.com/2/core/latest/x86_64/mirror.list | 2026-11-26 | 1 update: ALAS2-2018-1004 (openssl) |
| `amazon/al2-extras-nginx1-updateinfo.xml` | as above, from https://cdn.amazonlinux.com/2/extras/nginx1/latest/x86_64/mirror.list (topic `nginx1` of the plain-HTTP extras catalog) | 2026-11-26 | 1 update: ALAS2NGINX1-2023-002 |
| `debian/oval-definitions-bookworm.xml` | https://www.debian.org/security/oval/oval-definitions-bookworm.xml.bz2 | 2026-11-26 | 5 of 64,132 definitions: CVE-2001-1534 apache2 (fixed version `0`), CVE-2006-10002 and CVE-2006-10003 libxml-parser-perl (DSA-6182), and the two definitions carrying DSA-5936 and DSA-5527 |
| `alpine/v3.24-main.yaml` | https://secdb.alpinelinux.org/v3.24/main.yaml | 2026-11-26 | the header and 3 package blocks: 7zip, ack, busybox (whose secfixes include a `"0"` version and the non-CVE ID ALPINE-13661) |
| `alpine/v3.24-community.yaml` | https://secdb.alpinelinux.org/v3.24/community.yaml | 2026-11-26 | the header and 3 package blocks: comrak (only a GHSA ID), connman, zziplib |
| `fedora/repomd.xml` | https://dl.fedoraproject.org/pub/fedora/linux/updates/45/Everything/x86_64/repodata/repomd.xml | 2026-11-26 | unchanged (aarch64's names the same updateinfo file) |
| `fedora/updateinfo.xml` | the `updateinfo.xml.zst` that `repomd.xml` names, decompressed | 2026-11-26 | 3 of 1,632 updates: FEDORA-2026-9ff6e78b75 and FEDORA-2026-17a53eb219 (security), FEDORA-2026-00ee6c9786 (bugfix, dropped). `fedora_test.go` rewrites one reference title of 17a53eb219 into upstream's "various flaws" form, which sends it to Bugzilla, since no title in today's feed does; the Bugzilla answers are made up in the test |
| `oracle/com.oracle.elsa-2025.xml` | https://linux.oracle.com/security/oval/com.oracle.elsa-2025.xml.bz2 (the per-year file; same format as `elsa-all`, which the fetch step reads, at 1.5 MB instead of 288 MB) | 2026-11-26 | 4 definitions, the smallest of their kind: ELSA-2025-7043 (Oracle Linux 9 only), ELSA-2025-23738 (10 only), ELSA-2025-23415 (7 and 8 only), ELSA-2025-31356 (8 and 9) |
| `redhat/rhel-9-including-unpatched.oval.xml` | https://access.redhat.com/security/data/oval/v2/RHEL9/rhel-9-including-unpatched.oval.xml.bz2 | 2026-11-26 | 4 definitions: RHSA-2022:1728 (also in the v1 file), CVE-2005-2541 (unpatched, "Will not fix"), CVE-2017-9411 (a `[REJECTED CVE]` description, which upstream keeps), and oval:com.redhat.unaffected:def:20020059 (skipped) |
| `redhat/com.redhat.rhsa-RHEL9.xml` | `com.redhat.rhsa-RHEL9.xml` in https://access.redhat.com/security/data/archive/oval_v1_20230706.tar.gz | 2026-11-26 | 3 definitions: RHSA-2022:1728, RHSA-2022:1729, RHBA-2022:5749 |
| `suse/suse.linux.enterprise.server.15.xml` | https://ftp.suse.com/pub/projects/security/oval/suse.linux.enterprise.server.15.xml.gz | 2026-11-26 | 4 definitions, the smallest of their kind: CVE-2011-2513 (SLES 15 GA only), CVE-2017-15612 (SP6 only), CVE-2015-3644 (SP7 only), CVE-2012-1095 (GA and SP7) |
| `suse/opensuse.leap.16.0.xml` | https://ftp.suse.com/pub/projects/security/oval/opensuse.leap.16.0.xml.gz | 2026-11-26 | the first 2 definitions: CVE-2005-4886 (no package criterion, so upstream builds nothing from it) and CVE-2006-10002 |
| `ubuntu/oci.com.ubuntu.noble.cve.oval.xml` | https://security-metadata.canonical.com/oval/oci.com.ubuntu.noble.cve.oval.xml.bz2 | 2026-11-26 | 3 definitions: CVE-2002-2439 (three packages "might be affected and may need fixing"), CVE-2006-10002 and CVE-2006-10003 ("is affected and has been fixed", USN-8174-1) |
