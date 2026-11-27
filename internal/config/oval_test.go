package config

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

// ovalLists lists every sources.oval release list with its default
// (06-ARCHITECTURE.md Configuration; add-oval-module design D12).
var ovalLists = []struct {
	key  string
	env  string
	def  []string
	read func(OVALSource) []string
}{
	{"debian", "DEBIAN", []string{"13", "12"}, func(o OVALSource) []string { return o.Debian }},
	{"ubuntu", "UBUNTU", []string{"24.04", "22.04"}, func(o OVALSource) []string { return o.Ubuntu }},
	{"alpine", "ALPINE", []string{"3.24", "3.23"}, func(o OVALSource) []string { return o.Alpine }},
	{"redhat", "REDHAT", []string{"9", "8"}, func(o OVALSource) []string { return o.RedHat }},
	{"oracle", "ORACLE", []string{"10", "9"}, func(o OVALSource) []string { return o.Oracle }},
	{"amazon", "AMAZON", []string{"2023", "2"}, func(o OVALSource) []string { return o.Amazon }},
	{"fedora", "FEDORA", []string{"45", "44"}, func(o OVALSource) []string { return o.Fedora }},
	{"suse.suse-enterprise-server", "SUSE_SUSE_ENTERPRISE_SERVER", []string{"15", "12"}, func(o OVALSource) []string { return o.SUSE.SUSEEnterpriseServer }},
	{"suse.opensuse-leap", "SUSE_OPENSUSE_LEAP", []string{"16.0", "15.6"}, func(o OVALSource) []string { return o.SUSE.OpenSUSELeap }},
}

// clearOVALEnv keeps the developer's environment out of these tests. viper
// treats an empty variable as unset.
func clearOVALEnv(t *testing.T) {
	t.Helper()
	for _, l := range ovalLists {
		t.Setenv("VULNFEED_SOURCES_OVAL_"+l.env, "")
	}
	t.Setenv("VULNFEED_SOURCES_OVAL_STALE_AFTER", "")
}

// Spec service-config, "OVAL release lists": scenario "Defaults".
func TestOVALDefaults(t *testing.T) {
	clearOVALEnv(t)
	cfg, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range ovalLists {
		if got := l.read(cfg.Sources.OVAL); !reflect.DeepEqual(got, l.def) {
			t.Errorf("sources.oval.%s = %q, want %q", l.key, got, l.def)
		}
	}
}

// Spec service-config, "OVAL release lists": scenario "Family turned off in
// the file".
func TestOVALFamilyOffInFile(t *testing.T) {
	clearOVALEnv(t)
	cfg, err := Load(writeFile(t, "sources:\n  oval:\n    fedora: []\n"))
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range ovalLists {
		want := l.def
		if l.key == "fedora" {
			want = []string{}
		}
		if got := l.read(cfg.Sources.OVAL); len(got) != len(want) || (len(want) > 0 && !reflect.DeepEqual(got, want)) {
			t.Errorf("sources.oval.%s = %q, want %q", l.key, got, want)
		}
	}
}

// A file may list releases quoted or as YAML integers; both are strings.
func TestOVALFileList(t *testing.T) {
	clearOVALEnv(t)
	cfg, err := Load(writeFile(t, "sources:\n  oval:\n    debian: [13]\n    ubuntu: [\"24.04\"]\n    suse:\n      opensuse-leap: [\"16.0\"]\n"))
	if err != nil {
		t.Fatal(err)
	}
	o := cfg.Sources.OVAL
	if !reflect.DeepEqual(o.Debian, []string{"13"}) || !reflect.DeepEqual(o.Ubuntu, []string{"24.04"}) ||
		!reflect.DeepEqual(o.SUSE.OpenSUSELeap, []string{"16.0"}) || !reflect.DeepEqual(o.SUSE.SUSEEnterpriseServer, []string{"15", "12"}) {
		t.Errorf("sources.oval = %+v", o)
	}
}

// Spec service-config, "OVAL release lists": scenario "Environment
// override", and a comma-separated list.
func TestOVALEnvList(t *testing.T) {
	for value, want := range map[string][]string{
		"24.04":       {"24.04"},
		"24.04,22.04": {"24.04", "22.04"},
	} {
		t.Run(value, func(t *testing.T) {
			clearOVALEnv(t)
			t.Setenv("VULNFEED_SOURCES_OVAL_UBUNTU", value)
			cfg, err := Load("")
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(cfg.Sources.OVAL.Ubuntu, want) {
				t.Errorf("sources.oval.ubuntu = %q, want %q", cfg.Sources.OVAL.Ubuntu, want)
			}
			if !reflect.DeepEqual(cfg.Sources.OVAL.Debian, []string{"13", "12"}) {
				t.Errorf("sources.oval.debian = %q, want the default", cfg.Sources.OVAL.Debian)
			}
		})
	}
}

