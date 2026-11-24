package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"testing"
)

// decodeLogLines parses every line of buf as one JSON object.
func decodeLogLines(t *testing.T, buf *bytes.Buffer) []map[string]any {
	t.Helper()
	var lines []map[string]any
	sc := bufio.NewScanner(buf)
	for sc.Scan() {
		var m map[string]any
		if err := json.Unmarshal(sc.Bytes(), &m); err != nil {
			t.Fatalf("log line is not JSON: %q: %v", sc.Text(), err)
		}
		lines = append(lines, m)
	}
	return lines
}

// Spec service-cli, "Structured logs".
func TestLogLineIsJSON(t *testing.T) {
	var buf bytes.Buffer
	logger := newLogger(&buf)
	logger.Info("listening", "address", "127.0.0.1:8080")
	logger.Debug("hidden at INFO")
	logger.Error("write failed", "error", errors.New("disk full"))

	lines := decodeLogLines(t, &buf)
	if len(lines) != 2 {
		t.Fatalf("got %d lines, want 2 (DEBUG must be filtered at INFO)", len(lines))
	}
	for _, l := range lines {
		for _, k := range []string{"time", "level", "msg"} {
			if _, ok := l[k]; !ok {
				t.Errorf("log line %v has no %q", l, k)
			}
		}
	}
	if lines[1]["level"] != "ERROR" || lines[1]["error"] != "disk full" {
		t.Errorf("error line = %v, want level ERROR and error \"disk full\"", lines[1])
	}
}
