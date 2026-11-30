// kb-superseded prints whether a Microsoft KB is superseded and, if so, the
// newest KB that supersedes it. Usage: go run . <KB number>
package main

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"strconv"

	vulnfeed "github.com/d-bryan/vulnfeed-sdk/sdks/go"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: kb-superseded <KB number, digits only>")
		os.Exit(2)
	}
	kb := os.Args[1]
	if !regexp.MustCompile(`^[0-9]+$`).MatchString(kb) {
		fmt.Println("invalid KB: " + kb)
		os.Exit(1)
	}
	url := os.Getenv("VULNFEED_URL")
	if url == "" {
		url = "http://127.0.0.1:8080"
	}
	cfg := vulnfeed.NewConfiguration()
	cfg.Servers = vulnfeed.ServerConfigurations{{URL: url}}
	s, resp, err := vulnfeed.NewAPIClient(cfg).MsrcAPI.GetKbSupersedence(context.Background(), kb).Execute()
	newest := 0
	if status, _ := vulnfeed.AsProblem(err, resp); err != nil && status != 404 { // 404: nothing supersedes it
		fmt.Fprintln(os.Stderr, "lookup failed:", err)
		os.Exit(1)
	} else if err == nil {
		for _, id := range s.SupersededBy.KbIds {
			if n, _ := strconv.Atoi(id); n > newest {
				newest = n
			}
		}
	}
	if newest == 0 {
		fmt.Printf("KB%s is current\n", kb)
	} else {
		fmt.Printf("KB%s is superseded; newest replacement: KB%d\n", kb, newest)
	}
}
