// Package config resolves vulnfeed's settings from built-in defaults, an
// optional YAML file and VULNFEED_* environment variables, in that order of
// precedence, and validates them (spec service-config).
//
// It uses a private viper instance. The global viper instance belongs to the
// pinned upstream libraries, and only ingest may set it.
package config

import (
	"errors"
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/spf13/viper"
)

// Config holds every vulnfeed setting.
type Config struct {
	Server   Server   `mapstructure:"server"`
	Database Database `mapstructure:"database"`
	Ingest   Ingest   `mapstructure:"ingest"`
	Storage  Storage  `mapstructure:"storage"`
	// StaleAfter is the global stale threshold: an item whose last success
	// is older is reported stale (NFR-008; add-ingest-framework design D5).
	// Default 168h. A source may set its own.
	StaleAfter time.Duration `mapstructure:"stale_after"`
	Sources    Sources       `mapstructure:"sources"`
}

// Sources holds each source module's settings.
type Sources struct {
	CVE  CVESource  `mapstructure:"cve"`
	CPE  CPESource  `mapstructure:"cpe"`
	OVAL OVALSource `mapstructure:"oval"`
	MSRC MSRCSource `mapstructure:"msrc"`
}

// CVESource holds the cve source's settings (spec service-config, "CVE feed
// switches" and "CVE stale threshold setting"; add-cve-module design D11).
// Each switch enables one CVE feed; jvn is off by default.
type CVESource struct {
	NVD       bool `mapstructure:"nvd"`
	VulnCheck bool `mapstructure:"vulncheck"`
	EUVD      bool `mapstructure:"euvd"`
	Cisco     bool `mapstructure:"cisco"`
	PaloAlto  bool `mapstructure:"paloalto"`
	Mitre     bool `mapstructure:"mitre"`
	Fortinet  bool `mapstructure:"fortinet"`
	JVN       bool `mapstructure:"jvn"`
	// StaleAfter is the cve source's own stale threshold; zero means the
	// global stale_after.
	StaleAfter time.Duration `mapstructure:"stale_after"`
}

// CPESource holds the cpe source's settings (spec service-config, "CPE feed
// switches" and "CPE stale threshold setting"; add-cpe-module design D11).
// Each switch enables one CPE feed; jvn is off by default.
type CPESource struct {
	NVD  bool `mapstructure:"nvd"`
	Vuls bool `mapstructure:"vuls"`
	JVN  bool `mapstructure:"jvn"`
	// StaleAfter is the cpe source's own stale threshold; zero means the
	// global stale_after.
	StaleAfter time.Duration `mapstructure:"stale_after"`
}

// OVALSource holds the oval source's settings (spec service-config, "OVAL
// release lists" and "OVAL stale threshold setting"; add-oval-module design
// D12). Each list holds a family's releases, in the order they load; an empty
// list configures no release of that family (BR-003).
type OVALSource struct {
	Debian []string `mapstructure:"debian"`
	Ubuntu []string `mapstructure:"ubuntu"`
	Alpine []string `mapstructure:"alpine"`
	RedHat []string `mapstructure:"redhat"`
	Oracle []string `mapstructure:"oracle"`
	Amazon []string `mapstructure:"amazon"`
	Fedora []string `mapstructure:"fedora"`
	SUSE   OVALSUSE `mapstructure:"suse"`
	// StaleAfter is the oval source's own stale threshold; zero means the
	// global stale_after.
	StaleAfter time.Duration `mapstructure:"stale_after"`
}

// OVALSUSE holds the release lists of the two SUSE families, nested under
// sources.oval.suse as 06-ARCHITECTURE.md shows.
type OVALSUSE struct {
	SUSEEnterpriseServer []string `mapstructure:"suse-enterprise-server"`
	OpenSUSELeap         []string `mapstructure:"opensuse-leap"`
}

// ovalReleaseLists lists every release list, under sources.oval., with its
// default: the 06-ARCHITECTURE.md matrix (CON-005). refused names releases
// that may not be configured, each with the reason.
var ovalReleaseLists = []struct {
	key     string
	def     []string
	refused map[string]string
}{
	{"debian", []string{"13", "12"}, nil},
	{"ubuntu", []string{"24.04", "22.04"}, nil},
	{"alpine", []string{"3.24", "3.23"}, nil},
	{"redhat", []string{"9", "8"}, nil},
	{"oracle", []string{"10", "9"}, nil},
	// Amazon Linux 1: goval reads its mirror list, the mirrors it names,
	// repomd.xml and updateinfo over plain HTTP, so an on-path attacker
	// could choose the advisory data (spec service-config, "Amazon Linux 1
	// is refused"; harden-ingest-fetch design D9, owner decision O4 a;
	// goval-dictionary v0.15.3 fetcher/amazon/amazon.go).
	{"amazon", []string{"2023", "2"}, map[string]string{
		"1": "fetched over plain HTTP end to end (mirror list, mirrors, repomd and updateinfo)",
	}},
	{"fedora", []string{"45", "44"}, nil},
	{"suse.suse-enterprise-server", []string{"15", "12"}, nil},
	{"suse.opensuse-leap", []string{"16.0", "15.6"}, nil},
}

