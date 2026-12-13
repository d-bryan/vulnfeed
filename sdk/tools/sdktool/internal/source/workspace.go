package source

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/cli"
	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/run"
)

// Workspace reads the server's spec files from the same checkout as the SDK
// (MR-SDK-020, ADR-0025): the server lives beside the SDK in the monorepo.
type Workspace struct {
	R    run.Runner // runs git with the SDK directory as its working directory
	Root string     // the SDK directory
	// Dir is where the server keeps its API files, relative to Root and in
	// slash form, for example "../server/api". git resolves a path that starts
	// with ./ or ../ from the working directory, so the same value serves as
	// a pathspec and inside <rev>:<path>.
	Dir string
	// FromHead reads the files as committed at HEAD instead of from the working
	// tree, so a CI run cannot pick up an uncommitted edit.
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
	// Version is the highest server release tag merged into HEAD, without its
	// server/ prefix: server/v* once the server releases from the monorepo,
	// else the server's legacy unprefixed v* tags.
	Version string
	// Released is set when the files at Version's tag are the files at Commit.
	Released bool
	// Date is Commit's committer date, YYYY-MM-DD.
	Date string
	// Files holds each requested file's bytes by name.
	Files map[string][]byte
}

// Label is the server version the SDK reports as SERVER_TAG: the release tag
// when the files are a release's, else the release plus the short commit, as
// semver build metadata, and "-dirty" for uncommitted edits.
func (s Snapshot) Label() string {
	if s.Released && !s.Dirty {
		return s.Version
	}
	label := s.Version + "+" + s.Commit[:min(7, len(s.Commit))]
	if s.Dirty {
		label += "-dirty"
	}
	return label
}

// serverTag is a server release tag: server/vX.Y.Z, or a legacy vX.Y.Z.
var serverTag = regexp.MustCompile(`^(server/)?v([0-9]+)\.([0-9]+)\.([0-9]+)$`)

// Read reads the named files from w.Dir.
func (w Workspace) Read(names ...string) (Snapshot, error) {
	if w.Dir == "" || path.IsAbs(w.Dir) {
		return Snapshot{}, cli.Fail(sub, w.Dir, "the server's API directory must be relative to the SDK directory")
	}
	if _, err := w.git("rev-parse", "--git-dir"); err != nil {
		return Snapshot{}, cli.Fail(sub, w.Root, "not a git repository")
	}
	specs := make([]string, len(names))
	for i, n := range names {
		specs[i] = w.rel(n)
	}

	out, err := w.git(append([]string{"log", "-1", "--format=%H", "HEAD", "--"}, specs...)...)
	if err != nil {
		return Snapshot{}, cli.Fail(sub, w.Dir, "cannot read the git log: "+err.Error())
	}
	s := Snapshot{Commit: strings.TrimSpace(string(out)), Files: map[string][]byte{}}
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

	tag, err := w.latestRelease()
	if err != nil {
		return Snapshot{}, err
	}
	s.Version = strings.TrimPrefix(tag, "server/")
	s.Released = true
	for _, n := range names {
		at, err1 := w.git("rev-parse", "--verify", "--quiet", tag+":"+w.rel(n))
		now, err2 := w.git("rev-parse", "--verify", "--quiet", s.Commit+":"+w.rel(n))
		if err1 != nil || err2 != nil || string(at) != string(now) {
			s.Released = false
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

// latestRelease returns the highest server release tag merged into HEAD. A
// server/v* tag wins over a legacy v* tag of the same version.
func (w Workspace) latestRelease() (string, error) {
	out, err := w.git("tag", "--merged", "HEAD", "--list", "server/v*", "v*")
	if err != nil {
		return "", cli.Fail(sub, "git", "cannot list tags: "+err.Error())
	}
	best, bestKey := "", [4]int{-1}
	for _, tag := range strings.Fields(string(out)) {
		m := serverTag.FindStringSubmatch(tag)
		if m == nil {
			continue
		}
		var key [4]int
		for i, part := range m[2:5] {
			key[i], _ = strconv.Atoi(part)
		}
		if m[1] != "" {
			key[3] = 1
		}
		if less(bestKey, key) {
			best, bestKey = tag, key
		}
	}
	if best == "" {
		return "", cli.Fail(sub, "git", "no server release tag (server/vX.Y.Z or vX.Y.Z) is merged into HEAD; fetch the tags (a shallow CI checkout has none)")
	}
	return best, nil
}

func less(a, b [4]int) bool {
	for i := range a {
		if a[i] != b[i] {
			return a[i] < b[i]
		}
	}
	return false
}

// rel is a file of w.Dir as git resolves it from the SDK directory.
func (w Workspace) rel(name string) string {
	p := path.Clean(path.Join(w.Dir, name))
	if !strings.HasPrefix(p, "../") {
		p = "./" + p
	}
	return p
}

func (w Workspace) git(args ...string) ([]byte, error) {
	return w.R.Run("git", append([]string{"-C", w.Root}, args...))
}
