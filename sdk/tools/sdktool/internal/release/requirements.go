package release

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const requirementPrefix = "### Requirement: "

// requirementLines lists each requirement of sdkCapabilities added, changed or
// removed since the latest tag, as `<capability>: "<title>" <change>`
// (capability changelog, "Requirement changes in the changelog"; ADR-0024).
func (r Repo) requirementLines() ([]string, error) {
	tag, err := r.latestTag()
	if err != nil || tag == "" {
		return nil, err
	}
	// A capability file the tag lacks is new: every requirement in it is added.
	out, err := r.R.Run("git", []string{"-C", r.Root, "ls-tree", "--name-only", tag, requirementsDir + "/"})
	if err != nil {
		return nil, fmt.Errorf("cannot list %s at %s: %v", requirementsDir, tag, err)
	}
	atTag := map[string]bool{}
	for _, line := range strings.Split(string(out), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			atTag[line] = true
		}
	}
	var lines []string
	for _, capability := range sdkCapabilities {
		rel := requirementsDir + "/" + capability + ".md"
		var before []byte
		if atTag[rel] {
			if before, err = r.atTag(tag, rel); err != nil {
				return nil, err
			}
		}
		now, err := os.ReadFile(filepath.Join(r.Root, filepath.FromSlash(rel)))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, fmt.Errorf("%s: %v", rel, err)
		}
		lines = append(lines, requirementChanges(capability, parseRequirements(before), parseRequirements(now))...)
	}
	return lines, nil
}

// requirements are the requirements of one capability file, in file order.
type requirements struct {
	titles []string
	text   map[string]string // title to the text below its heading, trimmed
}

func parseRequirements(b []byte) requirements {
	rs := requirements{text: map[string]string{}}
	title := ""
	var body []string
	flush := func() {
		if title != "" {
			if _, seen := rs.text[title]; !seen {
				rs.titles = append(rs.titles, title)
			}
			rs.text[title] = strings.TrimSpace(strings.Join(body, "\n"))
		}
		title, body = "", nil
	}
	for _, line := range strings.Split(string(b), "\n") {
		if t, ok := strings.CutPrefix(line, requirementPrefix); ok {
			flush()
			title = strings.TrimSpace(t)
			continue
		}
		// A heading of level two or three ends the requirement; scenarios are level four.
		if strings.HasPrefix(line, "## ") || strings.HasPrefix(line, "### ") {
			flush()
			continue
		}
		if title != "" {
			body = append(body, line)
		}
	}
	flush()
	return rs
}

// requirementChanges compares a capability's requirements at the tag with now:
// added and changed in the current order, then removed in the tag's order.
func requirementChanges(capability string, before, now requirements) []string {
	var out []string
	line := func(title, change string) string {
		return capability + `: "` + title + `" ` + change
	}
	for _, title := range now.titles {
		old, was := before.text[title]
		switch {
		case !was:
			out = append(out, line(title, "added"))
		case old != now.text[title]:
			out = append(out, line(title, "changed"))
		}
	}
	for _, title := range before.titles {
		if _, still := now.text[title]; !still {
			out = append(out, line(title, "removed"))
		}
	}
	return out
}
