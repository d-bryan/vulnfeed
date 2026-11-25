package cpe

import (
	"context"
	"fmt"

	cpedb "github.com/vulsio/go-cpe-dictionary/db"
)

// LoadStep fetches one feed and inserts it through upstream's driver. It
// returns how many CPEs the fetch produced, which the commit check compares
// with what the insert left behind (design D3).
type LoadStep = func(drv cpedb.DB) (fetched int, err error)

// feedSteps maps each feed to its step, as upstream's commands/fetch<feed>.go
// runs it at v0.10.0 (design D3 table). Tests replace entries so that loads
// need no network.
var feedSteps = map[string]LoadStep{}

// loadFeed loads one feed through sourceDSN, the ingest role's DSN with
// search_path set to the cpe schema.
func loadFeed(ctx context.Context, sourceDSN, feed string) error {
	step, ok := feedSteps[feed]
	if !ok {
		return fmt.Errorf("cpe feed %q has no load step", feed)
	}
	return loadWith(ctx, sourceDSN, feed, step)
}

// loadWith runs the load sequence around step. Group 4 of add-cpe-module
// fills it in.
func loadWith(ctx context.Context, _ string, feed string, _ LoadStep) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return fmt.Errorf("cpe feed %q: loading is not built yet", feed)
}
