// Command sdktool is the repository helper of vulnfeed-sdk (SPEC-005 section 4.2).
// It only dispatches; each subcommand lives in its own internal package.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/cli"
	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/drift"
	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/lock"
	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/pin"
	cmdrun "github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/run"
	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/source"
	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/workflowlint"
)

// subcommand runs with the arguments after its name.
type subcommand func(args []string, stdout io.Writer) error

// subcommands maps a name, one or two words, to its implementation.
var subcommands = map[string]subcommand{
	"drift":         drift.Run,
	"lock source":   lockSource,
	"lock verify":   lockVerify,
	"pin":           pinCmd,
	"workflow-lint": workflowlint.Run,
}

// pinCmd pins a server tag from its GitHub release, or from a local checkout
// with --server-repo (capability spec-pinning).
func pinCmd(args []string, stdout io.Writer) error {
	const synopsis = "pin --tag <tag> [--server-repo <path>] [--engine <engine>] --spectral-version <v> --oasdiff <image@digest>"
	fs := flag.NewFlagSet("pin", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	o := pin.Options{Root: "."}
	var serverRepo string
	fs.StringVar(&o.Tag, "tag", "", "server tag")
	fs.StringVar(&serverRepo, "server-repo", "", "local server checkout (local pin)")
	fs.StringVar(&o.Engine, "engine", "podman", "container engine")
	fs.StringVar(&o.SpectralVersion, "spectral-version", "", "pinned Spectral CLI version")
	fs.StringVar(&o.Oasdiff, "oasdiff", "", "pinned oasdiff image")
	fs.StringVar(&o.ServeImage, "serve-image", "localhost/vulnfeed:local", "local serve image")
	fs.StringVar(&o.IngestImage, "ingest-image", "localhost/vulnfeed-ingest:local", "local ingest image")
	if err := fs.Parse(args); err != nil || fs.NArg() != 0 || o.Tag == "" || o.SpectralVersion == "" || o.Oasdiff == "" {
		return cli.Usage("pin", synopsis)
	}
	o.Today = time.Now().UTC().Format("2006-01-02")
	src := source.Release(cmdrun.Exec{}, "d-bryan/vulnfeed")
	if serverRepo != "" {
		src = source.Local(cmdrun.Exec{}, serverRepo)
	}
	return pin.Run(cmdrun.Exec{Dir: o.Root}, src, o, stdout)
}

// lockVerify checks the pinned files under the current directory against spec/spec.lock.
func lockVerify(args []string, stdout io.Writer) error {
	if len(args) != 0 {
		return cli.Usage("lock verify", "lock verify")
	}
	return lock.Verify(".")
}

// lockSource prints the pin's source and refuses a local pin when CI is true.
func lockSource(args []string, stdout io.Writer) error {
	if len(args) != 0 {
		return cli.Usage("lock source", "lock source")
	}
	msg, err := lock.Source(".", os.Getenv("CI") == "true")
	if msg != "" {
		if _, werr := fmt.Fprintln(stdout, msg); werr != nil && err == nil {
			return cli.Fail("lock source", "stdout", werr.Error())
		}
	}
	return err
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	for _, n := range []int{2, 1} {
		if len(args) < n {
			continue
		}
		if sub, ok := subcommands[strings.Join(args[:n], " ")]; ok {
			return cli.Exit(sub(args[n:], stdout), stderr)
		}
	}
	return cli.Exit(cli.Usage("", "<subcommand> [<args>]; subcommands: "+names()), stderr)
}

func names() string {
	list := make([]string, 0, len(subcommands))
	for name := range subcommands {
		list = append(list, name)
	}
	sort.Strings(list)
	return strings.Join(list, ", ")
}
