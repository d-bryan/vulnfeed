// Package cpetest provides the invented CPE dictionary of cmd/synthdata as a
// fetch step for cpe.WithFetchSteps, so a load reads it instead of the
// network. Only tests and cmd/synthdata import it. Every entry is made up.
package cpetest

import (
	"github.com/vulsio/go-cpe-dictionary/models"

	"github.com/d-bryan/vulnfeed/server/internal/source/cpe"
)

// entries are the dictionary's titles and CPE 2.3 strings, which is the form
// the nvd feed delivers. The first is the one the scenarios look for; the
// other two share words with its title and must rank below it.
var entries = []struct{ title, cpe string }{
	{"Example Corp Widget Server 1.0", "cpe:2.3:a:examplecorp:widget_server:1.0:*:*:*:*:*:*:*"},
	{"Example Corp Widget Client 1.0", "cpe:2.3:a:examplecorp:widget_client:1.0:*:*:*:*:*:*:*"},
	{"Sample Vendor Gadget 2.0", "cpe:2.3:a:samplevendor:gadget:2.0:*:*:*:*:*:*:*"},
}

// Steps returns the fetch step of the nvd feed. It builds its result afresh
// on every call, because the load zeroes the entries it has read.
func Steps() map[string]cpe.FetchStep {
	return map[string]cpe.FetchStep{
		cpe.FeedNVD: func() (models.FetchedCPEs, error) {
			out := models.FetchedCPEs{CPEs: make([]models.FetchedCPE, len(entries))}
			for i, e := range entries {
				out.CPEs[i] = models.FetchedCPE{Title: e.title, CPEs: []string{e.cpe}}
			}
			return out, nil
		},
	}
}
