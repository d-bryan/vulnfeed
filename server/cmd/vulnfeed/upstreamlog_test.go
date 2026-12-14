package main

import (
	"bytes"
	"errors"
	"testing"

	"github.com/inconshreveable/log15"
)

// upstreamLogger returns a log15 logger whose lines go through the bridge
// into a JSON logger writing to buf.
func upstreamLogger(buf *bytes.Buffer) log15.Logger {
	l := log15.New()
	l.SetHandler(upstreamLogHandler(newLogger(buf)))
	return l
}

// Spec service-cli, "Structured logs" (design D6): log15 levels map onto
// ours, and DEBUG is dropped at our INFO threshold.
func TestUpstreamLogLevels(t *testing.T) {
	var buf bytes.Buffer
	l := upstreamLogger(&buf)
	l.Crit("crit")
	l.Error("error")
	l.Warn("warn")
	l.Info("info")
	l.Debug("debug")

	lines := decodeLogLines(t, &buf)
	want := []struct{ msg, level string }{
		{"crit", "ERROR"}, {"error", "ERROR"}, {"warn", "WARN"}, {"info", "INFO"},
	}
	if len(lines) != len(want) {
		t.Fatalf("got %d lines, want %d: %v", len(lines), len(want), lines)
	}
	for i, w := range want {
		if lines[i]["msg"] != w.msg || lines[i]["level"] != w.level {
			t.Errorf("line %d = %v, want msg %q level %s", i, lines[i], w.msg, w.level)
		}
	}
}

// Spec service-cli, "Structured logs": scenario "Upstream log line". The
// upstream key err becomes error, other pairs are kept, and every line says
// it came from upstream.
func TestUpstreamLogErrKey(t *testing.T) {
	var buf bytes.Buffer
	upstreamLogger(&buf).Warn("Failed to fetch", "err", errors.New("connection reset"), "url", "https://example.test/feed")

	lines := decodeLogLines(t, &buf)
	if len(lines) != 1 {
		t.Fatalf("got %d lines, want 1", len(lines))
	}
	l := lines[0]
	if l["level"] != "WARN" || l["msg"] != "Failed to fetch" || l["error"] != "connection reset" ||
		l["url"] != "https://example.test/feed" || l["logger"] != "upstream" {
		t.Errorf("line = %v", l)
	}
	if _, ok := l["err"]; ok {
		t.Errorf("line keeps the key err: %v", l)
	}
	for _, k := range []string{"time", "level", "msg"} {
		if _, ok := l[k]; !ok {
			t.Errorf("line has no %q: %v", k, l)
		}
	}
}

// Spec service-cli, "Structured logs": after run() starts a subcommand, a
// log line from an upstream library reaches standard error as JSON and
// standard output receives nothing.
func TestUpstreamLogNotOnStdout(t *testing.T) {
	t.Cleanup(func() { log15.Root().SetHandler(log15.DiscardHandler()) })
	var stdout, stderr bytes.Buffer
	if code := run(t.Context(), []string{"spec", "--out", t.TempDir()}, &stdout, &stderr); code != 0 {
		t.Fatalf("spec exit code = %d: %s", code, stderr.String())
	}
	stderr.Reset()

	log15.Warn("The fetched OVAL has not been updated for 3 days", "err", errors.New("stale"))

	if stdout.Len() != 0 {
		t.Errorf("stdout = %q, want empty", stdout.String())
	}
	lines := decodeLogLines(t, &stderr)
	if len(lines) != 1 || lines[0]["error"] != "stale" || lines[0]["logger"] != "upstream" {
		t.Errorf("stderr lines = %v", lines)
	}
}
