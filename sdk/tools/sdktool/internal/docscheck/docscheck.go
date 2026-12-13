// Package docscheck checks the generated API references (capability api-docs;
// add-api-docs design D4): no internal link of the HTML reference points at a
// missing anchor, and the rendered AsciiDoc reference has every handwritten
// section.
package docscheck

import (
	"fmt"
	"html"
	"regexp"
	"sort"
	"strings"
)

// SectionTitles are the handwritten sections of SPEC-004 section 4.2.
var SectionTitles = []string{"Introduction", "Sources and staleness", "Paging", "Errors", "OVAL families and releases"}

var (
	internalLink = regexp.MustCompile(`href\s*=\s*["']#([^"']*)["']`)
	anchor       = regexp.MustCompile(`\b(?:id|name)\s*=\s*["']([^"']*)["']`)
	heading      = regexp.MustCompile(`(?s)<h[1-6][^>]*>(.*?)</h[1-6]>`)
	tag          = regexp.MustCompile(`<[^>]+>`)
	number       = regexp.MustCompile(`^[0-9]+(?:\.[0-9]+)*\.\s+`)
)

// Anchors returns one line per internal link whose target does not exist.
func Anchors(page []byte) []string {
	text := string(page)
	ids := map[string]bool{}
	for _, m := range anchor.FindAllStringSubmatch(text, -1) {
		ids[html.UnescapeString(m[1])] = true
	}
	seen := map[string]bool{}
	var out []string
	for _, m := range internalLink.FindAllStringSubmatch(text, -1) {
		target := html.UnescapeString(m[1])
		if target == "" || ids[target] || seen[target] {
			continue
		}
		seen[target] = true
		out = append(out, fmt.Sprintf("link %q has no element with id or name %q", "#"+target, target))
	}
	sort.Strings(out)
	return out
}

// Sections returns one line per handwritten section title missing from the
// headings of the rendered reference.
func Sections(rendered []byte) []string {
	have := map[string]bool{}
	for _, m := range heading.FindAllStringSubmatch(string(rendered), -1) {
		title := strings.TrimSpace(html.UnescapeString(tag.ReplaceAllString(m[1], "")))
		have[number.ReplaceAllString(title, "")] = true
	}
	var out []string
	for _, title := range SectionTitles {
		if !have[title] {
			out = append(out, fmt.Sprintf("rendered reference lacks the section %q", title))
		}
	}
	return out
}
