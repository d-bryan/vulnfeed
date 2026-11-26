package oval

import "testing"

// Design D9 (owner decision O4 a): the tables and columns of the Debian
// advisory read resolve from goval's models with GORM's default naming.
func TestOvalTableNames(t *testing.T) {
	n, err := tableNames()
	if err != nil {
		t.Fatal(err)
	}
	want := names{
		roots: "roots", rootID: "id", family: "family", osVersion: "os_version",
		definitions: "definitions", definitionRowID: "id", definitionRoot: "root_id", defID: "definition_id",
		packages: "packages", packageDefinition: "definition_id", packageName: "name", packageArch: "arch",
		debians: "debians", debianDefinition: "definition_id", dsa: "dsa",
		advisories: "advisories", advisoryID: "id", advisoryDefinition: "definition_id",
		cves: "cves", cveAdvisory: "advisory_id", cveID: "cve_id",
	}
	if n != want {
		t.Errorf("names = %+v\nwant %+v", n, want)
	}
}
