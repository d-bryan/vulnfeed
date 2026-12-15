package release

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/cli"
	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/lock"
)

const (
	versionsEnv = "tools/versions.env"
	readmeFile  = "README.md"
	startMarker = "<!-- compat:start -->"
	endMarker   = "<!-- compat:end -->"
)

var (
	goDirective  = regexp.MustCompile(`(?m)^go\s+(\S+)\s*$`)
	goPkgVersion = regexp.MustCompile(`(?m)Package version:\s*(\S+)`)
	pomVersion   = regexp.MustCompile(`<version>([^<]+)</version>`)
	pomJava      = regexp.MustCompile(`<maven\.compiler\.(?:release|source)>([^<]+)</maven\.compiler\.(?:release|source)>`)
	pyVersion    = regexp.MustCompile(`(?m)^version\s*=\s*"([^"]+)"`)
	pyRequires   = regexp.MustCompile(`(?m)^requires-python\s*=\s*"([^"]+)"`)
)

// sdkFacts are one SDK's package version and minimum runtime, from its build files.
type sdkFacts struct{ version, runtime string }

// Compat regenerates the table between the README markers (capability
// compatibility-table; design D5). It writes nothing when it fails.
func Compat(root string) error {
	const sub = "compat"
	read := func(rel string) (string, error) {
		b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			return "", cli.Fail(sub, rel, "file is missing")
		}
		return string(b), nil
	}
	versionText, err := read(VersionFile)
	if err != nil {
		return err
	}
	version := strings.TrimSpace(versionText)
	l, err := lock.Read(filepath.Join(root, lock.Path))
	if err != nil {
		return cli.Fail(sub, lock.Path, "cannot be read: "+err.Error())
	}
	env, err := read(versionsEnv)
	if err != nil {
		return err
	}
	generator := imageTag(envValue(env, "OPENAPI_GENERATOR_IMAGE"))

	facts := map[string]sdkFacts{}
	var errs []string
	for _, target := range []string{"typescript-fetch", "typescript-angular", "go", "java", "python"} {
		f, err := readFacts(root, target)
		if err != nil {
			return cli.Fail(sub, target, err.Error())
		}
		if f.version != version {
			errs = append(errs, fmt.Sprintf("%s declares %s", target, f.version))
		}
		facts[target] = f
	}
	if len(errs) > 0 {
		return cli.Fail(sub, VersionFile, fmt.Sprintf("is %s, but %s; run make generate", version, strings.Join(errs, ", ")))
	}

	var b strings.Builder
	b.WriteString("| SDK | SDK version | Spec version | Server version | Generator | Minimum runtime |\n")
	b.WriteString("|---|---|---|---|---|---|\n")
	for _, target := range []string{"typescript-fetch", "typescript-angular", "go", "java", "python"} {
		_, _ = fmt.Fprintf(&b, "| %s | %s | %s | %s | %s | %s |\n", target, facts[target].version, l.OpenAPI.InfoVersion, l.Server.Tag, generator, facts[target].runtime)
	}

	text, err := read(readmeFile)
	if err != nil {
		return err
	}
	start := strings.Index(text, startMarker)
	end := strings.Index(text, endMarker)
	switch {
	case start < 0:
		return cli.Fail(sub, readmeFile, "has no "+startMarker+" marker; nothing changed")
	case end < 0:
		return cli.Fail(sub, readmeFile, "has no "+endMarker+" marker; nothing changed")
	case end < start:
		return cli.Fail(sub, readmeFile, "has "+endMarker+" before "+startMarker+"; nothing changed")
	}
	updated := text[:start+len(startMarker)] + "\n" + b.String() + text[end:]
	if updated == text {
		return nil
	}
	if err := os.WriteFile(filepath.Join(root, readmeFile), []byte(updated), 0o644); err != nil {
		return cli.Fail(sub, readmeFile, err.Error())
	}
	return nil
}

// envValue returns the value of key in the text of tools/versions.env, or "".
func envValue(env, key string) string {
	for _, line := range strings.Split(env, "\n") {
		if k, v, ok := strings.Cut(strings.TrimSpace(line), "="); ok && k == key {
			return v
		}
	}
	return ""
}

// imageTag shows an image by its tag without "v", as the table lists the generator.
func imageTag(image string) string {
	if i := strings.LastIndex(image, ":"); i >= 0 {
		return strings.TrimPrefix(image[i+1:], "v")
	}
	return image
}

// readFacts reads a target's package version and minimum runtime.
func readFacts(root, target string) (sdkFacts, error) {
	file := func(rel string) (string, error) {
		b, err := os.ReadFile(filepath.Join(root, target, rel))
		if err != nil {
			return "", fmt.Errorf("%s is missing", rel)
		}
		return string(b), nil
	}
	match := func(re *regexp.Regexp, text, what string) (string, error) {
		m := re.FindStringSubmatch(text)
		if m == nil {
			return "", fmt.Errorf("no %s", what)
		}
		return strings.TrimSpace(m[1]), nil
	}
	switch target {
	case "typescript-fetch", "typescript-angular":
		text, err := file("package.json")
		if err != nil {
			return sdkFacts{}, err
		}
		var pkg struct {
			Version          string            `json:"version"`
			Engines          map[string]string `json:"engines"`
			PeerDependencies map[string]string `json:"peerDependencies"`
		}
		if err := json.Unmarshal([]byte(text), &pkg); err != nil {
			return sdkFacts{}, fmt.Errorf("package.json: %v", err)
		}
		runtime := "not declared"
		if target == "typescript-angular" && pkg.PeerDependencies["@angular/core"] != "" {
			runtime = "Angular " + pkg.PeerDependencies["@angular/core"]
		} else if node := pkg.Engines["node"]; node != "" {
			runtime = "Node " + node
		}
		return sdkFacts{version: pkg.Version, runtime: runtime}, nil
	case "go":
		mod, err := file("go.mod")
		if err != nil {
			return sdkFacts{}, err
		}
		readme, err := file("README.md")
		if err != nil {
			return sdkFacts{}, err
		}
		goVersion, err := match(goDirective, mod, "go directive in go.mod")
		if err != nil {
			return sdkFacts{}, err
		}
		v, err := match(goPkgVersion, readme, "Package version in README.md")
		return sdkFacts{version: v, runtime: "Go " + goVersion}, err
	case "java":
		pom, err := file("pom.xml")
		if err != nil {
			return sdkFacts{}, err
		}
		v, err := match(pomVersion, pom, "version in pom.xml")
		if err != nil {
			return sdkFacts{}, err
		}
		java, err := match(pomJava, pom, "maven.compiler.source in pom.xml")
		return sdkFacts{version: v, runtime: "Java " + java}, err
	default:
		py, err := file("pyproject.toml")
		if err != nil {
			return sdkFacts{}, err
		}
		v, err := match(pyVersion, py, "version in pyproject.toml")
		if err != nil {
			return sdkFacts{}, err
		}
		requires, err := match(pyRequires, py, "requires-python in pyproject.toml")
		return sdkFacts{version: v, runtime: "Python " + requires}, err
	}
}