// MSRCSource holds the msrc source's settings (spec service-config, "MSRC
// source switch", "MSRC data ref setting" and "MSRC stale threshold
// setting"; add-msrc-module design D12).
type MSRCSource struct {
	// Enabled turns the single MSRC item on or off. Default true.
	Enabled bool `mapstructure:"enabled"`
	// Ref is the windows-vuln-feed branch, tag or commit SHA the data is
	// fetched from; a SHA pins the data (owner decision O1). Default main.
	Ref string `mapstructure:"ref"`
	// StaleAfter is the msrc source's own stale threshold; zero means the
	// global stale_after.
	StaleAfter time.Duration `mapstructure:"stale_after"`
}

// feedSwitch is one sources.<source>.<key> switch and its default.
type feedSwitch struct {
	key string
	on  bool
}

// sourceSettings lists, per source, its feed switches with their defaults
// (06-ARCHITECTURE.md Configuration); oval has release lists instead
// (ovalReleaseLists). Every source listed here also has an
// optional sources.<source>.stale_after with no default: unset means the
// global stale_after.
var sourceSettings = []struct {
	source   string
	switches []feedSwitch
}{
	{"cve", []feedSwitch{
		{"nvd", true},
		{"vulncheck", true},
		{"euvd", true},
		{"cisco", true},
		{"paloalto", true},
		{"mitre", true},
		{"fortinet", true},
		{"jvn", false},
	}},
	{"cpe", []feedSwitch{
		{"nvd", true},
		{"vuls", true},
		{"jvn", false},
	}},
	{"oval", nil},
	{"msrc", []feedSwitch{
		{"enabled", true},
	}},
}

// Ingest holds the settings only ingest uses.
type Ingest struct {
	// HTTPProxy is the proxy ingest's fetches go through. It is set on the
	// bounded http.DefaultTransport at ingest start, while the upstream
	// libraries' http-proxy key is always left empty, so every upstream fetch
	// path uses that transport (harden-ingest-fetch design D1, D3). Empty
	// means no explicit proxy; the transport then honours HTTPS_PROXY.
	HTTPProxy string `mapstructure:"http_proxy"`
}

// Storage holds the settings for the directory that holds the per-source
// SQLite files: ingest writes them, serve reads them.
type Storage struct {
	// Dir is the directory the source files live in. Default ./data; compose
	// sets /var/lib/vulnfeed. It must not be empty.
	Dir string `mapstructure:"dir"`
}

// Server holds the HTTP server settings.
type Server struct {
	// Listen is the host:port serve listens on (ADR-008). Default 127.0.0.1:8080.
	Listen string `mapstructure:"listen"`
	// AllowedHosts are the DNS names serve accepts in a request's Host, on
	// top of localhost and IP literals, which it always accepts (spec
	// service-config, "Allowed host names setting"; harden-serve-http O1 c).
	// Default empty.
	AllowedHosts []string `mapstructure:"allowed_hosts"`
}

// Database holds the PostgreSQL settings (ADR-002; add-local-deployment
// design D4). Each command connects with its own role.
type Database struct {
	// IngestDSN is the connection string ingest uses, as the migrating role.
	IngestDSN string `mapstructure:"ingest_dsn"`
	// ServeDSN is the connection string serve uses, as the read-only role.
	ServeDSN string `mapstructure:"serve_dsn"`
	// ServeRole is the role ingest grants read access to.
	ServeRole string `mapstructure:"serve_role"`
}

// Defaults.
const (
	DefaultListen    = "127.0.0.1:8080"
	DefaultIngestDSN = "postgres://vulnfeed_ingest@127.0.0.1:5432/vulnfeed"
	DefaultServeDSN  = "postgres://vulnfeed_serve@127.0.0.1:5432/vulnfeed"
	DefaultServeRole = "vulnfeed_serve"
	// DefaultStorageDir is the default storage.dir: relative to the working
	// directory, so a local run needs no setting.
	DefaultStorageDir = "./data"
	// DefaultStaleAfter is 7 days (owner decision, add-ingest-framework D5).
	DefaultStaleAfter = "168h"
	// DefaultMSRCRef is the windows-vuln-feed ref MSRC data follows by
	// default (owner decision O1, add-msrc-module).
	DefaultMSRCRef = "main"
)

