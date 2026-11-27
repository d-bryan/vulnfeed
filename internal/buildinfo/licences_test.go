package buildinfo

import (
	"crypto/sha1" //nolint:gosec // G505: git names a blob by its SHA-1; this is an identity check, not security
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// harden-deployment-config design D7 (CR-045; CON-004): third_party/ holds
// each upstream's LICENSE, unchanged, and a README naming the version go.mod
// pins. The LICENSE must be the upstream blob, whose git SHA-1 is recorded
// here (checked at the pinned refs with the contents API: the tag, or for
// windows-vuln-feed the commit of its pseudo-version). On an upstream bump the
// README check fails until the licence has been checked again.
func TestThirdPartyLicences(t *testing.T) {
	root := filepath.Join("..", "..")
	gomod, err := os.ReadFile(filepath.Join(root, "go.mod")) //nolint:gosec // G304: a fixed path in this repository
	if err != nil {
		t.Fatal(err)
	}
	for _, up := range []struct{ module, dir, blob string }{
		{"github.com/vulsio/go-cve-dictionary", "go-cve-dictionary", "39b8a5580fdae008b6526be96b9b46bd07badee3"},
		{"github.com/vulsio/go-cpe-dictionary", "go-cpe-dictionary", "39b8a5580fdae008b6526be96b9b46bd07badee3"},
		{"github.com/vulsio/goval-dictionary", "goval-dictionary", "8dada3edaf50dbc082c9a125058f25def75e625a"},
		{"github.com/vulsio/windows-vuln-feed", "windows-vuln-feed", "3827b0031fea5083c5b142829c878ad7c45723a7"},
	} {
		t.Run(up.dir, func(t *testing.T) {
			dir := filepath.Join(root, "third_party", up.dir)

			licence, err := os.ReadFile(filepath.Join(dir, "LICENSE")) //nolint:gosec // G304: a fixed folder of this repository
			if err != nil {
				t.Fatal(err)
			}
			h := sha1.New() //nolint:gosec // G401: see the import
			_, _ = fmt.Fprintf(h, "blob %d\x00", len(licence))
			h.Write(licence)
			if got := hex.EncodeToString(h.Sum(nil)); got != up.blob {
				t.Errorf("third_party/%s/LICENSE has git blob %s, want upstream's %s", up.dir, got, up.blob)
			}

			m := regexp.MustCompile(regexp.QuoteMeta(up.module) + ` (v\S+)`).FindSubmatch(gomod)
			if m == nil {
				t.Fatalf("go.mod does not require %s", up.module)
			}
			readme, err := os.ReadFile(filepath.Join(dir, "README.md")) //nolint:gosec // G304: a fixed folder of this repository
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(readme), string(m[1])) {
				t.Errorf("third_party/%s/README.md does not name %s, the version in go.mod; check the licence again", up.dir, m[1])
			}
		})
	}
}
