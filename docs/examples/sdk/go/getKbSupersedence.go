// Prints how many updates supersede one KB.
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
	api := vulnfeed.NewAPIClient(cfg).MsrcAPI
	ctx := context.Background()
	kb, _, err := api.GetKbSupersedence(ctx, "4503327").Execute()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(kb.SupersededBy.KbIds))
}
