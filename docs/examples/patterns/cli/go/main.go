// cves-for-cpe prints each CVE that matches a CPE name, with its NVD CVSS v3
// base score when there is one. Usage: go run . <cpe name>
package main

import (
	"cmp"
	"context"
	"fmt"
	"os"
	"strings"

	vulnfeed "github.com/d-bryan/vulnfeed-sdk/sdks/go"
)

// show prints a CVE ID, then the first CVSS v3 base score of its first NVD
// record, when there is one.
func show(cve vulnfeed.CveDetail) {
	if len(cve.Nvd) > 0 && len(cve.Nvd[0].Cvss3) > 0 {
		fmt.Println(cve.CveId, cve.Nvd[0].Cvss3[0].BaseScore)
		return
	}
	fmt.Println(cve.CveId)
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: cves-for-cpe <cpe name>")
		os.Exit(2)
	}
	cpe := os.Args[1]
	if !strings.HasPrefix(cpe, "cpe:") {
		fmt.Println("invalid CPE name: " + cpe)
		os.Exit(1)
	}
	cfg := vulnfeed.NewConfiguration()
	cfg.Servers = vulnfeed.ServerConfigurations{{
		URL: cmp.Or(os.Getenv("VULNFEED_URL"), "http://127.0.0.1:8080"),
	}}
	api := vulnfeed.NewAPIClient(cfg).CveAPI

	cursor := ""
	for {
		req := api.ListCvesByCpe(context.Background()).Cpe(cpe)
		if cursor != "" {
			req = req.Cursor(cursor)
		}
		page, _, err := req.Execute()
		if err != nil {
			fmt.Fprintln(os.Stderr, "lookup failed:", err)
			os.Exit(1)
		}
		for _, cve := range page.Items {
			show(cve)
		}
		if cursor = page.GetNextCursor(); cursor == "" {
			return
		}
	}
}
