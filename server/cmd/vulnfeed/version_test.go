package main

import (
	"encoding/json"
	"runtime/debug"
	"strings"
	"testing"

	"github.com/d-bryan/vulnfeed/server/internal/buildinfo"
)

func testBuildInfo(version string, settings map[string]string) *debug.BuildInfo {
	info := &debug.BuildInfo{
		GoVersion: "go1.27.4",
		Main:      debug.Module{Path: "github.com/d-bryan/vulnfeed/server", Version: version},
		Deps: []*debug.Module{
			{Path: "github.com/vulsio/go-cve-dictionary", Version: "v0.16.2"},
			{Path: "github.com/vulsio/go-cpe-dictionary", Version: "v0.10.0"},
			{Path: "github.com/vulsio/goval-dictionary", Version: "v0.15.3"},
			{Path: "github.com/vulsio/windows-vuln-feed", Version: "v0.0.0-20261125090156-eaf98924d2a7"},
		},
	}
	for k, v := range settings {
		info.Settings = append(info.Settings, debug.BuildSetting{Key: k, Value: v})
	}
	return info
}

// Spec service-cli, "Version reports the build": a release build, a dirty
// build, a build without VCS information, and no build information at all.
func TestVersionReport(t *testing.T) {
	upstreams := map[string]string{
		"go-cve-dictionary": "v0.16.2",
		"go-cpe-dictionary": "v0.10.0",
		"goval-dictionary":  "v0.15.3",
		"windows-vuln-feed": "v0.0.0-20261125090156-eaf98924d2a7",
	}
	tests := []struct {
		name string
		info *debug.BuildInfo
		ok   bool
		want versionReport
	}{
		{
			name: "tagged, clean",
			info: testBuildInfo("v0.1.0", map[string]string{"vcs.revision": "4c21f38aaaa", "vcs.modified": "false"}),
			ok:   true,
			want: versionReport{Version: "0.1.0", Revision: "4c21f38aaaa", Modified: false, Go: "go1.27.4", Upstreams: upstreams},
		},
		{
			name: "dirty",
			info: testBuildInfo("v0.1.1-0.20261127120000-4c21f38aaaa+dirty", map[string]string{"vcs.revision": "4c21f38aaaa", "vcs.modified": "true"}),
			ok:   true,
			want: versionReport{Version: "0.1.1-0.20261127120000-4c21f38aaaa+dirty", Revision: "4c21f38aaaa", Modified: true, Go: "go1.27.4", Upstreams: upstreams},
		},
		{
			name: "no VCS information",
			info: testBuildInfo("(devel)", nil),
			ok:   true,
			want: versionReport{Version: "0.0.0-snapshot", Revision: "", Modified: false, Go: "go1.27.4", Upstreams: upstreams},
		},
		{
			// A local build in the monorepo: go.mod is not at the repository
			// root, so Go stamps the revision but leaves "(devel)".
			name: "devel with a revision",
			info: testBuildInfo("(devel)", map[string]string{"vcs.revision": "4c21f38aaaa0123456789", "vcs.modified": "true"}),
			ok:   true,
			want: versionReport{Version: "0.0.0-snapshot+4c21f38aaaa0.dirty", Revision: "4c21f38aaaa0123456789", Modified: true, Go: "go1.27.4", Upstreams: upstreams},
		},
		{
			name: "no build information",
			info: nil,
			ok:   false,
			want: versionReport{
				Version: "0.0.0-snapshot", Go: buildinfo.Unknown,
				Upstreams: map[string]string{
					"go-cve-dictionary": buildinfo.Unknown, "go-cpe-dictionary": buildinfo.Unknown,
					"goval-dictionary": buildinfo.Unknown, "windows-vuln-feed": buildinfo.Unknown,
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := newVersionReport(tt.info, tt.ok)
			gotJSON, _ := json.Marshal(got)
			wantJSON, _ := json.Marshal(tt.want)
			if string(gotJSON) != string(wantJSON) {
				t.Errorf("report = %s, want %s", gotJSON, wantJSON)
			}
		})
	}
}

// Spec service-cli, "Version reports the build": no configuration needed; one
// JSON object on standard output, nothing on standard error.
func TestVersionCommand(t *testing.T) {
	// A config path that does not exist would fail serve and ingest.
	code, stdout, stderr := runCLI(t, "version", "--config", "/nonexistent/vulnfeed.yaml")
	if code != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr %q)", code, stderr)
	}
	if stderr != "" {
		t.Errorf("stderr = %q, want nothing", stderr)
	}
	if strings.Count(strings.TrimSpace(stdout), "\n") != 0 {
		t.Errorf("stdout is not one line: %q", stdout)
	}
	var r versionReport
	if err := json.Unmarshal([]byte(stdout), &r); err != nil {
		t.Fatalf("stdout is not a JSON object: %v: %q", err, stdout)
	}
	if r.Version == "" || r.Version == "(devel)" || r.Go == "" || len(r.Upstreams) != 4 {
		t.Errorf("report %+v lacks a version, the Go version or the four upstreams", r)
	}
}

// Spec service-cli, "Version reports the build": positional arguments are a
// usage error, like every other subcommand's.
func TestVersionRejectsArgs(t *testing.T) {
	if code, _, _ := runCLI(t, "version", "extra"); code != exitUsage {
		t.Errorf("exit code = %d, want %d", code, exitUsage)
	}
}
