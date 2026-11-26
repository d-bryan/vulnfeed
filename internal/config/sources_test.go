package config

import (
	"strings"
	"testing"
	"time"
)

// cveFeeds lists every sources.cve switch with its default (06-ARCHITECTURE.md
// Configuration).
var cveFeeds = []struct {
	key  string
	on   bool
	read func(CVESource) bool
}{
	{"nvd", true, func(c CVESource) bool { return c.NVD }},
	{"vulncheck", true, func(c CVESource) bool { return c.VulnCheck }},
	{"euvd", true, func(c CVESource) bool { return c.EUVD }},
	{"cisco", true, func(c CVESource) bool { return c.Cisco }},
	{"paloalto", true, func(c CVESource) bool { return c.PaloAlto }},
	{"mitre", true, func(c CVESource) bool { return c.Mitre }},
	{"fortinet", true, func(c CVESource) bool { return c.Fortinet }},
	{"jvn", false, func(c CVESource) bool { return c.JVN }},
}

// clearCVEEnv keeps the developer's environment out of these tests.
func clearCVEEnv(t *testing.T) {
	t.Helper()
	for _, f := range cveFeeds {
		t.Setenv("VULNFEED_SOURCES_CVE_"+strings.ToUpper(f.key), "")
	}
	t.Setenv("VULNFEED_SOURCES_CVE_STALE_AFTER", "")
}

// Spec service-config, "CVE feed switches": defaults.
func TestCVESwitchDefaults(t *testing.T) {
	clearCVEEnv(t)
	cfg, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range cveFeeds {
		if got := f.read(cfg.Sources.CVE); got != f.on {
			t.Errorf("sources.cve.%s = %v, want %v", f.key, got, f.on)
		}
	}
}

// Spec service-config, "CVE feed switches": environment override.
func TestCVESwitchEnv(t *testing.T) {
	clearCVEEnv(t)
	t.Setenv("VULNFEED_SOURCES_CVE_JVN", "true")
	t.Setenv("VULNFEED_SOURCES_CVE_NVD", "false")
	cfg, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.Sources.CVE.JVN || cfg.Sources.CVE.NVD {
		t.Errorf("jvn = %v, nvd = %v; want true, false", cfg.Sources.CVE.JVN, cfg.Sources.CVE.NVD)
	}
}

