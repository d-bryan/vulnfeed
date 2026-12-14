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

	"github.com/spf13/cobra"

	"github.com/d-bryan/vulnfeed/server/internal/api"
	"github.com/d-bryan/vulnfeed/server/internal/config"
)

const (
	// shutdownTimeout bounds how long in-flight requests may run after
	// SIGINT or SIGTERM (design D9; an assumption, no requirement sets it).
	shutdownTimeout = 10 * time.Second
	// readHeaderTimeout bounds slow clients (gosec G112).
	readHeaderTimeout = 10 * time.Second
	// idleTimeout closes a keep-alive connection that sends nothing more.
	// It is above the 90 s Go's http.DefaultTransport keeps an idle
	// connection, so the server never closes one a client is about to reuse
	// (harden-serve-http O3, CR-007).
	idleTimeout = 120 * time.Second
	// writeTimeout is the time from reading a request's headers to the end
	// of its response. The slowest measured requests take about 2 s and the
	// largest response is 1.88 MB, so 60 s still serves a client reading at
	// 32 KB/s or more (O3). It does not cancel the handler (design D1).
	writeTimeout = 60 * time.Second
	// maxHeaderBytes caps a request's header block. The API uses no cookies
	// or auth headers, so real requests carry well under 8 KiB (O3).
	maxHeaderBytes = 64 << 10
)

// httpLimits are the limits newHTTPServer sets and serve's shutdown budget.
// The package variable limits is a test hook: tests shorten a value and
// restore it. ReadTimeout is deliberately not here: Huma bounds each body
// read itself (BodyReadTimeout, 5 s), and a server-wide ReadTimeout would
// also cut off the response of a slow getCvesBatch client (design D1).
type httpLimits struct {
	idle, write, readHeader, shutdown time.Duration
	maxHeaderBytes                    int
}

var limits = httpLimits{
	idle:           idleTimeout,
	write:          writeTimeout,
	readHeader:     readHeaderTimeout,
	shutdown:       shutdownTimeout,
	maxHeaderBytes: maxHeaderBytes,
}

// newHTTPServer builds the server serve runs h on, with the limits above.
func newHTTPServer(h http.Handler) *http.Server {
	return &http.Server{
		Handler:           h,
		ReadHeaderTimeout: limits.readHeader,
		IdleTimeout:       limits.idle,
		WriteTimeout:      limits.write,
		MaxHeaderBytes:    limits.maxHeaderBytes,
	}
}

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
			h, closeAll, err := newServeHandler(cfg, logger)
			if err != nil {
				return err
			}
			defer closeAll()
			// Bind before logging anything, so a busy port fails cleanly.
			ln, err := listen(cmd.Context(), "tcp", cfg.Server.Listen)
			if err != nil {
				return fmt.Errorf("listen on %s: %w", cfg.Server.Listen, err)
			}
			// Two buffered values: the first starts the shutdown, the second
			// forces it (harden-serve-http design D2). signal.NotifyContext
			// would swallow the second.
			signals := make(chan os.Signal, 2)
			signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
			defer signal.Stop(signals)
			return serve(cmd.Context(), signals, ln, h, logger)
		},
	}
}

