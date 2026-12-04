package store

import (
	"encoding/hex"
	"fmt"
	"io"
	"path/filepath"
	"time"
)

// generationRandomBytes is the number of random bytes in a generation name,
// written as eight lower-case hex digits.
const generationRandomBytes = 4

// ItemDir returns the directory that holds one item's generations and its
// CURRENT file.
func ItemDir(root, source, item string) string {
	return filepath.Join(root, source, item)
}

// newGeneration returns a generation file name,
// <UTC yyyymmddThhmmssZ>-<8 lower-case hex>.sqlite, drawing the hex digits
// from rnd.
func newGeneration(now time.Time, rnd io.Reader) (string, error) {
	var b [generationRandomBytes]byte
	if _, err := io.ReadFull(rnd, b[:]); err != nil {
		return "", fmt.Errorf("read random bytes for a generation name: %w", err)
	}
	return now.UTC().Format("20060102T150405Z") + "-" + hex.EncodeToString(b[:]) + ".sqlite", nil
}
