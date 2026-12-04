package oval

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strings"

	fetchutil "github.com/vulsio/goval-dictionary/fetcher/util"

	"github.com/d-bryan/vulnfeed/internal/store"
)

// sourceRecord is one definition as published: its element bytes, zstd
// compressed, and the SHA-256 (lowercase hex) of the uncompressed bytes.
type sourceRecord struct {
	zstd   []byte
	sha256 string
}

// redhatUnaffectedPrefix marks the definitions upstream's Red Hat converter
// skips; they get no record, since no definition row will point at one.
const redhatUnaffectedPrefix = "oval:com.redhat.unaffected:def:"

// captureSources keeps every <definition> element of a family's fetched
// files exactly as published (spec section 3, "Source records"), keyed by
// definition id. It returns nil for the families that keep no source:
// alpine, amazon and fedora.
//
// Files are read in the order the family's converter reads them, and the
// first id wins: redhatFiles order for Red Hat (upstream's ConvertToModel),
// fetched.Files order otherwise. Oracle's file holds every Oracle Linux
// release, so its map covers definitions of releases the build drops; a
// caller looks up by the ids of the roots it keeps.
//
// It must run before f.build: buildSUSE clears each Body. It holds only
// compressed copies, never the body, and does not modify fetched. An empty
// Body is an error, so a capture after a SUSE build fails instead of
// returning an empty map.
func captureSources(f *family, rel string, fetched Fetched) (map[string]sourceRecord, error) {
	var files []fetchutil.FetchResult
	switch f.name {
	case "redhat":
		// The build keeps the last file of a name (a map keyed by name), so
		// the capture does too.
		byName := make(map[string]fetchutil.FetchResult, len(fetched.Files))
		for _, file := range fetched.Files {
			byName[fileName(file.URL)] = file
		}
		for _, name := range redhatFiles(rel) {
			if file, ok := byName[name]; ok {
				files = append(files, file)
			}
		}
	case "debian", "ubuntu", "oracle", "suse-enterprise-server", "opensuse-leap":
		files = fetched.Files
	default:
		return nil, nil
	}

	recs := map[string]sourceRecord{}
	for _, file := range files {
		if len(file.Body) == 0 {
			return nil, fmt.Errorf("capture sources: empty body. url: %s", file.URL)
		}
		err := scanDefinitions(file.Body, func(id string, raw []byte) error {
			if _, dup := recs[id]; dup {
				return nil
			}
			if f.name == "redhat" && strings.HasPrefix(id, redhatUnaffectedPrefix) {
				return nil
			}
			sum := sha256.Sum256(raw)
			recs[id] = sourceRecord{zstd: store.Compress(raw), sha256: hex.EncodeToString(sum[:])}
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("capture sources. url: %s, err: %w", file.URL, err)
		}
	}
	return recs, nil
}

// scanDefinitions calls yield with the id and the exact bytes of each
// definition element whose parent is a definitions element, in document
// order. raw is a slice of body, valid only until yield returns.
//
// The bounds are the decoder's input offsets: Decoder.InputOffset is the
// end of the last returned token and the start of the next, so the offset
// before the Token call that returns the start element is the "<" of its
// start tag, and the offset after Skip is the byte after its end tag (or
// after "/>"). The decoder reads a bytes.Reader, which is an io.ByteReader,
// so it adds no buffering and the offsets are positions in body.
//
// The decoder has no CharsetReader, so a body that declares a non-UTF-8
// encoding is an error: with a reader that converted the input, the offsets
// would count converted bytes, not the published ones.
func scanDefinitions(body []byte, yield func(id string, raw []byte) error) error {
	dec := xml.NewDecoder(bytes.NewReader(body))
	var parents []string
	for {
		start := dec.InputOffset()
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("decode xml: %w", err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if t.Name.Local != "definition" || len(parents) == 0 || parents[len(parents)-1] != "definitions" {
				parents = append(parents, t.Name.Local)
				continue
			}
			id, ok := definitionID(t)
			if !ok {
				return fmt.Errorf("definition without an id at byte %d", start)
			}
			if err := dec.Skip(); err != nil {
				return fmt.Errorf("decode xml: %w", err)
			}
			if err := yield(id, body[start:dec.InputOffset()]); err != nil {
				return err
			}
		case xml.EndElement:
			parents = parents[:len(parents)-1]
		}
	}
}

// definitionID returns the unprefixed id attribute of a definition element.
func definitionID(e xml.StartElement) (string, bool) {
	for _, a := range e.Attr {
		if a.Name.Space == "" && a.Name.Local == "id" && a.Value != "" {
			return a.Value, true
		}
	}
	return "", false
}
