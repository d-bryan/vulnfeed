// Prints the first Debian 12 openssl definition and the cursor.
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
	page, _, err := api.ListOvalByPackage(
		ctx, "debian", "12", "openssl").Limit(5).Execute()
	if err != nil {
		log.Fatal(err)
	}
	if len(page.Items) > 0 {
		fmt.Println(page.Items[0].DefinitionId, page.GetNextCursor())
	}
}
