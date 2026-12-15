// Package ovaltest provides the invented Debian OVAL feed of cmd/synthdata as
// a fetch step for oval.WithFetchSteps, so a load reads it instead of the
// network. Only tests and cmd/synthdata import it. Every definition is made
// up; the layout follows the shape of Debian's published file.
package ovaltest

import (
	"fmt"
	"strings"
	"time"

	fetchutil "github.com/vulsio/goval-dictionary/fetcher/util"

	"github.com/d-bryan/vulnfeed/server/internal/source/oval"
)

// url stands in for the address the real file comes from; nothing fetches it.
const url = "https://example.com/oval/oval-definitions-bookworm.xml"

// definition is one invented Debian definition.
type definition struct {
	id      string
	cve     string
	pkg     string
	fixedIn string
	dsa     string
}

var definitions = []definition{
	{"oval:org.debian:def:9001", "CVE-2099-1001", "widget-utils", "1.2-1+deb12u1", "DSA-9001-1"},
	{"oval:org.debian:def:9002", "CVE-2099-1002", "widget-utils", "1.2-1+deb12u2", "DSA-9002-1"},
	{"oval:org.debian:def:9003", "CVE-2099-1003", "widget-utils", "1.2-1+deb12u3", "DSA-9003-1"},
	{"oval:org.debian:def:9004", "CVE-2099-1004", "gadget-utils", "3.1-2+deb12u1", "DSA-9004-1"},
}

// feed returns the file's XML, stamped now: the loader warns about a file
// older than three days.
func feed(now time.Time) []byte {
	var b strings.Builder
	b.WriteString(`<?xml version='1.0' encoding='utf-8'?>
<oval_definitions xmlns="http://oval.mitre.org/XMLSchema/oval-definitions-5" xmlns:oval="http://oval.mitre.org/XMLSchema/oval-common-5">
  <generator>
    <oval:product_name>Debian</oval:product_name>
    <oval:schema_version>5.11.2</oval:schema_version>
`)
	fmt.Fprintf(&b, "    <oval:timestamp>%s</oval:timestamp>\n", now.UTC().Format("2006-01-02T15:04:05.000-07:00"))
	b.WriteString("  </generator>\n  <definitions>\n")
	for i, d := range definitions {
		fmt.Fprintf(&b, `    <definition id="%[1]s" version="1" class="vulnerability">
      <metadata>
        <title>%[2]s %[3]s</title>
        <affected family="unix">
          <platform>Debian GNU/Linux 12</platform>
          <product>%[3]s</product>
        </affected>
        <reference source="CVE" ref_id="%[2]s" ref_url="https://example.com/cve/%[2]s" />
        <description>An invented flaw in %[3]s.</description>
        <debian>
          <dsa>%[4]s</dsa>
          <moreinfo>no info</moreinfo>
        </debian>
      </metadata>
      <criteria comment="Release section" operator="AND">
        <criterion test_ref="oval:org.debian.oval:tst:1" comment="Debian 12 is installed" />
        <criteria comment="Architecture section" operator="OR">
          <criteria comment="Architecture independent section" operator="AND">
            <criterion test_ref="oval:org.debian.oval:tst:2" comment="all architecture" />
            <criterion test_ref="oval:org.debian.oval:tst:%[6]d" comment="%[3]s DPKG is earlier than %[5]s" />
          </criteria>
        </criteria>
      </criteria>
    </definition>
`, d.id, d.cve, d.pkg, d.dsa, d.fixedIn, 9100+i)
	}
	b.WriteString("  </definitions>\n</oval_definitions>\n")
	return []byte(b.String())
}

// Steps returns the fetch step of the debian family: one file for release 12.
func Steps() map[string]oval.FetchStep {
	return map[string]oval.FetchStep{
		"debian": func(release string) (oval.Fetched, error) {
			if release != "12" {
				return oval.Fetched{}, fmt.Errorf("the invented feed holds Debian 12 only, not %q", release)
			}
			return oval.Fetched{Files: []fetchutil.FetchResult{{Target: release, URL: url, Body: feed(time.Now())}}}, nil
		},
	}
}