// Spec service-config, "OVAL release lists": scenario "SUSE list from the
// environment".
func TestOVALSuseEnv(t *testing.T) {
	clearOVALEnv(t)
	t.Setenv("VULNFEED_SOURCES_OVAL_SUSE_SUSE_ENTERPRISE_SERVER", "15")
	cfg, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	if got := cfg.Sources.OVAL.SUSE.SUSEEnterpriseServer; !reflect.DeepEqual(got, []string{"15"}) {
		t.Errorf("sources.oval.suse.suse-enterprise-server = %q, want [15]", got)
	}
	if got := cfg.Sources.OVAL.SUSE.OpenSUSELeap; !reflect.DeepEqual(got, []string{"16.0", "15.6"}) {
		t.Errorf("sources.oval.suse.opensuse-leap = %q, want the default", got)
	}
}

// Spec service-config, "Environment variable names": scenario "Key with a
// hyphen", and "Listen address variable" unchanged.
func TestEnvNameHyphen(t *testing.T) {
	clearOVALEnv(t)
	t.Setenv("VULNFEED_SOURCES_OVAL_SUSE_OPENSUSE_LEAP", "16.0")
	t.Setenv("VULNFEED_SERVER_LISTEN", "127.0.0.1:9090")
	cfg, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	if got := cfg.Sources.OVAL.SUSE.OpenSUSELeap; !reflect.DeepEqual(got, []string{"16.0"}) {
		t.Errorf("sources.oval.suse.opensuse-leap = %q, want [16.0]", got)
	}
	if cfg.Server.Listen != "127.0.0.1:9090" {
		t.Errorf("server.listen = %q, want 127.0.0.1:9090", cfg.Server.Listen)
	}
}

// Spec service-config, "OVAL release lists": scenario "Invalid release", in
// a file and in the environment. A YAML float is rejected too: 3.20 would
// otherwise decode as "3.2".
func TestOVALInvalidRelease(t *testing.T) {
	for _, bad := range []string{"bookworm", "../12", "1.2.3", " 12", ""} {
		t.Run("file "+bad, func(t *testing.T) {
			clearOVALEnv(t)
			_, err := Load(writeFile(t, "sources:\n  oval:\n    debian: [\""+bad+"\"]\n"))
			if err == nil || !strings.Contains(err.Error(), "sources.oval.debian") {
				t.Fatalf("error = %v, want one naming sources.oval.debian", err)
			}
		})
	}
	for _, bad := range []string{"bookworm", "../12", "1.2.3", " 12", "12,", "12, 11"} {
		t.Run("env "+bad, func(t *testing.T) {
			clearOVALEnv(t)
			t.Setenv("VULNFEED_SOURCES_OVAL_DEBIAN", bad)
			_, err := Load("")
			if err == nil || !strings.Contains(err.Error(), "sources.oval.debian") {
				t.Fatalf("error = %v, want one naming sources.oval.debian", err)
			}
		})
	}
	for _, body := range []string{
		"sources:\n  oval:\n    alpine: [3.20]\n",
		"sources:\n  oval:\n    alpine: [true]\n",
		"sources:\n  oval:\n    alpine: [[\"3.24\"]]\n",
	} {
		t.Run("file "+body, func(t *testing.T) {
			clearOVALEnv(t)
			_, err := Load(writeFile(t, body))
			if err == nil || !strings.Contains(err.Error(), "sources.oval.alpine") {
				t.Fatalf("error = %v, want one naming sources.oval.alpine", err)
			}
		})
	}
}

// Spec service-config, "OVAL release lists": scenario "Repeated release".
func TestOVALRepeatedRelease(t *testing.T) {
	clearOVALEnv(t)
	_, err := Load(writeFile(t, "sources:\n  oval:\n    alpine: [\"3.24\", \"3.24\"]\n"))
	if err == nil || !strings.Contains(err.Error(), "sources.oval.alpine") {
		t.Fatalf("error = %v, want one naming sources.oval.alpine", err)
	}
}

