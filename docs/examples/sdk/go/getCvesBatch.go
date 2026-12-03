// Prints how many of two CVE IDs the server knows.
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
	api := vulnfeed.NewAPIClient(cfg).CveAPI
	ctx := context.Background()
	ids := []string{"CVE-2024-3400", "CVE-2024-3094"}
	req := vulnfeed.CveBatchRequest{CveIds: ids}
	batch, _, err := api.GetCvesBatch(ctx).
		CveBatchRequest(req).Execute()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(batch.Cves))
}
