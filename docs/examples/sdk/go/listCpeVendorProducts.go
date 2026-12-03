// Prints the first vendor and product pair and the next cursor.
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
	api := vulnfeed.NewAPIClient(cfg).CpeAPI
	ctx := context.Background()
	page, _, err := api.ListCpeVendorProducts(ctx).
		Limit(5).Execute()
	if err != nil {
		log.Fatal(err)
	}
	if p := page.Items; len(p) > 0 {
		fmt.Println(p[0].Vendor, p[0].Product, page.GetNextCursor())
	}
}