// msrcRefKey is the MSRC data ref setting.
const msrcRefKey = "sources.msrc.ref"

// gitRef is the character set and length a sources.msrc.ref may use: enough
// for branch names, tags and commit SHAs, and nothing that changes a URL
// (add-msrc-module design D12).
var gitRef = regexp.MustCompile(`^[A-Za-z0-9._/-]{1,100}$`)

// releaseValue is one OVAL release: a number, or two dot-separated numbers.
// It covers every configured release and keeps path and URL characters out
// (add-oval-module design D12).
var releaseValue = regexp.MustCompile(`^[0-9]+(\.[0-9]+)?$`)

// allowedHostsKey is the full key of Server.AllowedHosts.
const allowedHostsKey = "server.allowed_hosts"

// hostLabel is one DNS label: letters, digits and inner hyphens, 1 to 63
// characters.
const hostLabel = `[A-Za-z0-9]([A-Za-z0-9-]{0,61}[A-Za-z0-9])?`

// hostName is a DNS host name: labels separated by dots.
var hostName = regexp.MustCompile(`^` + hostLabel + `(\.` + hostLabel + `)*$`)

// roleName is a lower-case PostgreSQL identifier of at most 63 bytes.
var roleName = regexp.MustCompile(`^[a-z_][a-z0-9_]{0,62}$`)

// envPrefix prefixes every environment variable: server.listen is
// VULNFEED_SERVER_LISTEN. Dots and hyphens both become underscores, so
// sources.oval.suse.opensuse-leap is VULNFEED_SOURCES_OVAL_SUSE_OPENSUSE_LEAP
// (spec service-config, "Environment variable names").
const envPrefix = "VULNFEED"

// Load resolves the configuration. path names a YAML config file; an empty
// path reads no file. Every returned error is a problem with how vulnfeed
// was configured.
func Load(path string) (Config, error) {
	v := viper.New()
	v.SetDefault("server.listen", DefaultListen)
	v.SetDefault(allowedHostsKey, []string{})
	v.SetDefault("database.ingest_dsn", DefaultIngestDSN)
	v.SetDefault("database.serve_dsn", DefaultServeDSN)
	v.SetDefault("database.serve_role", DefaultServeRole)
	v.SetDefault("stale_after", DefaultStaleAfter)
	v.SetDefault("ingest.http_proxy", "")
	v.SetDefault("storage.dir", DefaultStorageDir)
	v.SetDefault(msrcRefKey, DefaultMSRCRef)
	for _, l := range ovalReleaseLists {
		v.SetDefault(ovalKey(l.key), l.def)
	}
	for _, s := range sourceSettings {
		for _, sw := range s.switches {
			v.SetDefault("sources."+s.source+"."+sw.key, sw.on)
		}
	}
	v.SetEnvPrefix(envPrefix)
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_", "-", "_"))
	v.AutomaticEnv()
	// A key without a default is read from the environment only when bound.
	for _, s := range sourceSettings {
		key := staleAfterKey(s.source)
		if err := v.BindEnv(key); err != nil {
			return Config{}, fmt.Errorf("bind %s: %w", key, err)
		}
	}

	if path != "" {
		v.SetConfigFile(path)
		v.SetConfigType("yaml")
		if err := v.ReadInConfig(); err != nil {
			return Config{}, fmt.Errorf("read config file %s: %w", path, err)
		}
	}

	// Checked before decoding, so the errors are ours: the decoder's
	// duration error lacks the hint, and its URL error would repeat the
	// value, which may hold credentials.
	if err := validateStaleAfter(v.GetString("stale_after")); err != nil {
		return Config{}, fmt.Errorf("stale_after: %w", err)
	}
	if err := validateProxy(v.GetString("ingest.http_proxy")); err != nil {
		return Config{}, fmt.Errorf("ingest.http_proxy: %w", err)
	}
	for _, s := range sourceSettings {
		for _, sw := range s.switches {
			key := "sources." + s.source + "." + sw.key
			if err := validateSwitch(v.Get(key)); err != nil {
				return Config{}, fmt.Errorf("%s: %w", key, err)
			}
		}
		key := staleAfterKey(s.source)
		if d := v.GetString(key); d != "" {
			if err := validateStaleAfter(d); err != nil {
				return Config{}, fmt.Errorf("%s: %w", key, err)
			}
		}
	}
	if err := validateRef(v.GetString(msrcRefKey)); err != nil {
		return Config{}, fmt.Errorf("%s: %w", msrcRefKey, err)
	}
	for _, l := range ovalReleaseLists {
		key := ovalKey(l.key)
		list, err := releaseList(v.Get(key), l.refused)
		if err != nil {
			return Config{}, fmt.Errorf("%s: %w", key, err)
		}
		// The checked list replaces the raw value, so decoding cannot read
		// it differently.
		v.Set(key, list)
	}

	hosts, err := hostList(v.Get(allowedHostsKey))
	if err != nil {
		return Config{}, fmt.Errorf("%s: %w", allowedHostsKey, err)
	}
	v.Set(allowedHostsKey, hosts)

	var cfg Config
	if err := v.UnmarshalExact(&cfg); err != nil {
		return Config{}, fmt.Errorf("config: %w", err)
	}
	if err := validateListen(cfg.Server.Listen); err != nil {
		return Config{}, fmt.Errorf("server.listen %q: %w", cfg.Server.Listen, err)
	}
	if err := validateDSN(cfg.Database.IngestDSN); err != nil {
		return Config{}, fmt.Errorf("database.ingest_dsn: %w", err)
	}
	if err := validateDSN(cfg.Database.ServeDSN); err != nil {
		return Config{}, fmt.Errorf("database.serve_dsn: %w", err)
	}
	if cfg.Storage.Dir == "" {
		return Config{}, errors.New("storage.dir: must not be empty")
	}
	if !roleName.MatchString(cfg.Database.ServeRole) {
		return Config{}, fmt.Errorf("database.serve_role %q: want a lower-case PostgreSQL identifier ([a-z_][a-z0-9_]*, at most 63 characters)", cfg.Database.ServeRole)
	}
	return cfg, nil
}

