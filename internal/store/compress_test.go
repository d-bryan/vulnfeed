package store

import (
	"bytes"
	"fmt"
	"testing"
)

func TestCompressRoundTrip(t *testing.T) {
	var buf bytes.Buffer
	for buf.Len() < 64<<10 {
		fmt.Fprintf(&buf, `{"id":%d,"name":"CVE-2026-%04d","tags":["a","b"]}`, buf.Len(), buf.Len()%10000)
	}
	x := buf.Bytes()
	c := Compress(x)
	if len(c) >= len(x) {
		t.Errorf("compressed %d bytes to %d", len(x), len(c))
	}
	got, err := Decompress(c)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, x) {
		t.Error("round trip changed the bytes")
	}
	if _, err := Decompress([]byte("junk")); err == nil {
		t.Error("Decompress accepted junk")
	}
}