// Spec service-config, "OVAL release lists": scenario "Unknown family".
func TestOVALUnknownFamily(t *testing.T) {
	for body, name := range map[string]string{
		"sources:\n  oval:\n    gentoo: [\"1\"]\n":                                "gentoo",
		"sources:\n  oval:\n    suse:\n      suse-enterprise-desktop: [\"15\"]\n": "suse-enterprise-desktop",
	} {
		clearOVALEnv(t)
		_, err := Load(writeFile(t, body))
		if err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("%q: error = %v, want one naming %s", body, err, name)
		}
	}
}

// Spec service-config, "OVAL stale threshold setting": scenario "Not given".
func TestOVALStaleAfterUnset(t *testing.T) {
	clearOVALEnv(t)
	cfg, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Sources.OVAL.StaleAfter != 0 {
		t.Errorf("sources.oval.stale_after = %v, want 0 (use the global value)", cfg.Sources.OVAL.StaleAfter)
	}
}

// Spec service-config, "OVAL stale threshold setting": scenario "Given", in
// a file and in the environment.
func TestOVALStaleAfterSet(t *testing.T) {
	t.Run("file", func(t *testing.T) {
		clearOVALEnv(t)
		cfg, err := Load(writeFile(t, "sources:\n  oval:\n    stale_after: 48h\n"))
		if err != nil {
			t.Fatal(err)
		}
		if cfg.Sources.OVAL.StaleAfter != 48*time.Hour {
			t.Errorf("sources.oval.stale_after = %v, want 48h", cfg.Sources.OVAL.StaleAfter)
		}
	})
	t.Run("env", func(t *testing.T) {
		clearOVALEnv(t)
		t.Setenv("VULNFEED_SOURCES_OVAL_STALE_AFTER", "48h")
		cfg, err := Load("")
		if err != nil {
			t.Fatal(err)
		}
		if cfg.Sources.OVAL.StaleAfter != 48*time.Hour {
			t.Errorf("sources.oval.stale_after = %v, want 48h", cfg.Sources.OVAL.StaleAfter)
		}
	})
}

// Spec service-config, "OVAL stale threshold setting": scenario "Invalid
// duration".
func TestOVALStaleAfterInvalid(t *testing.T) {
	for _, bad := range []string{"-1h", "soon"} {
		t.Run(bad, func(t *testing.T) {
			clearOVALEnv(t)
			t.Setenv("VULNFEED_SOURCES_OVAL_STALE_AFTER", bad)
			_, err := Load("")
			if err == nil || !strings.Contains(err.Error(), "sources.oval.stale_after") {
				t.Fatalf("error = %v, want one naming sources.oval.stale_after", err)
			}
		})
	}
}

// Spec service-config, "Amazon Linux 1 is refused" (harden-ingest-fetch
// design D9, owner decision O4 a): scenarios "Amazon Linux 1 in the file",
// "Amazon Linux 1 from the environment" and "Other Amazon releases".
func TestOVALAmazonLinux1Refused(t *testing.T) {
	check := func(t *testing.T, err error) {
		t.Helper()
		for _, w := range []string{"sources.oval.amazon", `"1"`, "plain HTTP"} {
			if err == nil || !strings.Contains(err.Error(), w) {
				t.Errorf("error = %v, want one naming %s", err, w)
			}
		}
	}
	t.Run("file", func(t *testing.T) {
		clearOVALEnv(t)
		_, err := Load(writeFile(t, "sources:\n  oval:\n    amazon: [\"2023\", \"1\"]\n"))
		check(t, err)
	})
	t.Run("file, unquoted", func(t *testing.T) {
		clearOVALEnv(t)
		_, err := Load(writeFile(t, "sources:\n  oval:\n    amazon: [1]\n"))
		check(t, err)
	})
	t.Run("environment", func(t *testing.T) {
		clearOVALEnv(t)
		t.Setenv("VULNFEED_SOURCES_OVAL_AMAZON", "1")
		_, err := Load("")
		check(t, err)
	})
	t.Run("other releases", func(t *testing.T) {
		clearOVALEnv(t)
		cfg, err := Load(writeFile(t, "sources:\n  oval:\n    amazon: [\"2023\", \"2\"]\n"))
		if err != nil {
			t.Fatal(err)
		}
		if got := cfg.Sources.OVAL.Amazon; !reflect.DeepEqual(got, []string{"2023", "2"}) {
			t.Errorf("sources.oval.amazon = %q, want [2023 2]", got)
		}
	})
	t.Run("release 1 of another family", func(t *testing.T) {
		clearOVALEnv(t)
		if _, err := Load(writeFile(t, "sources:\n  oval:\n    redhat: [\"1\"]\n")); err != nil {
			t.Errorf("redhat [1]: %v; the refusal is amazon's only", err)
		}
	})
}
