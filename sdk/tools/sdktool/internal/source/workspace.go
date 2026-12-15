package source

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/cli"
	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/run"
)

// Workspace reads the server's spec files, and the repository's version, from
// the same checkout as the SDK (MR-SDK-020, ADR-0025, ADR-0028): the server
// lives beside the SDK in the monorepo.
type Workspace struct {
	R    run.Runner // runs git with the SDK directory as its working directory
	Root string     // the SDK directory
	// Dir is where the server keeps its API files, relative to Root and in
	// slash form, for example "../server/api". git resolves a path that starts
	// with ./ or ../ from the working directory, so the same value serves as
	// a pathspec and inside <rev>:<path>.
	Dir string
	// VersionFile is the repository's VERSION file, relative to Root in slash
	// form, for example "../VERSION".
	VersionFile string
	// FromHead reads the files, and VersionFile, as committed at HEAD instead of
	// from the working tree, so a CI run cannot pick up an uncommitted edit.
	FromHead bool
}

// Snapshot is the server's spec as one intake reads it.
type Snapshot struct {
	// Commit is the last commit that changed one of the files, not HEAD: a
	// committed lock cannot name the commit that contains it, so HEAD would
	// make every intake stale one commit later (DEV-32, after DEV-10).
	Commit string
	// Dirty is set when the working tree files differ from Commit.
	Dirty bool
	// Version is "v" and the content of the version file. It is not read from a
	// tag: the release's own CI runs on the tagged commit, and the intake must
	// give the same bytes before and after the tag is pushed (ADR-0028).
	Version string
	// Diverged is set when the tag Version exists and the files at it are not
	// the files at Commit.
	Diverged bool
	// Date is Commit's committer date, YYYY-MM-DD.
	Date string
	// Files holds each requested file's bytes by name.
	Files map[string][]byte
}

// Label is the server version the SDK reports as SERVER_TAG: the version, plus
// the short commit as semver build metadata when the version's tag exists and
// its spec differs or the working tree has uncommitted edits, and "-dirty" for
// those edits.
func (s Snapshot) Label() string {
	label := s.Version
	if s.Diverged || s.Dirty {
		label += "+" + s.Commit[:min(7, len(s.Commit))]
	}
	if s.Dirty {
		label += "-dirty"
	}
	return label
}

// versionPattern is X.Y.Z with no leading zeros, the form of the VERSION file.
var versionPattern = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)

// Read reads the named files from w.Dir.
func (w Workspace) Read(names ...string) (Snapshot, error) {
	if w.Dir == "" || path.IsAbs(w.Dir) {
		return Snapshot{}, cli.Fail(sub, w.Dir, "the server's API directory must be relative to the SDK directory")
	}
	if _, err := w.git("rev-parse", "--git-dir"); err != nil {
		return Snapshot{}, cli.Fail(sub, w.Root, "not a git repository")
	}
	if w.VersionFile == "" || path.IsAbs(w.VersionFile) {
		return Snapshot{}, cli.Fail(sub, w.VersionFile, "the version file must be relative to the SDK directory")
	}
	version, err := w.version()
	if err != nil {
		return Snapshot{}, err
	}
	specs := make([]string, len(names))
	for i, n := range names {
		specs[i] = w.rel(n)
	}

	out, err := w.git(append([]string{"log", "-1", "--format=%H", "HEAD", "--"}, specs...)...)
	if err != nil {
		return Snapshot{}, cli.Fail(sub, w.Dir, "cannot read the git log: "+err.Error())
	}
	s := Snapshot{Version: version, Commit: strings.TrimSpace(string(out)), Files: map[string][]byte{}}
	if s.Commit == "" {
		return Snapshot{}, cli.Fail(sub, w.Dir, fmt.Sprintf("no commit holds %s", strings.Join(names, " or ")))
	}
	if out, err = w.git("show", "-s", "--format=%cs", s.Commit); err != nil {
		return Snapshot{}, cli.Fail(sub, w.Dir, "cannot read the commit date: "+err.Error())
	}
	s.Date = strings.TrimSpace(string(out))

	if !w.FromHead {
		out, err := w.git(append([]string{"status", "--porcelain", "--"}, specs...)...)
		if err != nil {
			return Snapshot{}, cli.Fail(sub, w.Dir, "cannot read the working tree status: "+err.Error())
		}
		s.Dirty = strings.TrimSpace(string(out)) != ""
	}

	for _, n := range names {
		var b []byte
		if w.FromHead {
			b, err = w.git("show", "HEAD:"+w.rel(n))
		} else {
			b, err = os.ReadFile(filepath.Join(w.Root, filepath.FromSlash(w.rel(n))))
		}
		if err != nil {
			return Snapshot{}, cli.Fail(sub, w.rel(n), "file is missing")
		}
		s.Files[n] = b
	}

	// The tag's own files decide, not its place in the history: a tag that is
	// absent changes nothing, so the label is the same before the tag exists.
	tag := "refs/tags/" + s.Version
	if _, err := w.git("rev-parse", "--verify", "--quiet", tag+"^{commit}"); err == nil {
		for _, n := range names {
			at, err1 := w.git("rev-parse", "--verify", "--quiet", tag+":"+w.rel(n))
			now, err2 := w.git("rev-parse", "--verify", "--quiet", s.Commit+":"+w.rel(n))
			if err1 != nil || err2 != nil || string(at) != string(now) {
				s.Diverged = true
			}
		}
	}
	return s, nil
}

// At returns a file of w.Dir as committed at commit.
func (w Workspace) At(commit, name string) ([]byte, error) {
	b, err := w.git("show", commit+":"+w.rel(name))
	if err != nil {
		return nil, cli.Fail(sub, w.rel(name), fmt.Sprintf("cannot be read at %s, the commit of the previous lock (a shallow checkout lacks it): %v", commit, err))
	}
	return b, nil
}

// version returns "v" and the content of the version file, which must hold
// X.Y.Z and nothing else: the value ends up in the lock and in every SDK.
func (w Workspace) version() (string, error) {
	var b []byte
	var err error
	if w.FromHead {
		b, err = w.git("show", "HEAD:"+w.relPath(w.VersionFile))
	} else {
		b, err = os.ReadFile(filepath.Join(w.Root, filepath.FromSlash(w.VersionFile)))
	}
	if err != nil {
		return "", cli.Fail(sub, w.VersionFile, "file is missing")
	}
	v := strings.TrimSpace(string(b))
	if !versionPattern.MatchString(v) {
		return "", cli.Fail(sub, w.VersionFile, fmt.Sprintf("holds %q, want a version X.Y.Z such as 0.4.0", v))
	}
	return "v" + v, nil
}

// rel is a file of w.Dir as git resolves it from the SDK directory.
func (w Workspace) rel(name string) string { return w.relPath(path.Join(w.Dir, name)) }

// relPath is a path relative to the SDK directory as git resolves it from there.
func (w Workspace) relPath(name string) string {
	p := path.Clean(name)
	if !strings.HasPrefix(p, "../") {
		p = "./" + p
	}
	return p
}

func (w Workspace) git(args ...string) ([]byte, error) {
	return w.R.Run("git", append([]string{"-C", w.Root}, args...))
}
