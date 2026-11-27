package cpe

import (
	"cmp"
	"context"
	"runtime"
	"slices"
	"strings"
	"sync"

	"github.com/hbollon/go-edlib"
)

// Search returns the CPEs of the enabled-feed titles most similar to query
// by Jaro similarity, at most limit items (spec cpe-source, "Search CPEs by
// title"; design D8, owner decision O3): the top limit titles, each title's
// CPEs together in entryOrder, ordered by score descending and then title,
// and cut at limit items. A never-loaded source, no enabled feed, or no
// title scoring above 0 gives none; an unreachable database gives
// ErrUnavailable.
func (s *Store) Search(ctx context.Context, query string, limit int) ([]CpeMatch, error) {
	if len(s.enabledTypes()) == 0 || limit < 1 {
		return nil, nil
	}
	v, err := s.lists.Get(ctx, titlesKey, func(ctx context.Context) (any, int, error) {
		titles, err := s.titles(ctx)
		if err != nil {
			return nil, 0, err
		}
		slices.Sort(titles)
		titles = slices.Compact(titles)
		return titles, len(titles), nil
	})
	if v == nil || err != nil {
		return nil, err
	}
	ranked, err := rankTitles(ctx, query, v.([]string), limit, runtime.GOMAXPROCS(0))
	if err != nil {
		return nil, err
	}
	if len(ranked) == 0 {
		return nil, nil
	}
	names := make([]string, len(ranked))
	for i, r := range ranked {
		names[i] = r.title
	}
	cpes, err := s.titleCPEs(ctx, names)
	if err != nil {
		return nil, err
	}
	return flatten(ranked, cpes, limit), nil
}

// scored is a title with its Jaro similarity to the query.
type scored struct {
	title string
	score float32
}

// compareScored orders by score descending, then title in byte order.
func compareScored(a, b scored) int {
	if c := cmp.Compare(b.score, a.score); c != 0 {
		return c
	}
	return strings.Compare(a.title, b.title)
}

// rankCheckEvery is how many titles a chunk scores between looks at the
// context: about 64 looks per chunk on 2.09M titles over 8 chunks, a
// negligible cost against Jaro (harden-serve-http design D5).
const rankCheckEvery = 4096

// similarity is the Jaro similarity of query and title. A variable so a test
// can count the titles a scan scores.
var similarity = func(query, title string) float32 {
	// Jaro never fails in go-edlib v1.7.0; only an unknown algorithm does.
	score, _ := edlib.StringsSimilarity(query, title, edlib.Jaro)
	return score
}

// rankTitles returns the n titles most similar to query by Jaro similarity,
// in compareScored order, leaving out scores of 0. titles must be distinct.
// The scan runs in up to workers chunks at once; each keeps its own top n,
// and the chunks' tops are merged, which gives what one scan would. Every
// chunk looks at ctx every rankCheckEvery titles: when it has ended, the scan
// stops and rankTitles returns ctx's error and no titles.
func rankTitles(ctx context.Context, query string, titles []string, n, workers int) ([]scored, error) {
	if n < 1 || len(titles) == 0 {
		return nil, nil
	}
	workers = max(1, min(workers, len(titles)))
	size := (len(titles) + workers - 1) / workers
	tops := make([][]scored, 0, workers)
	var mu sync.Mutex
	var wg sync.WaitGroup
	for chunk := range slices.Chunk(titles, size) {
		wg.Go(func() {
			top := make([]scored, 0, n+1)
			for i, title := range chunk {
				if i%rankCheckEvery == 0 && ctx.Err() != nil {
					return
				}
				score := similarity(query, title)
				if score <= 0 {
					continue
				}
				top = keepTop(top, scored{title, score}, n)
			}
			mu.Lock()
			tops = append(tops, top)
			mu.Unlock()
		})
	}
	wg.Wait()
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	merged := slices.Concat(tops...)
	slices.SortFunc(merged, compareScored)
	return merged[:min(n, len(merged))], nil
}

// keepTop inserts c into top, which is sorted in compareScored order and
// holds at most n items, dropping whatever falls past n.
func keepTop(top []scored, c scored, n int) []scored {
	if len(top) == n && compareScored(c, top[n-1]) >= 0 {
		return top
	}
	i, _ := slices.BinarySearchFunc(top, c, compareScored)
	top = slices.Insert(top, i, c)
	if len(top) > n {
		top = top[:n]
	}
	return top
}

// flatten lists the CPEs of the ranked titles, each title's CPEs together
// in entryOrder, in rank order, cut at limit items. cpes may come in any
// order; a (title, uri, deprecated) repeated is listed once.
func flatten(ranked []scored, cpes []titleCpe, limit int) []CpeMatch {
	byTitle := map[string][]titleCpe{}
	for _, c := range cpes {
		byTitle[c.title] = append(byTitle[c.title], c)
	}
	out := make([]CpeMatch, 0, limit)
	for _, r := range ranked {
		list := byTitle[r.title]
		key := func(c titleCpe) string { return entryOrder.Key(mapEntry(c.cpeRow)) }
		slices.SortFunc(list, func(a, b titleCpe) int { return strings.Compare(key(a), key(b)) })
		list = slices.CompactFunc(list, func(a, b titleCpe) bool { return key(a) == key(b) })
		for _, c := range list {
			if len(out) == limit {
				return out
			}
			out = append(out, mapMatch(c, r.score))
		}
	}
	return out
}
