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
	"strconv"
	"strings"

	"github.com/spf13/viper"
)

// Config holds every vulnfeed setting.
type Config struct {
	Server Server `mapstructure:"server"`
}

// Server holds the HTTP server settings.
type Server struct {
	// Listen is the host:port serve listens on (ADR-008). Default 127.0.0.1:8080.
	Listen string `mapstructure:"listen"`
}

// DefaultListen is the default value of server.listen.
const DefaultListen = "127.0.0.1:8080"

// envPrefix prefixes every environment variable: server.listen is
// VULNFEED_SERVER_LISTEN.
const envPrefix = "VULNFEED"

// Load resolves the configuration. path names a YAML config file; an empty
// path reads no file. Every returned error is a problem with how vulnfeed
// was configured.
func Load(path string) (Config, error) {
	v := viper.New()
	v.SetDefault("server.listen", DefaultListen)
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

	var cfg Config
	if err := v.UnmarshalExact(&cfg); err != nil {
		return Config{}, fmt.Errorf("config: %w", err)
	}
	if err := validateListen(cfg.Server.Listen); err != nil {
		return Config{}, fmt.Errorf("server.listen %q: %w", cfg.Server.Listen, err)
	}
	return cfg, nil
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
