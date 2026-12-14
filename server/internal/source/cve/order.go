package cve

import (
	"github.com/d-bryan/vulnfeed/server/internal/api"
	"github.com/d-bryan/vulnfeed/server/internal/cveid"
)

// cveOrder pages sorted CVE ID lists: a cursor carries a CVE ID, and only
// a CVE ID is a readable cursor key (design D2). The numeric order and the
// ID form are the shared ones (lift-shared-module-code design D5).
var cveOrder = api.Order[string]{
	Key:     func(id string) string { return id },
	Compare: cveid.Compare,
	Valid:   cveid.Valid,
}
