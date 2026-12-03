// Prints how many Debian 12 definitions name one CVE.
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
	api := vulnfeed.NewAPIClient(cfg).OvalAPI
	ctx := context.Background()
	res, _, err := api.ListOvalByCve(
		ctx, "debian", "12", "CVE-2024-6387").Execute()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(res.Definitions))
}
