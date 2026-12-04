package store

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"runtime"
	"slices"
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

func fillPseudoRandom(t *testing.T, b []byte, seed byte) {
	t.Helper()
	if _, err := rand.NewChaCha8([32]byte{seed}).Read(b); err != nil {
		t.Fatal(err)
	}
}

// A zstd encoder keeps one state of about 17 MB per unit of its concurrency
// (default GOMAXPROCS) once an input spans more than one block. Compress runs
// on one goroutine, so that retained state must not scale with GOMAXPROCS.
func TestEncoderRetainedHeapIsBounded(t *testing.T) {
	prev := runtime.GOMAXPROCS(16)
	t.Cleanup(func() { runtime.GOMAXPROCS(prev) })

	// Low-entropy pseudo-random bytes, so the encoder works through every block.
	in := make([]byte, 1<<20)
	fillPseudoRandom(t, in, 1)
	for i := range in {
		in[i] &= 15
	}

	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	e, err := newEncoder()
	if err != nil {
		t.Fatal(err)
	}
	// Sequential calls rotate through every pooled encoder state.
	var out []byte
	for range 32 {
		out = e.EncodeAll(in, out[:0])
	}
	runtime.GC()
	runtime.ReadMemStats(&after)
	runtime.KeepAlive(e)

	// One state is about 18 MB; sixteen would be about 283 MB.
	const limit = 64 << 20
	t.Logf("heap before %d MB, after %d MB", before.HeapAlloc>>20, after.HeapAlloc>>20)
	if after.HeapAlloc > before.HeapAlloc+limit {
		t.Errorf("encoder retains over %d MB after GC at GOMAXPROCS=16 (heap %d MB to %d MB)",
			limit>>20, before.HeapAlloc>>20, after.HeapAlloc>>20)
	}
}

func TestCompressRoundTripMultiBlock(t *testing.T) {
	// Larger than zstd's 128 KiB block, with repeats so the encoder emits
	// matches across blocks.
	chunk := make([]byte, 300<<10)
	fillPseudoRandom(t, chunk, 2)
	x := slices.Concat(chunk, chunk, chunk[:1000], chunk)
	got, err := Decompress(Compress(x))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, x) {
		t.Error("round trip changed the bytes")
	}
}
