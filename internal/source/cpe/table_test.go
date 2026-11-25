package cpe

import "testing"

// Design D3 and D5: the table and columns our reads and the commit check use
// resolve from upstream's model with GORM's default naming.
func TestCpeTableName(t *testing.T) {
	n, err := tableNames()
	if err != nil {
		t.Fatal(err)
	}
	want := names{
		table: "categorized_cpes", id: "id", fetchType: "fetch_type",
		title: "title", uri: "cpe_uri", fs: "cpe_fs",
		vendor: "vendor", product: "product", deprecated: "deprecated",
	}
	if n != want {
		t.Errorf("names = %+v, want %+v", n, want)
	}
}
