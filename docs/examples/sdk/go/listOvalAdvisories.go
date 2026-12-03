// Prints the first Debian 12 advisory ID, and the next cursor.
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
	page, _, err := api.ListOvalAdvisories(ctx, "debian", "12").
		Limit(5).Execute()
	if err != nil {
		log.Fatal(err)
	}
	if len(page.Items) > 0 {
		fmt.Println(page.Items[0].AdvisoryId, page.GetNextCursor())
	}
}
