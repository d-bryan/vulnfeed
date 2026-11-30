// Package drift implements `sdktool drift`: fail when regenerated files differ
// from the commit (capability ci-pipeline, "Regenerated files match commits").
// Untracked files count too, so a generated file that was never committed fails.
package drift

import (
	"bytes"
	"fmt"
	"io"
	"os/exec"
	"sort"
	"strings"

	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/cli"
)

const name = "drift"

// Run prints the difference under the given paths and fails if there is any.
func Run(args []string, stdout io.Writer) error {
	if len(args) == 0 {
		return cli.Usage(name, "drift <path> [<path>]")
	}
	status, err := runGit(append([]string{"status", "--porcelain=v1", "--untracked-files=all", "--"}, args...)...)
	if err != nil {
		return cli.Fail(name, args[0], "git status failed: "+err.Error())
	}
	var changed, untracked []string
	for _, line := range strings.Split(strings.TrimRight(status, "\n"), "\n") {
		if len(line) < 4 {
			continue
		}
		path := line[3:]
		if strings.HasPrefix(line, "??") {
			untracked = append(untracked, path)
		} else {
			changed = append(changed, path)
		}
	}
	if len(changed) == 0 && len(untracked) == 0 {
		return nil
	}
	sort.Strings(changed)
	sort.Strings(untracked)
	diff, err := runGit(append([]string{"diff", "--no-color", "--"}, args...)...)
	if err != nil {
		return cli.Fail(name, args[0], "git diff failed: "+err.Error())
	}
	var report strings.Builder
	report.WriteString(diff)
	for _, path := range untracked {
		report.WriteString("untracked: " + path + "\n")
	}
	if _, err := io.WriteString(stdout, report.String()); err != nil {
		return cli.Fail(name, "stdout", "cannot write the difference: "+err.Error())
	}
	all := append(changed, untracked...)
	return cli.Fail(name, strings.Join(args, " "), "differs from the commit: "+strings.Join(all, ", "))
}

func runGit(args ...string) (string, error) {
	var out, errOut bytes.Buffer
	cmd := exec.Command("git", args...)
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("%v: %s", err, strings.TrimSpace(errOut.String()))
	}
	return out.String(), nil
}
