package repocheck

import (
	"strings"
	"testing"
)

// data-demo.yml builds the ingest image with plain `docker build` and then
// runs it through compose, which reads the daemon's images and cannot pull
// localhost/. docker/setup-buildx-action makes a docker-container builder the
// current one, and a build with no --load on it leaves the image in BuildKit's
// cache only. So the builder is set up after the export and before the
// multi-platform push, and the login is there for the push.
func TestDataDemoSetsUpBuildxAfterTheExport(t *testing.T) {
	steps := readWorkflow(t, "data-demo.yml").Jobs["data-demo"].Steps
	index := func(match func(ciShapeStep) bool) int {
		found := -1
		for i, s := range steps {
			if match(s) {
				if found >= 0 {
					t.Errorf("steps %d and %d both match", found, i)
				}
				found = i
			}
		}
		return found
	}
	uses := func(action string) func(ciShapeStep) bool {
		return func(s ciShapeStep) bool { return strings.HasPrefix(s.Uses, action+"@") }
	}
	runs := func(command string) func(ciShapeStep) bool {
		return func(s ciShapeStep) bool { return strings.Contains(s.Run, command) }
	}
	image := index(runs("make image "))
	export := index(runs("make data-demo-export"))
	buildx := index(uses("docker/setup-buildx-action"))
	login := index(uses("docker/login-action"))
	push := index(uses("docker/build-push-action"))
	for name, at := range map[string]int{"make image": image, "make data-demo-export": export, "setup-buildx": buildx, "login": login, "build-push": push} {
		if at < 0 {
			t.Fatalf("data-demo.yml has no step for %s", name)
		}
	}
	if image >= export {
		t.Errorf("make image (step %d) must come before the export that runs it (%d)", image, export)
	}
	if export >= buildx {
		t.Errorf("setup-buildx (step %d) must come after make data-demo-export (%d): until then the daemon's own builder must hold the ingest image", buildx, export)
	}
	if buildx >= push {
		t.Errorf("setup-buildx (step %d) must come before build-push (%d)", buildx, push)
	}
	if login >= push {
		t.Errorf("login (step %d) must come before build-push (%d)", login, push)
	}
}
