package main

import (
	"errors"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/danielgtaylor/huma/v2"

	"github.com/d-bryan/vulnfeed/internal/api"
	"github.com/d-bryan/vulnfeed/internal/config"
)

// closeLog records the order mounts are closed in.
type closeLog struct {
	mu    sync.Mutex
	names []string
}

func (c *closeLog) closer(name string) func() {
	return func() {
		c.mu.Lock()
		defer c.mu.Unlock()
		c.names = append(c.names, name)
	}
}

func (c *closeLog) got() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return slices.Clone(c.names)
}

// fakeSourceModules replaces the source module table with fakes named
// names; the one named failing fails to mount with failErr.
func fakeSourceModules(t *testing.T, log *closeLog, failing string, failErr error, names ...string) {
	t.Helper()
	old := sourceModules
	t.Cleanup(func() { sourceModules = old })
	sourceModules = nil
	for _, name := range names {
		sourceModules = append(sourceModules, sourceModule{
			name: name,
			mount: func(config.Config, *slog.Logger) (api.Mount, error) {
				if name == failing {
					return api.Mount{}, failErr
				}
				return api.Mount{Module: func(huma.API) {}, Close: log.closer(name)}, nil
			},
			spec: func(*slog.Logger) api.Module { return func(huma.API) {} },
		})
	}
}

const secretServeDSN = "postgres://vulnfeed_serve:s3cret@127.0.0.1:1/vulnfeed?connect_timeout=1" //nolint:gosec // G101: a fake password the tests check never leaks

// lift-shared-module-code design D6: a module that fails to mount is a usage
// error naming that module and its error; the modules mounted before it are
// closed, in reverse.
func TestServeHandlerMountFailure(t *testing.T) {
	log := &closeLog{}
	fakeSourceModules(t, log, "third", errors.New("cannot mount"),
		"first", "second", "third", "fourth")

	_, _, err := newServeHandler(config.Config{}, slog.New(slog.DiscardHandler))
	var ue *usageError
	if !errors.As(err, &ue) {
		t.Fatalf("err = %v, want a usage error", err)
	}
	if msg := err.Error(); !strings.Contains(msg, "source module third") || !strings.Contains(msg, "cannot mount") {
		t.Errorf("err = %q, want it to name the module and its error", msg)
	}
	if got, want := log.got(), []string{"second", "first"}; !slices.Equal(got, want) {
		t.Errorf("closed %v, want %v", got, want)
	}
}

// The handler's close releases every mounted module, in reverse.
func TestServeHandlerClosesInReverse(t *testing.T) {
	log := &closeLog{}
	fakeSourceModules(t, log, "", nil, "first", "second", "third", "fourth")

	_, closeAll, err := newServeHandler(config.Config{}, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	if got := log.got(); len(got) != 0 {
		t.Fatalf("closed %v before closeAll", got)
	}
	closeAll()
	if got, want := log.got(), []string{"fourth", "third", "second", "first"}; !slices.Equal(got, want) {
		t.Errorf("closed %v, want %v", got, want)
	}
}

// spec and serve register the same source modules from one table: spec's
// modules are the table's spec registrations, in order.
func TestSourceModulesOrder(t *testing.T) {
	var names []string
	for _, m := range sourceModules {
		names = append(names, m.name)
	}
	if want := []string{"cve", "cpe", "oval", "msrc"}; !slices.Equal(names, want) {
		t.Errorf("source modules = %v, want %v", names, want)
	}
}
