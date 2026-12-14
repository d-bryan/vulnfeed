package docscheck

import (
	"reflect"
	"strings"
	"testing"
)

const page = `<html><body>
<a href="#top">top</a>
<h2 id="top">Top</h2>
<a href="#getCve">getCve</a>
<a name="getCve"></a>
<a href="https://example.org/#elsewhere">outside</a>
<a href='#gone'>gone</a>
</body></html>`

// Scenario: Dangling anchor
func TestDanglingAnchorIsReported(t *testing.T) {
	got := Anchors([]byte(page))
	want := []string{`link "#gone" has no element with id or name "gone"`}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Anchors = %v, want %v", got, want)
	}
}

func TestCompletePageHasNoFinding(t *testing.T) {
	if got := Anchors([]byte(strings.Replace(page, `<a href='#gone'>gone</a>`, "", 1))); len(got) != 0 {
		t.Fatalf("Anchors = %v", got)
	}
}

// Scenario: Rendered sections
func TestMissingSectionTitleIsNamed(t *testing.T) {
	// :numbered: puts the section number before the title.
	rendered := "<h2 id=\"_introduction\">1. Introduction</h2><h3>1.1. Sources and staleness</h3><h3>1.2. Paging</h3><h3>Errors</h3>"
	got := Sections([]byte(rendered))
	want := []string{`rendered reference lacks the section "OVAL families and releases"`}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Sections = %v, want %v", got, want)
	}
	if got := Sections([]byte(rendered + "<h2>OVAL families and releases</h2>")); len(got) != 0 {
		t.Fatalf("Sections = %v", got)
	}
}
