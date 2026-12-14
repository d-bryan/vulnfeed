package main

import (
	"encoding/json"
	"log/slog"
	"runtime/debug"

	"github.com/spf13/cobra"

	"github.com/d-bryan/vulnfeed/server/internal/buildinfo"
)

// upstreamModules names the four embedded upstreams by the short name the
// version report uses.
var upstreamModules = map[string]string{
	"go-cve-dictionary": "github.com/vulsio/go-cve-dictionary",
	"go-cpe-dictionary": "github.com/vulsio/go-cpe-dictionary",
	"goval-dictionary":  "github.com/vulsio/goval-dictionary",
	"windows-vuln-feed": "github.com/vulsio/windows-vuln-feed",
}

// versionReport is what `vulnfeed version` prints (spec service-cli,
// "Version reports the build"; add-goreleaser design D3).
type versionReport struct {
	Version   string            `json:"version"`
	Revision  string            `json:"revision"`
	Modified  bool              `json:"modified"`
	Go        string            `json:"go"`
	Upstreams map[string]string `json:"upstreams"`
}

// newVersionReport builds the report from build info as
// debug.ReadBuildInfo returns it. The version is buildinfo.VersionIn's: the
// -ldflags -X value the release and snapshot builds set, else the module
// version of a go install, else a 0.0.0-snapshot fallback. Go's own VCS
// stamping is no source: it leaves "(devel)" when go.mod is not at the
// repository root.
func newVersionReport(info *debug.BuildInfo, ok bool) versionReport {
	r := versionReport{
		Version:   buildinfo.VersionIn(info, ok),
		Go:        buildinfo.Unknown,
		Upstreams: make(map[string]string, len(upstreamModules)),
	}
	for name, path := range upstreamModules {
		r.Upstreams[name] = buildinfo.ModuleVersionIn(info, ok, path)
	}
	if !ok || info == nil {
		return r
	}
	r.Go = info.GoVersion
	for _, s := range info.Settings {
		switch s.Key {
		case "vcs.revision":
			r.Revision = s.Value
		case "vcs.modified":
			r.Modified = s.Value == "true"
		}
	}
	return r
}

// codeVersion is the version `vulnfeed version` reports. ingest records it in
// each published generation, so a generation names the build that wrote it.
func codeVersion() string {
	info, ok := debug.ReadBuildInfo()
	return newVersionReport(info, ok).Version
}

// newVersionCmd prints the build's version report as one JSON line on
// standard output. It reads no configuration and opens no database.
func newVersionCmd(_ *slog.Logger) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the version of this build and of the embedded upstreams",
		Args:  noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			info, ok := debug.ReadBuildInfo()
			return json.NewEncoder(cmd.OutOrStdout()).Encode(newVersionReport(info, ok))
		},
	}
}
