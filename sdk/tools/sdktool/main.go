// Command sdktool is the repository helper of vulnfeed-sdk (SPEC-005 section 4.2).
// It only dispatches; each subcommand lives in its own internal package.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/branchflow"
	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/cli"
	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/contract"
	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/docscheck"
	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/drift"
	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/fixtures"
	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/genconfig"
	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/imagecheck"
	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/intake"
	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/lock"
	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/pin"
	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/release"
	cmdrun "github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/run"
	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/scenarios"
	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/snapshot"
	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/source"
	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/workflowlint"
)

// subcommand runs with the arguments after its name.
type subcommand func(args []string, stdout io.Writer) error

// subcommands maps a name, one or two words, to its implementation.
var subcommands = map[string]subcommand{
	"drift":             drift.Run,
	"lock source":       lockSource,
	"lock verify":       lockVerify,
	"lock image":        lockImage,
	"fixtures":          fixturesCmd,
	"bump-check":        bumpCheckCmd,
	"changelog-tooling": changelogToolingCmd,
	"release-prep":      releasePrepCmd,
	"release-notes":     releaseNotesCmd,
	"compat":            compatCmd,
	"docs-check":        docsCheckCmd,
	"snapshot-check":    snapshotCheckCmd,
	"pin":               pinCmd,
	"render-config":     renderConfigCmd,
	"validate30":        validate30Cmd,
	"check30":           check30Cmd,
	"parity":            parityCmd,
	"derive":            deriveCmd,
	"workflow-lint":     workflowlint.Run,
	"contract-coverage": contractCoverageCmd,
	"scenarios-check":   scenariosCheckCmd,
	"branch-check":      branchCheckCmd,
	"image-check":       imageCheckCmd,
}

