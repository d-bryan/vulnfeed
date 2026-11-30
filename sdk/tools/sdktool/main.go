// Command sdktool is the repository helper of vulnfeed-sdk (SPEC-005 section 4.2).
// It only dispatches; each subcommand lives in its own internal package.
package main

import (
	"io"
	"os"
	"sort"
	"strings"

	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/cli"
	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/drift"
	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/workflowlint"
)

// subcommand runs with the arguments after its name.
type subcommand func(args []string, stdout io.Writer) error

// subcommands maps a name, one or two words, to its implementation.
var subcommands = map[string]subcommand{
	"drift":         drift.Run,
	"workflow-lint": workflowlint.Run,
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
