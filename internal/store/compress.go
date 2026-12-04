package store

import (
	"fmt"
	"sync"

	"github.com/klauspost/compress/zstd"
)

// The encoder and decoder are created once. EncodeAll and DecodeAll are safe
// for concurrent use, so every caller shares them. The encoder uses zstd's
// default level and no dictionary.
var (
	encoder = sync.OnceValues(newEncoder)
	decoder = sync.OnceValues(func() (*zstd.Decoder, error) { return zstd.NewReader(nil) })
)

// Concurrency 1 keeps one encoder state (about 18 MB for an input over one
// block) instead of one per GOMAXPROCS; records compress one at a time on the
// load goroutine, so more states would only add retained heap.
func newEncoder() (*zstd.Encoder, error) {
	return zstd.NewWriter(nil, zstd.WithEncoderConcurrency(1))
}

// Compress returns b compressed with zstd at the default level. It is safe
// for concurrent use.
//
// It panics only if the encoder cannot be built, which cannot happen:
// zstd.NewWriter fails only on an invalid option, and the one it gets is valid.
func Compress(b []byte) []byte {
	e, err := encoder()
	if err != nil {
		panic(fmt.Sprintf("store: build zstd encoder: %v", err))
	}
	return e.EncodeAll(b, nil)
}

// Decompress returns the bytes that Compress turned into b. It returns an
// error for input that is not a zstd frame. It is safe for concurrent use.
func Decompress(b []byte) ([]byte, error) {
	d, err := decoder()
	if err != nil {
		return nil, fmt.Errorf("build zstd decoder: %w", err)
	}
	out, err := d.DecodeAll(b, nil)
	if err != nil {
		return nil, fmt.Errorf("decompress: %w", err)
	}
	return out, nil
}
