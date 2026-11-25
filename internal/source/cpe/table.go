package cpe

import (
	"fmt"
	"sync"

	"github.com/vulsio/go-cpe-dictionary/models"
	gormschema "gorm.io/gorm/schema"
)

// names are the table and columns of upstream's CategorizedCpe that our own
// reads use: the commit check in ingest (design D3) and serve's narrow reads
// (design D5). They are checked on every go-cpe bump (TestCpeTableName,
// TestReadsMatchUpstream).
type names struct {
	table, id, fetchType, title, uri, fs, vendor, product, deprecated string
}

// tableNames names them from upstream's model type, with GORM's default
// naming strategy, the one upstream's OpenDB uses at v0.10.0.
var tableNames = sync.OnceValues(func() (names, error) {
	s, err := gormschema.Parse(&models.CategorizedCpe{}, &sync.Map{}, gormschema.NamingStrategy{})
	if err != nil {
		return names{}, fmt.Errorf("name the cpe table: %w", err)
	}
	column := func(field string) (string, error) {
		f := s.LookUpField(field)
		if f == nil || f.DBName == "" {
			return "", fmt.Errorf("upstream's CategorizedCpe has no column for %s", field)
		}
		return f.DBName, nil
	}
	n := names{table: s.Table}
	for _, c := range []struct {
		field string
		dst   *string
	}{
		{"ID", &n.id},
		{"FetchType", &n.fetchType},
		{"Title", &n.title},
		{"CpeURI", &n.uri},
		{"CpeFS", &n.fs},
		{"Vendor", &n.vendor},
		{"Product", &n.product},
		{"Deprecated", &n.deprecated},
	} {
		if *c.dst, err = column(c.field); err != nil {
			return names{}, err
		}
	}
	return n, nil
})
