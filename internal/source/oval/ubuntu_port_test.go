package oval

import (
	"path/filepath"
	"testing"
)

// ubuntuPortHashes are the SHA-256 sums of the upstream declarations
// ubuntu.go copies, from goval-dictionary's models/ubuntu at the pinned
// version, hashed as fedoraPortHashes are.
//
// On a goval bump this test fails when any of them changed. Review the
// upstream diff (goval may then recognise Canonical's current phrasing
// itself), carry it into ubuntu.go, then update the sums here (design D15).
var ubuntuPortHashes = map[string]string{
	// ubuntu.go
	"ConvertToModel":     "3be67725d4fba2104f6949cae123d606d6445935c95d0d6383ecd4672c7f9e0a",
	"rePkgComment":       "dcf744a0a5bceebbb3f2bc260b272860736cecacb9ed14e4c9c111da71ac2dd6",
	"parseObjects":       "2b4954be96d285cf2eba1773d013b1dc93b24decf742fc90d789896f5a8e377b",
	"parseStates":        "c727ae7b56f44ff8fc3a642106d0b240c9cf06faf0e9a298924bae90d3b467de",
	"parseTests":         "2b0fe80f047e2181723f39a135c52116f2ed01c5f492339e80a75802b4e05f9c",
	"followTestRefs":     "2cf5d1c1f8a6d38e4105bce22177fa8520c6206f6e49ef63758d54370dbad518",
	"parseDefinitions":   "200c845d246370d226d6096743a6c4eb01dc3ffbfedebd498869436df5171d92",
	"collectUbuntuPacks": "6ca4a5be493b9b8d5fad628245a31a499eaf99152b5e3b073be7558507dde4d8",
	"walkCriterion":      "ff342d91adb31f17dabe71fa016814c83f721a048f1c081539eeb2d9b725b3b2",
	// types.go
	"dpkgInfoTest": "c3b409f5751ac8eb34df48b93efc0fe5892fe9d63b3b353172d091cc600bd173",
}

// Design D15 (owner decision O8): the port is held to upstream's
// models/ubuntu at the pinned version.
func TestUbuntuPortMatchesUpstream(t *testing.T) {
	checkPort(t, upstreamDecls(t, filepath.Join(upstreamDir(t), "models", "ubuntu"), "ubuntu.go", "types.go"), ubuntuPortHashes, "ubuntu.go", "ubuntuPortHashes")
}
