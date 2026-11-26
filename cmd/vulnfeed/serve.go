package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/spf13/cobra"

	"github.com/d-bryan/vulnfeed/internal/api"
	"github.com/d-bryan/vulnfeed/internal/config"
	"github.com/d-bryan/vulnfeed/internal/db"
	"github.com/d-bryan/vulnfeed/internal/source/cpe"
	"github.com/d-bryan/vulnfeed/internal/source/cve"
	"github.com/d-bryan/vulnfeed/internal/source/msrc"
	"github.com/d-bryan/vulnfeed/internal/source/oval"
)

const (
	// shutdownTimeout bounds how long in-flight requests may run after
	// SIGINT or SIGTERM (design D9; an assumption, no requirement sets it).
	shutdownTimeout = 10 * time.Second
	// readHeaderTimeout bounds slow clients (gosec G112).
	readHeaderTimeout = 10 * time.Second
)

// listen binds serve's listener. Tests replace it to see which address serve
// asks for without binding it.
var listen = func(ctx context.Context, network, address string) (net.Listener, error) {
	var lc net.ListenConfig
	return lc.Listen(ctx, network, address)
}

// newServeCmd builds `vulnfeed serve`, which serves the API on the
// configured listen address until SIGINT or SIGTERM (ADR-001, ADR-008).
func newServeCmd(logger *slog.Logger) *cobra.Command {
	return &cobra.Command{
		Use:   "serve",
		Short: "Serve the HTTP API",
		Args:  noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := loadConfig(configPath(cmd))
			if err != nil {
				return err
			}
			h, closeDB, err := newServeHandler(cmd.Context(), cfg, logger)
			if err != nil {
				return err
			}
			defer closeDB()
			// Bind before logging anything, so a busy port fails cleanly.
			ln, err := listen(cmd.Context(), "tcp", cfg.Server.Listen)
			if err != nil {
				return fmt.Errorf("listen on %s: %w", cfg.Server.Listen, err)
			}
			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			logger.Info("database", "connection", db.Describe(cfg.Database.ServeDSN))
			return serve(ctx, ln, h, logger)
		},
	}
}

// newServeHandler opens serve's read-only pool and builds the API around it.
// The pool connects in the background (pgxpool.NewWithConfig returns no
// connection error), so serve starts while PostgreSQL is still down and
// /readyz reports 503 until it answers. The CVE store opens upstream's
// driver on the first CVE request, for the same reason (add-cve-module
// design D4); it reads the sources.cve switches as they are now (design
// D6). The CPE store does the same for the cpe schema and sources.cpe
// (add-cpe-module design D12), the OVAL store for the oval schema and the
// sources.oval snapshot (add-oval-module design D12), and the MSRC store for
// the msrc schema and sources.msrc (add-msrc-module design D13). The
// returned func closes them all.
func newServeHandler(ctx context.Context, cfg config.Config, logger *slog.Logger) (http.Handler, func(), error) {
	poolCfg, err := pgxpool.ParseConfig(cfg.Database.ServeDSN)
	if err != nil {
		return nil, nil, usage(errors.New("database.serve_dsn: not a valid PostgreSQL connection string"))
	}
	cveStore, err := cve.NewStore(cfg.Database.ServeDSN, cfg.Sources.CVE, logger)
	if err != nil {
		return nil, nil, usage(errors.New("database.serve_dsn: not a valid PostgreSQL connection string"))
	}
	cpeStore, err := cpe.NewStore(cfg.Database.ServeDSN, cfg.Sources.CPE, logger)
	if err != nil {
		cveStore.Close()
		return nil, nil, usage(errors.New("database.serve_dsn: not a valid PostgreSQL connection string"))
	}
	ovalStore, err := oval.NewStore(cfg.Database.ServeDSN, cfg.Sources.OVAL, logger)
	if err != nil {
		cveStore.Close()
		cpeStore.Close()
		return nil, nil, usage(errors.New("database.serve_dsn: not a valid PostgreSQL connection string"))
	}
	msrcStore, err := msrc.NewStore(cfg.Database.ServeDSN, cfg.Sources.MSRC, logger)
	if err != nil {
		cveStore.Close()
		cpeStore.Close()
		ovalStore.Close()
		return nil, nil, usage(errors.New("database.serve_dsn: not a valid PostgreSQL connection string"))
	}
	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		cveStore.Close()
		cpeStore.Close()
		ovalStore.Close()
		msrcStore.Close()
		return nil, nil, fmt.Errorf("open serve pool for %s: %w", db.Describe(cfg.Database.ServeDSN), err)
	}
	closeAll := func() {
		cveStore.Close()
		cpeStore.Close()
		ovalStore.Close()
		msrcStore.Close()
		pool.Close()
	}
	a, err := api.New(modules(moduleDeps{
		Ready:   pool,
		Sources: statusEndpoint(cfg, pool),
		CVE:     cveStore,
		CPE:     cpeStore,
		OVAL:    ovalStore,
		MSRC:    msrcStore,
		Logger:  logger,
	})...)
	if err != nil {
		closeAll()
		return nil, nil, fmt.Errorf("build API: %w", err)
	}
	return a.Handler(), closeAll, nil
}

// configPath returns the global --config flag's value.
func configPath(cmd *cobra.Command) string {
	if f := cmd.Flag("config"); f != nil {
		return f.Value.String()
	}
	return ""
}

// loadConfig resolves the configuration; every error is a usage error.
func loadConfig(path string) (config.Config, error) {
	cfg, err := config.Load(path)
	return cfg, usage(err)
}

// serve runs the HTTP server on ln until ctx ends, then stops accepting
// connections and lets in-flight requests finish within shutdownTimeout. It
// returns nil after a clean shutdown.
func serve(ctx context.Context, ln net.Listener, h http.Handler, logger *slog.Logger) error {
	warnIfExposed(logger, ln.Addr())
	logger.Info("listening", "address", ln.Addr().String())

	srv := &http.Server{Handler: h, ReadHeaderTimeout: readHeaderTimeout}
	served := make(chan error, 1)
	go func() { served <- srv.Serve(ln) }()

	select {
	case err := <-served:
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
	}

	logger.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
	if err := <-served; !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve: %w", err)
	}
	return nil
}

// warnIfExposed logs a warning when addr is not a loopback address: the API
// has no authentication (ADR-008, OOS-002), so binding beyond this machine
// exposes it.
func warnIfExposed(logger *slog.Logger, addr net.Addr) {
	tcp, ok := addr.(*net.TCPAddr)
	if ok && tcp.IP.IsLoopback() {
		return
	}
	logger.Warn("the API has no authentication and is reachable from other hosts; set server.listen to a loopback address to restrict it",
		"address", addr.String())
}
