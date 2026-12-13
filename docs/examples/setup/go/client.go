// Builds the client from VULNFEED_URL and pings the server.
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
	client := vulnfeed.NewAPIClient(cfg)

	ctx := context.Background()
	_, _, err := client.MetaAPI.ListSources(ctx).Execute()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("vulnfeed answers at " + url)
}
