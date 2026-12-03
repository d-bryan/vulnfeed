// Prints how many sources the server reports.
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
	api := vulnfeed.NewAPIClient(cfg).MetaAPI
	ctx := context.Background()
	sources, _, err := api.ListSources(ctx).Execute()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(sources.Items))
}
