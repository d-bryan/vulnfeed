// Builds the client from VULNFEED_URL (default http://127.0.0.1:8080) and checks the server answers.
package main

import (
	"cmp"
	"context"
	"fmt"
	"os"

	vulnfeed "github.com/d-bryan/vulnfeed-sdk/sdks/go"
)

func main() {
	url := cmp.Or(os.Getenv("VULNFEED_URL"), "http://127.0.0.1:8080")
	cfg := vulnfeed.NewConfiguration()
	cfg.Servers = vulnfeed.ServerConfigurations{{URL: url}}
	client := vulnfeed.NewAPIClient(cfg)

	if _, _, err := client.MetaAPI.ListSources(context.Background()).Execute(); err != nil {
		panic(err)
	}
	fmt.Println("vulnfeed answers at " + url)
}
