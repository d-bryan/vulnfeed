package release

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/cli"
	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/lock"
)

// Prep prepares the release of version on date: CHANGELOG.md gets its heading
// and VERSION the number (capability changelog; design D4). It creates no tag;
// make release-prep regenerates the SDKs, docs and table afterwards.
func Prep(r Repo, version, date string) (string, error) {
	const sub = "release-prep"
	l, err := lock.Read(filepath.Join(r.Root, lock.Path))
	if err != nil {
		return "", cli.Fail(sub, lock.Path, "cannot be read: "+err.Error())
	}
	if l.Server.Source == "local" {
		return "", cli.Fail(sub, lock.Path, fmt.Sprintf("the pin of %s is local; a release needs a pin of a GitHub release of %s (make pin TAG=<tag>, ADR-0014); nothing changed", l.Server.Tag, l.Server.Repo))
	}
	next, err := parse(version)
	if err != nil {
		return "", cli.Fail(sub, "VERSION", err.Error())
	}
	tag, err := r.latestTag()
	if err != nil {
		return "", cli.Fail(sub, "git", err.Error())
	}
	if err := ChangelogTooling(r); err != nil {
		return "", err
	}

	path := filepath.Join(r.Root, Changelog)
	raw, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		raw = []byte("# Changelog\n")
	} else if err != nil {
		return "", cli.Fail(sub, Changelog, err.Error())
	}
	doc := parseChangelog(string(raw))
	heading := fmt.Sprintf("## %s - %s", next, date)
	if i := doc.find(unreleased); i >= 0 {
		doc.sections[i].heading = heading
	} else if doc.find(heading) < 0 {
		line := "No changes since the previous release."
		if tag == "" {
			line = fmt.Sprintf("First release, generated from `%s` %s.", l.Server.Repo, l.Server.Tag)
		}
		doc.sections = append([]section{{heading: heading, body: line}}, doc.sections...)
	}
	if err := os.WriteFile(path, []byte(doc.render()), 0o644); err != nil {
		return "", cli.Fail(sub, Changelog, err.Error())
	}
	if err := os.WriteFile(filepath.Join(r.Root, VersionFile), []byte(next.String()+"\n"), 0o644); err != nil {
		return "", cli.Fail(sub, VersionFile, err.Error())
	}
	return fmt.Sprintf("prepared %s: %s has %q and VERSION is %s; no tag was created", next, Changelog, heading, next), nil
}