// Spec service-config, "CVE feed switches": a file sets a switch.
func TestCVESwitchFile(t *testing.T) {
	clearCVEEnv(t)
	cfg, err := Load(writeFile(t, "sources:\n  cve:\n    cisco: false\n"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Sources.CVE.Cisco || !cfg.Sources.CVE.NVD {
		t.Errorf("cisco = %v, nvd = %v; want false, true", cfg.Sources.CVE.Cisco, cfg.Sources.CVE.NVD)
	}
}

// Spec service-config, "CVE feed switches": invalid switch (design D11).
// viper's own GetBool would read "maybe" as false.
func TestCVESwitchInvalid(t *testing.T) {
	t.Run("file", func(t *testing.T) {
		clearCVEEnv(t)
		_, err := Load(writeFile(t, "sources:\n  cve:\n    nvd: maybe\n"))
		if err == nil || !strings.Contains(err.Error(), "sources.cve.nvd") {
			t.Fatalf("error = %v, want one naming sources.cve.nvd", err)
		}
	})
	t.Run("env", func(t *testing.T) {
		clearCVEEnv(t)
		t.Setenv("VULNFEED_SOURCES_CVE_NVD", "maybe")
		_, err := Load("")
		if err == nil || !strings.Contains(err.Error(), "sources.cve.nvd") {
			t.Fatalf("error = %v, want one naming sources.cve.nvd", err)
		}
	})
}

// An unknown key under sources.cve is rejected, like any unknown key.
func TestCVEUnknownKey(t *testing.T) {
	clearCVEEnv(t)
	_, err := Load(writeFile(t, "sources:\n  cve:\n    nvdd: true\n"))
	if err == nil || !strings.Contains(err.Error(), "nvdd") {
		t.Fatalf("error = %v, want one naming nvdd", err)
	}
}

// Spec service-config, "CVE stale threshold setting": not given.
func TestCVEStaleAfterUnset(t *testing.T) {
	clearCVEEnv(t)
	cfg, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Sources.CVE.StaleAfter != 0 {
		t.Errorf("sources.cve.stale_after = %v, want 0 (use the global value)", cfg.Sources.CVE.StaleAfter)
	}
}

// Spec service-config, "CVE stale threshold setting": given, in a file and
// in the environment.
func TestCVEStaleAfterSet(t *testing.T) {
	t.Run("file", func(t *testing.T) {
		clearCVEEnv(t)
		cfg, err := Load(writeFile(t, "sources:\n  cve:\n    stale_after: 720h\n"))
		if err != nil {
			t.Fatal(err)
		}
		if cfg.Sources.CVE.StaleAfter != 720*time.Hour {
			t.Errorf("sources.cve.stale_after = %v, want 720h", cfg.Sources.CVE.StaleAfter)
		}
	})
	t.Run("env", func(t *testing.T) {
		clearCVEEnv(t)
		t.Setenv("VULNFEED_SOURCES_CVE_STALE_AFTER", "720h")
		cfg, err := Load("")
		if err != nil {
			t.Fatal(err)
		}
		if cfg.Sources.CVE.StaleAfter != 720*time.Hour {
			t.Errorf("sources.cve.stale_after = %v, want 720h", cfg.Sources.CVE.StaleAfter)
		}
	})
}

// Spec service-config, "CVE stale threshold setting": invalid duration.
func TestCVEStaleAfterInvalid(t *testing.T) {
	for _, v := range []string{"0s", "soon"} {
		t.Run(v, func(t *testing.T) {
			clearCVEEnv(t)
			_, err := Load(writeFile(t, "sources:\n  cve:\n    stale_after: "+v+"\n"))
			if err == nil || !strings.Contains(err.Error(), "sources.cve.stale_after") {
				t.Fatalf("error = %v, want one naming sources.cve.stale_after", err)
			}
		})
	}
}

// cpeFeeds lists every sources.cpe switch with its default (06-ARCHITECTURE.md
// Configuration; add-cpe-module design D11).
var cpeFeeds = []struct {
	key  string
	on   bool
	read func(CPESource) bool
}{
	{"nvd", true, func(c CPESource) bool { return c.NVD }},
	{"vuls", true, func(c CPESource) bool { return c.Vuls }},
	{"jvn", false, func(c CPESource) bool { return c.JVN }},
}

// clearCPEEnv keeps the developer's environment out of these tests.
func clearCPEEnv(t *testing.T) {
	t.Helper()
	for _, f := range cpeFeeds {
		t.Setenv("VULNFEED_SOURCES_CPE_"+strings.ToUpper(f.key), "")
	}
	t.Setenv("VULNFEED_SOURCES_CPE_STALE_AFTER", "")
}

// Spec service-config, "CPE feed switches": defaults.
func TestCPESwitchDefaults(t *testing.T) {
	clearCPEEnv(t)
	cfg, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range cpeFeeds {
		if got := f.read(cfg.Sources.CPE); got != f.on {
			t.Errorf("sources.cpe.%s = %v, want %v", f.key, got, f.on)
		}
	}
}

// Spec service-config, "CPE feed switches": environment override.
func TestCPESwitchEnv(t *testing.T) {
	clearCPEEnv(t)
	t.Setenv("VULNFEED_SOURCES_CPE_JVN", "true")
	cfg, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.Sources.CPE.JVN || !cfg.Sources.CPE.NVD || !cfg.Sources.CPE.Vuls {
		t.Errorf("sources.cpe = %+v, want every feed on", cfg.Sources.CPE)
	}
}

// Spec service-config, "CPE feed switches": a file sets a switch.
func TestCPESwitchFile(t *testing.T) {
	clearCPEEnv(t)
	cfg, err := Load(writeFile(t, "sources:\n  cpe:\n    vuls: false\n"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Sources.CPE.Vuls || !cfg.Sources.CPE.NVD {
		t.Errorf("vuls = %v, nvd = %v; want false, true", cfg.Sources.CPE.Vuls, cfg.Sources.CPE.NVD)
	}
}

// Spec service-config, "CPE feed switches": invalid switch.
func TestCPESwitchInvalid(t *testing.T) {
	t.Run("file", func(t *testing.T) {
		clearCPEEnv(t)
		_, err := Load(writeFile(t, "sources:\n  cpe:\n    vuls: maybe\n"))
		if err == nil || !strings.Contains(err.Error(), "sources.cpe.vuls") {
			t.Fatalf("error = %v, want one naming sources.cpe.vuls", err)
		}
	})
	t.Run("env", func(t *testing.T) {
		clearCPEEnv(t)
		t.Setenv("VULNFEED_SOURCES_CPE_VULS", "maybe")
		_, err := Load("")
		if err == nil || !strings.Contains(err.Error(), "sources.cpe.vuls") {
			t.Fatalf("error = %v, want one naming sources.cpe.vuls", err)
		}
	})
}

// Spec service-config, "CPE stale threshold setting": not given.
func TestCPEStaleAfterUnset(t *testing.T) {
	clearCPEEnv(t)
	cfg, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Sources.CPE.StaleAfter != 0 {
		t.Errorf("sources.cpe.stale_after = %v, want 0 (use the global value)", cfg.Sources.CPE.StaleAfter)
	}
}

// Spec service-config, "CPE stale threshold setting": given, in a file and
// in the environment.
func TestCPEStaleAfterSet(t *testing.T) {
	t.Run("file", func(t *testing.T) {
		clearCPEEnv(t)
		cfg, err := Load(writeFile(t, "sources:\n  cpe:\n    stale_after: 720h\n"))
		if err != nil {
			t.Fatal(err)
		}
		if cfg.Sources.CPE.StaleAfter != 720*time.Hour {
			t.Errorf("sources.cpe.stale_after = %v, want 720h", cfg.Sources.CPE.StaleAfter)
		}
	})
	t.Run("env", func(t *testing.T) {
		clearCPEEnv(t)
		t.Setenv("VULNFEED_SOURCES_CPE_STALE_AFTER", "720h")
		cfg, err := Load("")
		if err != nil {
			t.Fatal(err)
		}
		if cfg.Sources.CPE.StaleAfter != 720*time.Hour {
			t.Errorf("sources.cpe.stale_after = %v, want 720h", cfg.Sources.CPE.StaleAfter)
		}
	})
}

// Spec service-config, "CPE stale threshold setting": invalid duration.
func TestCPEStaleAfterInvalid(t *testing.T) {
	for _, v := range []string{"0s", "soon"} {
		t.Run(v, func(t *testing.T) {
			clearCPEEnv(t)
			_, err := Load(writeFile(t, "sources:\n  cpe:\n    stale_after: "+v+"\n"))
			if err == nil || !strings.Contains(err.Error(), "sources.cpe.stale_after") {
				t.Fatalf("error = %v, want one naming sources.cpe.stale_after", err)
			}
		})
	}
}

// clearMSRCEnv keeps the developer's environment out of these tests.
func clearMSRCEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{"ENABLED", "REF", "STALE_AFTER"} {
		t.Setenv("VULNFEED_SOURCES_MSRC_"+k, "")
	}
}

// Spec service-config, "MSRC source switch", "MSRC data ref setting" and
// "MSRC stale threshold setting": defaults.
func TestMSRCDefaults(t *testing.T) {
	clearMSRCEnv(t)
	cfg, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	m := cfg.Sources.MSRC
	if !m.Enabled || m.Ref != DefaultMSRCRef || m.StaleAfter != 0 {
		t.Errorf("sources.msrc = %+v, want enabled, ref %q, no stale_after", m, DefaultMSRCRef)
	}
	if DefaultMSRCRef != "main" {
		t.Errorf("DefaultMSRCRef = %q, want main (owner decision O1)", DefaultMSRCRef)
	}
}

// Spec service-config, "MSRC source switch": environment override; "MSRC
// data ref setting": commit pin.
func TestMSRCEnv(t *testing.T) {
	clearMSRCEnv(t)
	const sha = "eaf98924d2a791efbf172a16fdf88bf20919e413"
	t.Setenv("VULNFEED_SOURCES_MSRC_ENABLED", "false")
	t.Setenv("VULNFEED_SOURCES_MSRC_REF", sha)
	t.Setenv("VULNFEED_SOURCES_MSRC_STALE_AFTER", "48h")
	cfg, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	m := cfg.Sources.MSRC
	if m.Enabled || m.Ref != sha || m.StaleAfter != 48*time.Hour {
		t.Errorf("sources.msrc = %+v, want disabled, ref %s, stale_after 48h", m, sha)
	}
}

// The file form of the three settings.
func TestMSRCFile(t *testing.T) {
	clearMSRCEnv(t)
	cfg, err := Load(writeFile(t, "sources:\n  msrc:\n    enabled: false\n    ref: release/v1.2_x\n    stale_after: 72h\n"))
	if err != nil {
		t.Fatal(err)
	}
	m := cfg.Sources.MSRC
	if m.Enabled || m.Ref != "release/v1.2_x" || m.StaleAfter != 72*time.Hour {
		t.Errorf("sources.msrc = %+v, want disabled, ref release/v1.2_x, stale_after 72h", m)
	}
}

// Spec service-config, "MSRC source switch": invalid switch; "MSRC data ref
// setting": invalid ref; "MSRC stale threshold setting": invalid duration.
func TestMSRCInvalid(t *testing.T) {
	for _, tc := range []struct{ key, env, value string }{
		{"sources.msrc.enabled", "ENABLED", "maybe"},
		{"sources.msrc.ref", "REF", "../main"},
		{"sources.msrc.ref", "REF", "main?x=1"},
		{"sources.msrc.ref", "REF", "-x"},
		{"sources.msrc.ref", "REF", "/main"},
		{"sources.msrc.ref", "REF", "a..b"},
		{"sources.msrc.ref", "REF", "main x"},
		{"sources.msrc.ref", "REF", "main%2F"},
		{"sources.msrc.ref", "REF", strings.Repeat("a", 101)},
		{"sources.msrc.stale_after", "STALE_AFTER", "0s"},
	} {
		t.Run(tc.key+"="+tc.value, func(t *testing.T) {
			clearMSRCEnv(t)
			t.Setenv("VULNFEED_SOURCES_MSRC_"+tc.env, tc.value)
			_, err := Load("")
			if err == nil || !strings.Contains(err.Error(), tc.key) {
				t.Fatalf("error = %v, want one naming %s", err, tc.key)
			}
		})
	}
	// An empty ref is set in the file: an empty environment variable reads
	// as unset.
	t.Run("empty ref", func(t *testing.T) {
		clearMSRCEnv(t)
		_, err := Load(writeFile(t, "sources:\n  msrc:\n    ref: \"\"\n"))
		if err == nil || !strings.Contains(err.Error(), "sources.msrc.ref") {
			t.Fatalf("error = %v, want one naming sources.msrc.ref", err)
		}
	})
	t.Run("100 characters accepted", func(t *testing.T) {
		clearMSRCEnv(t)
		t.Setenv("VULNFEED_SOURCES_MSRC_REF", strings.Repeat("a", 100))
		if _, err := Load(""); err != nil {
			t.Fatalf("a 100-character ref: %v", err)
		}
	})
}
