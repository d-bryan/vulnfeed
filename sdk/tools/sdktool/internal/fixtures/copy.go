package fixtures

import (
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// cloneFile copies src to dst as a copy-on-write clone where the filesystem
// supports one (APFS through cp -c, Btrfs and XFS through cp --reflink=auto),
// and as a plain copy otherwise. Never a hard link: a later change to an
// export must not reach the snapshot (ADR-0022).
func cloneFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	var flag string
	switch runtime.GOOS {
	case "darwin":
		flag = "-c"
	case "linux":
		flag = "--reflink=auto"
	}
	if flag != "" {
		if err := exec.Command("cp", flag, src, dst).Run(); err == nil {
			return nil
		}
		// A filesystem without clones: the plain copy below replaces any partial file.
	}
	return plainCopy(src, dst)
}

// plainCopy copies src's bytes to a new dst with mode 0644.
func plainCopy(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}

// copyTree copies every regular file under src whose slash-separated path
// relative to src keep accepts to the same path under dst.
func copyTree(src, dst string, keep func(rel string) bool, copyFile func(src, dst string) error) error {
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.Type().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		if !keep(filepath.ToSlash(rel)) {
			return nil
		}
		to := filepath.Join(dst, rel)
		if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
			return err
		}
		return copyFile(p, to)
	})
}

// derivePartial writes the partial snapshot: the full one without its OVAL
// items and without status/oval.json, so serve reports the enabled OVAL
// release never-loaded.
func derivePartial(full, partial string, copyFile func(src, dst string) error) error {
	return copyTree(full, partial, func(rel string) bool {
		return !strings.HasPrefix(rel, "oval/") && rel != "status/oval.json"
	}, copyFile)
}
