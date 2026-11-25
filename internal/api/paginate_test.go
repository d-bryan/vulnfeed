package api

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"
)

// numbers orders decimal strings by value, and reads only decimal strings
// as cursor keys: a stand-in for an operation's own order.
var numbers = Order[string]{
	Key: func(s string) string { return s },
	Compare: func(a, b string) int {
		x, _ := strconv.Atoi(a)
		y, _ := strconv.Atoi(b)
		return x - y
	},
	Valid: func(key string) bool {
		_, err := strconv.Atoi(key)
		return err == nil
	},
}

func cursorFor(key string) string { return base64.RawURLEncoding.EncodeToString([]byte(key)) }

// Spec pagination, "Page size" and "Cursor": a first page and the walk.
func TestPaginateFirstPageAndWalk(t *testing.T) {
	set := []string{"1", "2", "3", "10", "20"}

	first, err := Paginate(set, numbers, "", 2)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(first.Items, []string{"1", "2"}) || first.NextCursor == "" {
		t.Fatalf("first page = %+v, want [1 2] with a cursor", first)
	}

	var walked []string
	page := first
	for {
		walked = append(walked, page.Items...)
		if page.NextCursor == "" {
			break
		}
		if page, err = Paginate(set, numbers, page.NextCursor, 2); err != nil {
			t.Fatal(err)
		}
	}
	if !slices.Equal(walked, set) {
		t.Errorf("walk = %v, want %v once each, in order", walked, set)
	}
}

// Spec pagination, "Cursor": last page and empty set.
func TestPaginateLastPageAndEmptySet(t *testing.T) {
	last, err := Paginate([]string{"1", "2"}, numbers, "", 2)
	if err != nil {
		t.Fatal(err)
	}
	if last.NextCursor != "" {
		t.Errorf("a page that ends the set has nextCursor %q, want none", last.NextCursor)
	}

	empty, err := Paginate(nil, numbers, "", 50)
	if err != nil {
		t.Fatal(err)
	}
	if len(empty.Items) != 0 || empty.NextCursor != "" {
		t.Errorf("empty set = %+v, want no items and no cursor", empty)
	}
}

// Spec pagination, "Cursors survive a re-ingest": a cursor names a
// position, so it resumes after its key even when the key is gone.
func TestPaginateCursorAfterMissingKey(t *testing.T) {
	page, err := Paginate([]string{"1", "3", "10"}, numbers, cursorFor("2"), 50)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(page.Items, []string{"3", "10"}) {
		t.Errorf("after key 2 = %v, want [3 10]", page.Items)
	}

	past, err := Paginate([]string{"1", "3"}, numbers, cursorFor("99"), 50)
	if err != nil {
		t.Fatal(err)
	}
	if len(past.Items) != 0 || past.NextCursor != "" {
		t.Errorf("after the last key = %+v, want an empty last page", past)
	}
}

// Spec pagination, "Cursor": malformed cursor.
func TestPaginateMalformedCursor(t *testing.T) {
	for name, cursor := range map[string]string{
		"not base64url":   "%%%",
		"unreadable key":  cursorFor("CVE-2024-1"),
		"padded encoding": base64.URLEncoding.EncodeToString([]byte("1")),
	} {
		t.Run(name, func(t *testing.T) {
			_, err := Paginate([]string{"1"}, numbers, cursor, 50)
			var se huma.StatusError
			if !errors.As(err, &se) || se.GetStatus() != http.StatusUnprocessableEntity {
				t.Fatalf("err = %v, want a 422 status error", err)
			}
			if !strings.Contains(err.Error(), "validation failed") {
				t.Errorf("err = %q", err)
			}
			var model *huma.ErrorModel
			if !errors.As(err, &model) || len(model.Errors) != 1 || model.Errors[0].Location != "query.cursor" {
				t.Errorf("err details = %+v, want one at query.cursor", model)
			}
		})
	}
}

// pagedModule registers GET /v1/things/ids (page size 50) and
// GET /v1/things/full (page size 25), each answering the limit it got.
func pagedModule(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "listThingIds", Method: http.MethodGet, Path: "/v1/things/ids", Tags: []string{"test"},
	}, func(_ context.Context, in *struct{ IDPageQuery }) (*struct{ Body Page[string] }, error) {
		return &struct{ Body Page[string] }{Body: Page[string]{Items: []string{strconv.Itoa(in.Limit), in.Cursor}}}, nil
	})
	huma.Register(api, huma.Operation{
		OperationID: "listThingsFull", Method: http.MethodGet, Path: "/v1/things/full", Tags: []string{"test"},
	}, func(_ context.Context, in *struct{ ObjectPageQuery }) (*struct{ Body Page[string] }, error) {
		return &struct{ Body Page[string] }{Body: Page[string]{Items: []string{strconv.Itoa(in.Limit), in.Cursor}}}, nil
	})
}

// Spec pagination, "Page size": default, above and below.
func TestPageQueryLimit(t *testing.T) {
	a := newTestAPI(t, pagedModule)
	for _, tc := range []struct {
		path      string
		status    int
		wantLimit string
	}{
		{"/v1/things/ids", http.StatusOK, "50"},
		{"/v1/things/ids?limit=50", http.StatusOK, "50"},
		{"/v1/things/ids?limit=51", http.StatusUnprocessableEntity, ""},
		{"/v1/things/ids?limit=0", http.StatusUnprocessableEntity, ""},
		{"/v1/things/full", http.StatusOK, "25"},
		{"/v1/things/full?limit=26", http.StatusUnprocessableEntity, ""},
	} {
		rec := do(t, a, http.MethodGet, tc.path)
		if rec.Code != tc.status {
			t.Errorf("%s: status %d, want %d: %s", tc.path, rec.Code, tc.status, rec.Body)
			continue
		}
		if tc.status == http.StatusOK {
			var page Page[string]
			if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
				t.Fatal(err)
			}
			if page.Items[0] != tc.wantLimit {
				t.Errorf("%s: limit = %s, want %s", tc.path, page.Items[0], tc.wantLimit)
			}
			continue
		}
		if !strings.Contains(rec.Body.String(), "query.limit") {
			t.Errorf("%s: 422 body does not name query.limit: %s", tc.path, rec.Body)
		}
	}
}
