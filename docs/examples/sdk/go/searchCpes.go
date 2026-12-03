// Prints the URI of the best match for a title.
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
	url := cmp.Or(os.Getenv("VULNFEED_URL"), "http://127.0.0.1:8080")
	cfg := vulnfeed.NewConfiguration()
	cfg.Servers = vulnfeed.ServerConfigurations{{URL: url}}
	api := vulnfeed.NewAPIClient(cfg).CpeAPI
	result, _, err := api.SearchCpes(context.Background()).
		Title("Go Programming Language").Limit(3).Execute()
	if err != nil {
		log.Fatal(err)
	} else if items := result.Matches; len(items) > 0 {
		fmt.Println(items[0].Uri)
	}
}
