// Prints how many NVD records the server holds for one CVE.
package main

import (
	"cmp"
	"context"
	"fmt"
	"log"
	"os"

	vulnfeed "github.com/d-bryan/vulnfeed-sdk/sdks/go"
)

func main() {
	url := cmp.Or(os.Getenv("VULNFEED_URL"),
		"http://127.0.0.1:8080")
	cfg := vulnfeed.NewConfiguration()
	cfg.Servers = vulnfeed.ServerConfigurations{{URL: url}}
	api := vulnfeed.NewAPIClient(cfg).CveAPI
	ctx := context.Background()
	cve, _, err := api.GetCve(ctx, "CVE-2024-3400").Execute()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(cve.Nvd))
}
