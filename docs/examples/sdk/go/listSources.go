// Prints how many sources the server reports.
package main

import (
	"cmp"
	"context"
	"fmt"
	"os"

	vulnfeed "github.com/d-bryan/vulnfeed-sdk/sdks/go"
)

func main() {
	cfg := vulnfeed.NewConfiguration()
	cfg.Servers = vulnfeed.ServerConfigurations{{URL: cmp.Or(os.Getenv("VULNFEED_URL"), "http://127.0.0.1:8080")}}
	sources, _, err := vulnfeed.NewAPIClient(cfg).MetaAPI.ListSources(context.Background()).Execute()
	if err != nil {
		panic(err)
	}
	fmt.Println(len(sources.Items))
}