// staleAfterKey is a source's own stale threshold setting.
func staleAfterKey(source string) string {
	return "sources." + source + ".stale_after"
}

// ovalKey is the full key of a sources.oval release list.
func ovalKey(key string) string {
	return "sources.oval." + key
}

// rawList reads a list setting as the default, the file or the environment
// gives it: a []string, a comma-separated string (split as viper's own
// decode hook would split it, stringToWeakSliceHookFunc, viper v1.21.0
// viper.go), or a YAML list whose elements item turns into text. notList
// completes the error for any other value. An empty string is an empty list.
func rawList(raw any, notList string, item func(any) (string, error)) ([]string, error) {
	switch x := raw.(type) {
	case nil:
		return nil, nil
	case []string:
		return x, nil
	case string:
		if x == "" {
			return nil, nil
		}
		return strings.Split(x, ","), nil
	case []any:
		items := make([]string, 0, len(x))
		for _, e := range x {
			s, err := item(e)
			if err != nil {
				return nil, err
			}
			items = append(items, s)
		}
		return items, nil
	default:
		return nil, fmt.Errorf("%v is not a list of %s", x, notList)
	}
}

// hostList reads server.allowed_hosts and checks every entry: a DNS host
// name of at most 253 characters, so not an IP address (always accepted
// anyway), a port, a scheme, a wildcard or an empty entry (harden-serve-http
// design D3).
func hostList(raw any) ([]string, error) {
	items, err := rawList(raw, "host names; want one such as [\"vulnfeed.lan\"]", func(e any) (string, error) {
		s, ok := e.(string)
		if !ok {
			return "", fmt.Errorf("%v is not a host name; want a list of host names such as [\"vulnfeed.lan\"]", e)
		}
		return s, nil
	})
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(items))
	for _, h := range items {
		if err := validateHostName(h); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, nil
}

// validateHostName accepts one DNS host name.
func validateHostName(h string) error {
	switch {
	case h == "":
		return errors.New("an entry is empty")
	case len(h) > 253:
		return fmt.Errorf("%q is longer than 253 characters", h[:20]+"...")
	}
	if _, err := netip.ParseAddr(h); err == nil {
		return fmt.Errorf("%q is an IP address, which is always accepted; list DNS names only", h)
	}
	if !hostName.MatchString(h) {
		return fmt.Errorf("%q is not a DNS host name; want letters, digits and hyphens separated by dots, with no port, scheme or wildcard", h)
	}
	return nil
}

