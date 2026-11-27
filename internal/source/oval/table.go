package oval

import (
	"fmt"
	"sync"

	"github.com/vulsio/goval-dictionary/models"
	gormschema "gorm.io/gorm/schema"
)

// names are the tables and columns of goval's models that our own SQL
// uses: Debian's advisories (debian_advisories.go; design D9, owner decision
// O4 a), the matching definitions of listOvalByPackage's pages (pages.go;
// design D16, O9) and of listOvalByCve (pages.go; fix-oval-read-consistency
// D2, O1 a), and ingest's delete of the components a reload leaves behind
// (load.go; fix-oval-read-consistency D6, O2 A). They are checked on every
// goval bump (TestOvalTableNames, TestDebianAdvisoriesMatchUpstream,
// TestPackagePagesMatchUpstream, TestCveLookupMatchesUpstream,
// TestReloadOrphans).
type names struct {
	roots, rootID, family, osVersion                      string
	definitions, definitionRowID, definitionRoot, defID   string
	debians, debianDefinition, dsa                        string
	advisories, advisoryID, advisoryDefinition            string
	cves, cveAdvisory, cveID                              string
	packages, packageDefinition, packageName, packageArch string
	resolutions, resolutionID                             string
	components, componentResolution                       string
}

// tableNames names them from goval's model types, with GORM's default
// naming strategy, the one goval's OpenDB uses at v0.15.3.
var tableNames = sync.OnceValues(func() (names, error) {
	cache := &sync.Map{}
	var n names
	for _, m := range []struct {
		model   any
		table   *string
		columns map[string]*string
	}{
		{&models.Root{}, &n.roots, map[string]*string{"ID": &n.rootID, "Family": &n.family, "OSVersion": &n.osVersion}},
		{&models.Definition{}, &n.definitions, map[string]*string{"ID": &n.definitionRowID, "RootID": &n.definitionRoot, "DefinitionID": &n.defID}},
		{&models.Package{}, &n.packages, map[string]*string{"DefinitionID": &n.packageDefinition, "Name": &n.packageName, "Arch": &n.packageArch}},
		{&models.Debian{}, &n.debians, map[string]*string{"DefinitionID": &n.debianDefinition, "DSA": &n.dsa}},
		{&models.Advisory{}, &n.advisories, map[string]*string{"ID": &n.advisoryID, "DefinitionID": &n.advisoryDefinition}},
		{&models.Cve{}, &n.cves, map[string]*string{"AdvisoryID": &n.cveAdvisory, "CveID": &n.cveID}},
		{&models.Resolution{}, &n.resolutions, map[string]*string{"ID": &n.resolutionID}},
		{&models.Component{}, &n.components, map[string]*string{"ResolutionID": &n.componentResolution}},
	} {
		s, err := gormschema.Parse(m.model, cache, gormschema.NamingStrategy{})
		if err != nil {
			return names{}, fmt.Errorf("name goval's %T table: %w", m.model, err)
		}
		*m.table = s.Table
		for field, dst := range m.columns {
			f := s.LookUpField(field)
			if f == nil || f.DBName == "" {
				return names{}, fmt.Errorf("goval's %T has no column for %s", m.model, field)
			}
			*dst = f.DBName
		}
	}
	return n, nil
})