// newServeHandler builds the API over storage.dir. serve opens no database:
// every source module reads its own generations under storage.dir. Each
// source module is mounted in sourceModules order: its store opens its
// files on the first request that needs them, so serve starts before
// anything is published, and reads its sources.* snapshot as it is now. A
// module that fails to mount is a usage error naming it; the modules
// mounted before it are closed in reverse (lift-shared-module-code design
// D6). The returned func closes every module in reverse.
func newServeHandler(cfg config.Config, logger *slog.Logger) (http.Handler, func(), error) {
	var closers []func()
	closeAll := func() {
		for i := len(closers) - 1; i >= 0; i-- {
			closers[i]()
		}
	}
	mounted := make([]api.Module, 0, len(sourceModules))
	var mountReady []func(context.Context) error
	for _, m := range sourceModules {
		mt, err := m.mount(cfg, logger)
		if err != nil {
			closeAll()
			return nil, nil, usage(fmt.Errorf("source module %s: %w", m.name, err))
		}
		closers = append(closers, mt.Close)
		mounted = append(mounted, mt.Module)
		if mt.Ready != nil {
			mountReady = append(mountReady, mt.Ready)
		}
	}
	a, err := api.New(modules(moduleDeps{
		Ready:   newReadiness(cfg.Storage.Dir, mountReady),
		Sources: statusEndpoint(cfg, logger),
		Mounted: mounted,
		Logger:  logger,
	})...)
	if err != nil {
		closeAll()
		return nil, nil, fmt.Errorf("build API: %w", err)
	}
	// The Host check wraps the whole API, /healthz included, whatever the
	// listen address (harden-serve-http design D3). spec builds the API
	// without it, so the contract never depends on the setting.
	return api.CheckHost(a.Handler(), cfg.Server.AllowedHosts, logger), closeAll, nil
}

// readiness is what /readyz asks of serve: storage.dir, then each mounted
// module's own check.
type readiness struct {
	dir    string
	mounts []func(context.Context) error
}

// newReadiness builds the /readyz check. A storage.dir that does not exist
// is ready: a fresh deployment has not ingested yet, and its status and
// lookups answer as empty rather than failing (review focus 1). Any other
// error from the directory, such as a permission failure, means serve cannot
// read what ingest published, so it is not ready.
func newReadiness(dir string, mounts []func(context.Context) error) api.Pinger {
	return readiness{dir: dir, mounts: mounts}
}

// Ping implements api.Pinger. The caller's error never reaches the response
// body (api.Readiness answers a fixed message), so these may name paths.
func (r readiness) Ping(ctx context.Context) error {
	if _, err := os.Stat(r.dir); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("storage.dir: %w", err)
	}
	for _, ready := range r.mounts {
		if err := ready(ctx); err != nil {
			return err
		}
	}
	return nil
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

// serve runs the HTTP server on ln until a value arrives on signals (or ctx
// ends), then stops accepting connections and lets in-flight requests finish
// within shutdownTimeout. When they do not finish in time, or a second value
// arrives on signals first, it closes the remaining connections. It returns
// nil after any of these, so a stop exits 0 (harden-serve-http design D2, O2).
func serve(ctx context.Context, signals <-chan os.Signal, ln net.Listener, h http.Handler, logger *slog.Logger) error {
	warnIfExposed(logger, ln.Addr())
	logger.Info("listening", "address", ln.Addr().String())

	srv := newHTTPServer(h)
	served := make(chan error, 1)
	go func() { served <- srv.Serve(ln) }()

	select {
	case err := <-served:
		return fmt.Errorf("serve: %w", err)
	case <-signals:
	case <-ctx.Done():
	}

	logger.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), limits.shutdown)
	defer cancel()
	shutdownDone := make(chan error, 1)
	go func() { shutdownDone <- srv.Shutdown(shutdownCtx) }()
	select {
	case err := <-shutdownDone:
		if errors.Is(err, context.DeadlineExceeded) {
			// In-flight requests did not finish within the budget: close
			// their connections, which cancels their contexts. The modules
			// close after this, never under a running handler.
			logger.Warn("shutdown ran out of time; closing the remaining connections",
				"timeout", limits.shutdown.String())
			_ = srv.Close()
		} else if err != nil {
			return fmt.Errorf("shutdown: %w", err)
		}
	case <-signals:
		logger.Warn("shutdown forced by a second signal; closing the remaining connections")
		_ = srv.Close()
		cancel()
		// Shutdown returns once the closed connections are gone; its error
		// (the cancelled budget) says nothing more.
		if err := <-shutdownDone; err != nil {
			logger.Debug("shutdown ended after the forced close", "error", err.Error())
		}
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