// releaseList reads one OVAL release list as the default, the file or the
// environment gives it, and checks every release (design D12). The
// environment gives a comma-separated string, split as viper's own decode
// hook would split it (stringToWeakSliceHookFunc, viper v1.21.0 viper.go).
// A YAML float is rejected rather than formatted: 3.20 would become "3.2".
// A release in refused fails with its reason, after the format check.
func releaseList(raw any, refused map[string]string) ([]string, error) {
	items, err := rawList(raw, "releases; want one such as [\"13\", \"12\"]", func(e any) (string, error) {
		switch r := e.(type) {
		case string:
			return r, nil
		case int:
			return strconv.Itoa(r), nil
		case int64:
			return strconv.FormatInt(r, 10), nil
		case uint64:
			return strconv.FormatUint(r, 10), nil
		case float32, float64:
			return "", fmt.Errorf("%v is a YAML number; quote each release, such as \"16.0\"", r)
		default:
			return "", fmt.Errorf("%v is not a release; want a list of releases such as [\"13\", \"12\"]", r)
		}
	})
	if err != nil {
		return nil, err
	}
	seen := make(map[string]bool, len(items))
	out := make([]string, 0, len(items))
	for _, r := range items {
		if !releaseValue.MatchString(r) {
			return nil, fmt.Errorf("%q is not a release; want a number or two dot-separated numbers, such as 12 or 24.04", r)
		}
		if why, ok := refused[r]; ok {
			return nil, fmt.Errorf("%q is refused: %s", r, why)
		}
		if seen[r] {
			return nil, fmt.Errorf("%q is listed twice", r)
		}
		seen[r] = true
		out = append(out, r)
	}
	return out, nil
}

// validateDSN accepts a PostgreSQL connection string (URL or keyword form)
// that does not set search_path: vulnfeed sets it per source (ADR-002). The
// returned error never contains the connection string, which may hold a
// password.
func validateDSN(dsn string) error {
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return errors.New("not a valid PostgreSQL connection string (URL or keyword form)")
	}
	if _, ok := cfg.ConnConfig.RuntimeParams["search_path"]; ok {
		return errors.New("must not set search_path; vulnfeed sets it for each source")
	}
	return nil
}

// validateStaleAfter accepts a Go duration greater than zero (design D11).
func validateStaleAfter(s string) error {
	d, err := time.ParseDuration(s)
	if err != nil {
		return fmt.Errorf("%q is not a duration; use Go duration syntax such as 168h (7 days)", s)
	}
	if d <= 0 {
		return fmt.Errorf("%q must be greater than zero, such as 168h (7 days)", s)
	}
	return nil
}

// validateRef accepts a git branch, tag or commit SHA of 1 to 100 letters,
// digits, '.', '_', '-' or '/' that does not start with '-' or '/' and does
// not contain "..", so it cannot change the URL it is placed in
// (add-msrc-module design D12).
func validateRef(s string) error {
	if !gitRef.MatchString(s) || strings.HasPrefix(s, "-") || strings.HasPrefix(s, "/") || strings.Contains(s, "..") {
		return fmt.Errorf("%q: want a branch, tag or commit SHA of 1 to 100 letters, digits, '.', '_', '-' or '/', not starting with '-' or '/', without '..'", s)
	}
	return nil
}

// validateSwitch accepts a boolean: a YAML bool, or a string that
// strconv.ParseBool reads, as an environment variable is. viper's GetBool
// would read any other string as false (design D11).
func validateSwitch(v any) error {
	switch x := v.(type) {
	case bool:
		return nil
	case string:
		if _, err := strconv.ParseBool(x); err != nil {
			return fmt.Errorf("%q is not a boolean; use true or false", x)
		}
		return nil
	default:
		return fmt.Errorf("%v is not a boolean; use true or false", x)
	}
}

// validateProxy accepts an empty value or an absolute http or https URL with
// a host. Its errors never repeat the value, which may hold credentials.
func validateProxy(s string) error {
	if s == "" {
		return nil
	}
	u, err := url.Parse(s)
	if err != nil {
		return errors.New("not a valid URL")
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return errors.New("want an http or https URL")
	}
	if u.Host == "" {
		return errors.New("want a URL with a host")
	}
	return nil
}

// validateListen accepts host:port where host is an IP address or
// "localhost" and port is 1 to 65535.
func validateListen(addr string) error {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("want host:port: %w", err)
	}
	if host != "localhost" && net.ParseIP(host) == nil {
		return errors.New("host must be an IP address or localhost")
	}
	n, err := strconv.Atoi(port)
	if err != nil || n < 1 || n > 65535 {
		return errors.New("port must be 1 to 65535")
	}
	return nil
}
