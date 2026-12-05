//go:build integration

package cve

import (
	"context"
	"errors"
	"fmt"
	"iter"
	"slices"
	"strings"
	"testing"
)

// Design D3: every CVE feed item has a load step, and nothing else does.
func TestEveryItemHasAStep(t *testing.T) {
	items := NewSource(defaultCVE).Items()
	for _, it := range items {
		if feedSteps[it.Feed] == nil {
			t.Errorf("feed %s has no load step", it.Feed)
		}
	}
	if len(feedSteps) != len(items) {
		t.Errorf("%d load steps for %d feeds", len(feedSteps), len(items))
	}
}

// A feed without a step fails without touching the database.
func TestLoadUnknownFeed(t *testing.T) {
	err := loadFeed(context.Background(), "postgres://nowhere.invalid/x", "nope")
	if err == nil || !strings.Contains(err.Error(), `"nope"`) {
		t.Fatalf("error = %v, want one naming the feed", err)
	}
}

// Cancelling stops before a feed starts (design D3).
func TestLoadCancelledBeforeStart(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := loadFeed(ctx, "postgres://nowhere.invalid/x", FeedNVD); err == nil {
		t.Fatal("a cancelled load started")
	}
}

// pairs is an iter.Seq2 over values, ending with err when it is not nil.
// cleaned is set by a defer, as vulncheck's clean-up runs when its walk ends.
func pairs(cleaned *bool, err error, vals ...int) iter.Seq2[int, error] {
	return func(yield func(int, error) bool) {
		defer func() { *cleaned = true }()
		for _, v := range vals {
			if !yield(v, nil) {
				return
			}
		}
		if err != nil {
			yield(0, err)
		}
	}
}

func drain(seq iter.Seq2[int, error]) (vals []int, err error) {
	for v, e := range seq {
		if e != nil {
			return vals, e
		}
		vals = append(vals, v)
	}
	return vals, nil
}

// Design D4: nonEmpty peeks at a fetch before the insert, so an empty fetch
// never reaches an Insert* that would delete the feed's rows.
func TestNonEmpty(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		var cleaned bool
		seq, stop, err := nonEmpty("paloalto", pairs(&cleaned, nil))
		if err == nil || !strings.Contains(err.Error(), "no paloalto records fetched") {
			t.Fatalf("error = %v, want one saying no paloalto records were fetched", err)
		}
		if seq != nil {
			t.Error("an empty fetch returned a sequence")
		}
		stop() // safe to call
		if !cleaned {
			t.Error("the empty sequence's clean-up did not run")
		}
	})
	t.Run("first pair is an error", func(t *testing.T) {
		var cleaned bool
		boom := errors.New("download broke")
		_, _, err := nonEmpty("euvd", pairs(&cleaned, boom))
		if !errors.Is(err, boom) || !strings.Contains(err.Error(), "fetch") {
			t.Fatalf("error = %v, want the fetch error wrapped", err)
		}
		if !cleaned {
			t.Error("the sequence's clean-up did not run")
		}
	})
	t.Run("one pair", func(t *testing.T) {
		var cleaned bool
		seq, stop, err := nonEmpty("cisco", pairs(&cleaned, nil, 7))
		if err != nil {
			t.Fatal(err)
		}
		defer stop()
		if got, err := drain(seq); err != nil || !slices.Equal(got, []int{7}) {
			t.Errorf("re-yielded %v, %v; want [7]", got, err)
		}
	})
	t.Run("many pairs in order", func(t *testing.T) {
		var cleaned bool
		seq, stop, err := nonEmpty("cisco", pairs(&cleaned, nil, 1, 2, 3, 4))
		if err != nil {
			t.Fatal(err)
		}
		defer stop()
		if got, err := drain(seq); err != nil || !slices.Equal(got, []int{1, 2, 3, 4}) {
			t.Errorf("re-yielded %v, %v; want [1 2 3 4]", got, err)
		}
	})
	t.Run("a later error is re-yielded", func(t *testing.T) {
		var cleaned bool
		boom := errors.New("stream broke")
		seq, stop, err := nonEmpty("euvd", pairs(&cleaned, boom, 1, 2))
		if err != nil {
			t.Fatal(err)
		}
		defer stop()
		got, err := drain(seq)
		if !errors.Is(err, boom) || !slices.Equal(got, []int{1, 2}) {
			t.Errorf("re-yielded %v, %v; want [1 2] then the error", got, err)
		}
	})
	t.Run("early stop runs the clean-up", func(t *testing.T) {
		var cleaned bool
		seq, stop, err := nonEmpty("vulncheck", pairs(&cleaned, nil, 1, 2, 3))
		if err != nil {
			t.Fatal(err)
		}
		for _, err := range seq {
			_ = err
			break // as an Insert* that stops on an insert error
		}
		if cleaned {
			t.Error("clean-up ran before stop")
		}
		stop()
		if !cleaned {
			t.Error("stop did not run the source sequence's clean-up")
		}
	})
	t.Run("a panic comes out of the consumer", func(t *testing.T) {
		src := func(yield func(int, error) bool) {
			if !yield(1, nil) {
				return
			}
			panic("fetcher blew up")
		}
		seq, stop, err := nonEmpty("fortinet", iter.Seq2[int, error](src))
		if err != nil {
			t.Fatal(err)
		}
		defer stop()
		defer func() {
			if r := recover(); !strings.Contains(fmt.Sprint(r), "fetcher blew up") {
				t.Errorf("recovered %v, want the fetcher's panic", r)
			}
		}()
		_, _ = drain(seq)
		t.Error("the range finished without panicking")
	})
}

// Design D5: every feed has a count that the post-load check reads, so a feed
// left empty by its load fails whichever feed it is.
func TestFeedCountsCoverEveryFeed(t *testing.T) {
	feeds := []string{FeedNVD, FeedVulnCheck, FeedEUVD, FeedCisco, FeedPaloAlto, FeedMitre, FeedFortinet, FeedJVN}
	for _, f := range feeds {
		if feedCounts[f] == nil {
			t.Errorf("feed %s has no count", f)
		}
	}
	if len(feedCounts) != len(feeds) {
		t.Errorf("%d counts for %d feeds", len(feedCounts), len(feeds))
	}
	for _, it := range NewSource(defaultCVE).Items() {
		if feedCounts[it.Feed] == nil {
			t.Errorf("item %s has no count", it.Feed)
		}
	}
}
