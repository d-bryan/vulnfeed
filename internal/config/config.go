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
	// StaleAfter is the global stale threshold: an item whose last success
	// is older is reported stale (NFR-008; add-ingest-framework design D5).
	// Default 168h. A source may set its own.
	StaleAfter time.Duration `mapstructure:"stale_after"`
}

// Ingest holds the settings only ingest uses.
type Ingest struct {
	// HTTPProxy is passed to the upstream libraries' http-proxy key
	// (add-ingest-framework design D7). Empty means no explicit proxy; the
	// upstream fetchers then use Go's default transport, which honours
	// HTTPS_PROXY.
	HTTPProxy string `mapstructure:"http_proxy"`
}

// Server holds the HTTP server settings.
type Server struct {
	// Listen is the host:port serve listens on (ADR-008). Default 127.0.0.1:8080.
	Listen string `mapstructure:"listen"`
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
	// DefaultStaleAfter is 7 days (owner decision, add-ingest-framework D5).
	DefaultStaleAfter = "168h"
)

// roleName is a lower-case PostgreSQL identifier of at most 63 bytes.
var roleName = regexp.MustCompile(`^[a-z_][a-z0-9_]{0,62}$`)

// envPrefix prefixes every environment variable: server.listen is
// VULNFEED_SERVER_LISTEN.
const envPrefix = "VULNFEED"

// Load resolves the configuration. path names a YAML config file; an empty
// path reads no file. Every returned error is a problem with how vulnfeed
// was configured.
func Load(path string) (Config, error) {
	v := viper.New()
	v.SetDefault("server.listen", DefaultListen)
	v.SetDefault("database.ingest_dsn", DefaultIngestDSN)
	v.SetDefault("database.serve_dsn", DefaultServeDSN)
	v.SetDefault("database.serve_role", DefaultServeRole)
	v.SetDefault("stale_after", DefaultStaleAfter)
	v.SetDefault("ingest.http_proxy", "")
	v.SetEnvPrefix(envPrefix)
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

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
	if !roleName.MatchString(cfg.Database.ServeRole) {
		return Config{}, fmt.Errorf("database.serve_role %q: want a lower-case PostgreSQL identifier ([a-z_][a-z0-9_]*, at most 63 characters)", cfg.Database.ServeRole)
	}
	return cfg, nil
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