// imageCheckCmd fails when an image of tools/versions.env is not pinned by the
// digest of a multi-platform index that offers linux/amd64 and linux/arm64
// (capability repo-tooling). --registry sends every image to one registry API
// base URL, for tests.
func imageCheckCmd(args []string, stdout io.Writer) error {
	const synopsis = "image-check [--env <tools/versions.env>] [--registry <base url>]"
	fs := flag.NewFlagSet("image-check", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	env := fs.String("env", "tools/versions.env", "pinned versions file")
	base := fs.String("registry", "", "registry API base URL for every image (tests)")
	if err := fs.Parse(args); err != nil || fs.NArg() != 0 {
		return cli.Usage("image-check", synopsis)
	}
	raw, err := os.ReadFile(*env)
	if err != nil {
		return cli.Fail("image-check", *env, "file is missing")
	}
	client := imagecheck.Default()
	if *base != "" {
		client.Base = func(string) string { return *base }
	}
	var findings []string
	for _, p := range imagecheck.Pins(imagecheck.ParseEnv(raw)) {
		finding, err := client.Check(p)
		if err != nil {
			return cli.Fail("image-check", *env, err.Error())
		}
		if finding != "" {
			findings = append(findings, finding)
		}
	}
	return report("image-check", *env, "image pin(s) not multi-platform", findings, stdout)
}

// branchCheckCmd fails a pull request into master from any branch not named
// feature/<name> or dependabot/..., and any pull request from master (capability
// ci-pipeline, ADR-0023). Empty refs, as on a push or a local run, mean there is
// no pull request to judge.
func branchCheckCmd(args []string, stdout io.Writer) error {
	const synopsis = "branch-check --base <pull request target> --head <pull request source>"
	fs := flag.NewFlagSet("branch-check", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	base := fs.String("base", "", "pull request target branch (empty: no pull request)")
	head := fs.String("head", "", "pull request source branch")
	if err := fs.Parse(args); err != nil || fs.NArg() != 0 {
		return cli.Usage("branch-check", synopsis)
	}
	given := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { given[f.Name] = true })
	if !given["base"] || !given["head"] {
		return cli.Usage("branch-check", synopsis)
	}
	if reason := branchflow.Check(*base, *head); reason != "" {
		return cli.Fail("branch-check", *head+" -> "+*base, reason)
	}
	return nil
}

// contractCoverageCmd fails when an operation the SDKs expose has no contract
// test in a target (capability contract-testing).
func contractCoverageCmd(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("contract-coverage", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	targets := fs.String("targets", "", "space or comma separated targets (default: all five)")
	if err := fs.Parse(args); err != nil || fs.NArg() != 0 {
		return cli.Usage("contract-coverage", "contract-coverage [--targets <t1,t2>]")
	}
	list := strings.FieldsFunc(*targets, func(r rune) bool { return r == ',' || r == ' ' })
	for _, t := range list {
		if !slices.Contains(genconfig.SDKs, t) {
			return cli.Fail("contract-coverage", "--targets", "unknown target "+strconv.Quote(t))
		}
	}
	gaps, err := contract.Check(".", list)
	if err != nil {
		return cli.Fail("contract-coverage", contract.Spec, err.Error())
	}
	return report("contract-coverage", "tests", "operation(s) without a contract test", gaps, stdout)
}

// scenariosCheckCmd prints the scenario by target table, then fails on a missing
// test or an unknown scenario marker (capability scenario-coverage).
func scenariosCheckCmd(args []string, stdout io.Writer) error {
	if len(args) != 0 {
		return cli.Usage("scenarios-check", "scenarios-check")
	}
	r, err := scenarios.Check(".")
	if err != nil {
		return cli.Fail("scenarios-check", "requirements", err.Error())
	}
	summary := fmt.Sprintf("%d scenario(s) of %s, %d target(s)\n", len(r.Titles), scenarios.Capability, len(r.Targets))
	if _, err := io.WriteString(stdout, r.Table()+summary); err != nil {
		return cli.Fail("scenarios-check", "stdout", err.Error())
	}
	return report("scenarios-check", "tests", "scenario coverage problem(s)", r.Problems, stdout)
}

// validate30Cmd validates the pinned 3.0 file as OpenAPI 3.0 (capability spec-intake).
func validate30Cmd(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("validate30", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	version := fs.String("spectral-version", "", "pinned Spectral CLI version")
	if err := fs.Parse(args); err != nil || fs.NArg() != 0 || *version == "" {
		return cli.Usage("validate30", "validate30 --spectral-version <v>")
	}
	return intake.Validate30(cmdrun.Exec{Dir: "."}, *version, stdout)
}

// check30Cmd reports 3.1 constructs left in the pinned 3.0 file.
func check30Cmd(args []string, stdout io.Writer) error {
	if len(args) != 0 {
		return cli.Usage("check30", "check30")
	}
	b, err := os.ReadFile(intake.Upstream30)
	if err != nil {
		return cli.Fail("check30", intake.Upstream30, "file is missing")
	}
	return report("check30", intake.Upstream30, "3.1 construct(s) left", intake.Check30(b), stdout)
}

// parityCmd compares the pinned 3.1 and 3.0 files.
func parityCmd(args []string, stdout io.Writer) error {
	if len(args) != 0 {
		return cli.Usage("parity", "parity")
	}
	a, err := os.ReadFile(intake.Upstream31)
	if err != nil {
		return cli.Fail("parity", intake.Upstream31, "file is missing")
	}
	b, err := os.ReadFile(intake.Upstream30)
	if err != nil {
		return cli.Fail("parity", intake.Upstream30, "file is missing")
	}
	return report("parity", intake.Upstream30, "difference(s) from "+intake.Upstream31, intake.Parity(a, b), stdout)
}

// renderConfigCmd writes build/config/<target>.yaml and .args (capability sdk-generation).
func renderConfigCmd(args []string, stdout io.Writer) error {
	if len(args) != 1 {
		return cli.Usage("render-config", "render-config <target>")
	}
	return genconfig.Write(".", args[0])
}

// deriveCmd writes spec/derived/openapi-3.0.yaml.
func deriveCmd(args []string, stdout io.Writer) error {
	if len(args) != 0 {
		return cli.Usage("derive", "derive")
	}
	return intake.Derive(".")
}

// report prints findings, one per line, and fails when there is any.
func report(sub, file, what string, findings []string, stdout io.Writer) error {
	if len(findings) == 0 {
		return nil
	}
	if _, err := io.WriteString(stdout, strings.Join(findings, "\n")+"\n"); err != nil {
		return cli.Fail(sub, "stdout", err.Error())
	}
	return cli.Fail(sub, file, fmt.Sprintf("%d %s", len(findings), what))
}

// pinCmd takes the server's spec from the workspace with --workspace (the
// server beside the SDK in this checkout; MR-SDK-020), or pins a server tag from
// its GitHub release, or from a local checkout with --server-repo (capability
// spec-pinning).
func pinCmd(args []string, stdout io.Writer) error {
	const synopsis = "pin (--workspace <server api dir> [--from-head] | --tag <tag> [--server-repo <path>]) [--engine <engine>] --spectral-version <v> --oasdiff <image@digest>"
	fs := flag.NewFlagSet("pin", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	o := pin.Options{Root: "."}
	var serverRepo, workspace string
	var fromHead bool
	fs.StringVar(&workspace, "workspace", "", "the server's API directory, relative to the SDK directory (workspace intake)")
	fs.BoolVar(&fromHead, "from-head", false, "workspace intake: read the files as committed at HEAD")
	fs.StringVar(&o.Tag, "tag", "", "server tag")
	fs.StringVar(&serverRepo, "server-repo", "", "local server checkout (local pin)")
	fs.StringVar(&o.Engine, "engine", "podman", "container engine")
	fs.StringVar(&o.SpectralVersion, "spectral-version", "", "pinned Spectral CLI version")
	fs.StringVar(&o.Oasdiff, "oasdiff", "", "pinned oasdiff image")
	fs.StringVar(&o.ServeImage, "serve-image", "localhost/vulnfeed:local", "local serve image")
	fs.StringVar(&o.IngestImage, "ingest-image", "localhost/vulnfeed-ingest:local", "local ingest image")
	if err := fs.Parse(args); err != nil || fs.NArg() != 0 || o.SpectralVersion == "" || o.Oasdiff == "" ||
		(workspace == "") == (o.Tag == "") || (fromHead && workspace == "") || (serverRepo != "" && o.Tag == "") {
		return cli.Usage("pin", synopsis)
	}
	if workspace != "" {
		ws := source.Workspace{R: cmdrun.Exec{}, Root: o.Root, Dir: workspace, FromHead: fromHead}
		return pin.Intake(cmdrun.Exec{Dir: o.Root}, ws, o, stdout)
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

// lockSource prints the lock's source; when CI is true it refuses every lock but
// a clean workspace intake (ADR-0025).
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

// fixturesCmd builds the local integration snapshot (capability integration-testing).
func fixturesCmd(args []string, stdout io.Writer) error {
	const synopsis = "fixtures [--engine <engine>] [--from <export dir>] [--rebuild]"
	fs := flag.NewFlagSet("fixtures", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	o := fixtures.Options{Root: ".", Out: stdout}
	fs.StringVar(&o.Engine, "engine", "podman", "container engine")
	fs.StringVar(&o.From, "from", "", "a server export (make export) to copy the enabled items from")
	fs.BoolVar(&o.Rebuild, "rebuild", false, "replace an existing snapshot")
	if err := fs.Parse(args); err != nil || fs.NArg() != 0 {
		return cli.Usage("fixtures", synopsis)
	}
	return fixtures.Build(cmdrun.Exec{Dir: "."}, o)
}

// snapshotCheckCmd stops the integration suite when the local dumps are not the
// snapshot expected.yaml describes.
func snapshotCheckCmd(args []string, stdout io.Writer) error {
	if len(args) != 0 {
		return cli.Usage("snapshot-check", "snapshot-check")
	}
	return snapshot.Check(".")
}

// docsCheckCmd fails on a dangling internal link of the HTML reference or of the
// rendered AsciiDoc reference, and on a handwritten section missing from the
// rendered AsciiDoc reference (capability api-docs).
func docsCheckCmd(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("docs-check", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	htmlRef := fs.String("html", "", "HTML reference")
	rendered := fs.String("rendered", "", "rendered AsciiDoc reference")
	if err := fs.Parse(args); err != nil || fs.NArg() != 0 || *htmlRef == "" || *rendered == "" {
		return cli.Usage("docs-check", "docs-check --html <index.html> --rendered <asciidoc.html>")
	}
	page, err := os.ReadFile(*htmlRef)
	if err != nil {
		return cli.Fail("docs-check", *htmlRef, "file is missing")
	}
	out, err := os.ReadFile(*rendered)
	if err != nil {
		return cli.Fail("docs-check", *rendered, "file is missing")
	}
	if err := report("docs-check", *htmlRef, "dangling internal link(s)", docscheck.Anchors(page), stdout); err != nil {
		return err
	}
	if err := report("docs-check", *rendered, "dangling internal link(s)", docscheck.Anchors(out), stdout); err != nil {
		return err
	}
	return report("docs-check", *rendered, "missing section(s)", docscheck.Sections(out), stdout)
}

// bumpCheckCmd checks VERSION against the latest release tag (capability release-versioning).
func bumpCheckCmd(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("bump-check", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	r := release.Repo{Root: ".", R: cmdrun.Exec{Dir: "."}}
	fs.StringVar(&r.Engine, "engine", "podman", "container engine")
	fs.StringVar(&r.Oasdiff, "oasdiff", "", "oasdiff image by digest")
	if err := fs.Parse(args); err != nil || fs.NArg() != 0 || r.Oasdiff == "" {
		return cli.Usage("bump-check", "bump-check --oasdiff <image@digest> [--engine <engine>]")
	}
	msg, err := release.BumpCheck(r)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintln(stdout, msg); err != nil {
		return cli.Fail("bump-check", "stdout", err.Error())
	}
	return nil
}

// changelogToolingCmd writes the Tooling lines into CHANGELOG.md (capability changelog).
func changelogToolingCmd(args []string, stdout io.Writer) error {
	if len(args) != 0 {
		return cli.Usage("changelog-tooling", "changelog-tooling")
	}
	return release.ChangelogTooling(release.Repo{Root: ".", R: cmdrun.Exec{Dir: "."}})
}

// releasePrepCmd prepares CHANGELOG.md and VERSION for a release (capability changelog).
func releasePrepCmd(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("release-prep", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	version := fs.String("version", "", "release version x.y.z")
	date := fs.String("date", time.Now().Format("2006-01-02"), "release date")
	if err := fs.Parse(args); err != nil || fs.NArg() != 0 || *version == "" {
		return cli.Usage("release-prep", "release-prep --version <x.y.z> [--date <YYYY-MM-DD>]")
	}
	msg, err := release.Prep(release.Repo{Root: ".", R: cmdrun.Exec{Dir: "."}}, *version, *date)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintln(stdout, msg); err != nil {
		return cli.Fail("release-prep", "stdout", err.Error())
	}
	return nil
}

// releaseNotesCmd checks a release tag against VERSION and master and writes its
// changelog section as the release notes (capability release-versioning).
func releaseNotesCmd(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("release-notes", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	tag := fs.String("tag", "", "release tag sdk/vX.Y.Z")
	out := fs.String("out", "", "notes file to write")
	if err := fs.Parse(args); err != nil || fs.NArg() != 0 || *tag == "" || *out == "" {
		return cli.Usage("release-notes", "release-notes --tag <sdk/vX.Y.Z> --out <file>")
	}
	notes, err := release.Notes(release.Repo{Root: ".", R: cmdrun.Exec{Dir: "."}}, *tag)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(*out), 0o755); err != nil {
		return cli.Fail("release-notes", *out, err.Error())
	}
	if err := os.WriteFile(*out, []byte(notes), 0o644); err != nil {
		return cli.Fail("release-notes", *out, err.Error())
	}
	if _, err := fmt.Fprintf(stdout, "release-notes: %s notes written to %s\n", *tag, *out); err != nil {
		return cli.Fail("release-notes", "stdout", err.Error())
	}
	return nil
}

// compatCmd regenerates the README compatibility table (capability compatibility-table).
func compatCmd(args []string, stdout io.Writer) error {
	if len(args) != 0 {
		return cli.Usage("compat", "compat")
	}
	return release.Compat(".")
}

// lockImage prints the runnable reference of the pinned serve or ingest image.
func lockImage(args []string, stdout io.Writer) error {
	if len(args) != 1 {
		return cli.Usage("lock image", "lock image serve|ingest")
	}
	l, err := lock.Read(lock.Path)
	if err != nil {
		return cli.Fail("lock image", lock.Path, "cannot be read: "+err.Error())
	}
	ref, err := l.ImageRef(args[0])
	if err != nil {
		return cli.Fail("lock image", lock.Path, err.Error())
	}
	if _, err := fmt.Fprintln(stdout, ref); err != nil {
		return cli.Fail("lock image", "stdout", err.Error())
	}
	return nil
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
