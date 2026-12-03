// Prints the first Cisco advisory ID on a page of five, and the next cursor.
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
	api := vulnfeed.NewAPIClient(cfg).CveAPI
	page, _, err := api.ListCveAdvisories(context.Background(), "cisco").
		Limit(5).Execute()
	if err != nil {
		log.Fatal(err)
	} else if items := page.Items; len(items) > 0 {
		fmt.Println(items[0].AdvisoryId, page.GetNextCursor())
	}
}
