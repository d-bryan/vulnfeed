# Data sources

vulnfeed's code is licensed under Apache-2.0 ([LICENSE](LICENSE)). The data it loads is not: each feed stays under its publisher's terms. This file lists the feeds in the demo data image (`ghcr.io/d-bryan/vulnfeed-data:<version>-demo`, built by `make data-demo`), the terms each one is published under, and the notice each asks for. The image carries this file at `/usr/share/doc/vulnfeed/DATA-SOURCES.md`.

The data in the image is not the publishers' files. vulnfeed's `ingest` downloaded each feed on the date in the image's `status/` files, converted it with the [vulsio](https://github.com/vulsio) libraries and wrote it into its own SQLite tables under `/var/lib/vulnfeed`. Fields were selected, renamed and reshaped along the way, so every database here is a modified, derived copy. No publisher below endorses vulnfeed or this image.

Terms were read on 2026-12-10 from the pages linked below. They can change; the linked page is authoritative, not this summary.

## In the demo image

### CVE List (MITRE)

- **Item:** `cve/mitre` (`ingest cve --feed mitre`), from the [CVEProject/cvelistV5](https://github.com/CVEProject/cvelistV5) repository.
- **Terms:** the [CVE Terms of Use](https://www.cve.org/Legal/TermsOfUse) (the cvelistV5 README points to them; the repository has no LICENSE file). They ask that each copy reproduce MITRE's copyright designation and the license, quoted here.
- **Notice:**

  > Copyright © 1999-2026, The MITRE Corporation. CVE is a trademark and the CVE logo is a registered trademark of The MITRE Corporation.
  >
  > MITRE hereby grants you a perpetual, worldwide, non-exclusive, no-charge, royalty-free, irrevocable copyright license to reproduce, prepare derivative works of, publicly display, publicly perform, sublicense, and distribute Common Vulnerabilities and Exposures (CVE™). Any copy you make for such purposes is authorized provided that you reproduce MITRE's copyright designation and this license in any such copy.

### Debian OVAL (Debian 12)

- **Item:** `oval/debian-12` (`ingest oval --family debian --release 12`), from `https://www.debian.org/security/oval/oval-definitions-bookworm.xml.bz2`.
- **Terms:** the [Debian website license](https://www.debian.org/license): material since 2012-01-25 may be redistributed and modified under the MIT (Expat) license or, at your option, the GNU GPL version 2 or later. The OVAL files are not named on that page; this image takes the MIT option. The definitions quote CVE descriptions, which stay under the CVE terms above. "Debian" is a trademark of Software in the Public Interest, Inc.
- **Notice:**

  > Copyright © 1997-2026 Software in the Public Interest, Inc. and others.
  >
  > Permission is hereby granted, free of charge, to any person obtaining a copy of this software and associated documentation files (the "Software"), to deal in the Software without restriction, including without limitation the rights to use, copy, modify, merge, publish, distribute, sublicense, and/or sell copies of the Software, and to permit persons to whom the Software is furnished to do so, subject to the following conditions:
  >
  > The above copyright notice and this permission notice shall be included in all copies or substantial portions of the Software.
  >
  > THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.

### Alpine secdb (Alpine 3.24)

- **Item:** `oval/alpine-3.24` (`ingest oval --family alpine --release 3.24`), from `https://secdb.alpinelinux.org/v3.24/main.yaml` and `community.yaml`.
- **Terms:** [Creative Commons Attribution-ShareAlike 4.0 International](https://creativecommons.org/licenses/by-sa/4.0/) ([secdb.alpinelinux.org/license.txt](https://secdb.alpinelinux.org/license.txt)).
- **Notice:** Alpine Linux security database (secdb), <https://secdb.alpinelinux.org/>, licensed under CC BY-SA 4.0. Modified: converted into vulnfeed's OVAL tables. **The derived database `oval/alpine-3.24` is itself licensed under CC BY-SA 4.0**, and is provided as is, without warranties (CC BY-SA 4.0, section 5).

### Microsoft security updates (MSRC)

- **Item:** `msrc/msrc` (`ingest msrc`), from the JSON files of [vulsio/windows-vuln-feed](https://github.com/vulsio/windows-vuln-feed), which are built from Microsoft's [Security Update Guide CVRF API](https://api.msrc.microsoft.com/cvrf/v3.0/). The windows-vuln-feed code is MIT-licensed (Copyright (c) 2023 MaineK00n); that license covers its code, not Microsoft's data.
- **Terms:** the CVRF documents carry a disclaimer and no license. Microsoft's general [Terms of Use](https://www.microsoft.com/en-us/legal/terms-of-use) limit site content to personal, non-commercial use without modification; whether they govern the API's data is not stated.
- **Notice:**

  > The information provided in the Microsoft Knowledge Base is provided "as is" without warranty of any kind.

  (The first sentence of the "Legal Disclaimer" note in each CVRF document.)

### NVD CPE dictionary

- **Item:** `cpe/nvd` (`ingest cpe --feed nvd`), from NVD's CPE API 2.0 and CPE Match data, as mirrored by vulsio (`ghcr.io/vulsio/vuls-data-db`).
- **Terms:** the [NVD Terms of Use](https://nvd.nist.gov/developers/terms-of-use) and the [NVD general FAQ](https://nvd.nist.gov/general/faq-sections/general-faqs): NIST publications are in the public domain; the NVD name may identify the source of the data but must not imply endorsement; modified content must not be attributed to the NVD as its source.
- **Notice:**

  > This product uses data from the NVD API but is not endorsed or certified by the NVD.

  This data was reshaped by vulnfeed; it is derived from NVD data, not NVD's own content.

## Not in the demo image

### Palo Alto Networks security advisories

`cve/paloalto` (`ingest cve --feed paloalto`) is left out. Palo Alto Networks' [Terms of Use](https://www.paloaltonetworks.com/legal-notices/terms-of-use) license its site content for personal, non-commercial use and say that no portion of it may be reproduced, modified, published or distributed without its prior written permission, and its CSAF provider metadata sets `mirror_on_CSAF_aggregators` to `false`. An attribution notice does not meet that, so the feed stays out until Palo Alto gives written permission. Load it yourself with `ingest cve --feed paloalto`.

Every other feed vulnfeed can load (NVD CVE, VulnCheck, EUVD, Cisco, Fortinet, JVN, the other OVAL families, the vuls and JVN CPE dictionaries) is also outside the demo image, and its terms were not reviewed for redistribution. Check them before publishing an image that includes them.
