package api

import (
	"encoding/base64"
	"sort"

	"github.com/danielgtaylor/huma/v2"
)

// Page is the response body of every paged operation (ADR-005). Its schema
// is named Page followed by the item type's name, for example PageString or
// PageCveDetail (spike S2).
//
// Items is required but, like every array, nullable (spike S2 decision D2;
// huma.DefaultArrayNullable stays at its default, true). NextCursor is absent
// on the last page.
type Page[T any] struct {
	Items      []T    `json:"items" doc:"Items on this page, in sort-key order."`
	NextCursor string `json:"nextCursor,omitempty" doc:"Opaque cursor for the next page. Absent on the last page."`
}

// Page sizes (ADR-005): each is both the default and the maximum limit.
const (
	// IDPageSize is the page size of lists of IDs.
	IDPageSize = 50
	// ObjectPageSize is the page size of lists of full objects.
	ObjectPageSize = 25
)

// IDPageQuery is the limit and cursor of an operation paging IDs. Embed it
// in the operation's input; Huma answers a limit out of range with 422
// before the handler runs (spec pagination, "Page size").
type IDPageQuery struct {
	Limit  int    `query:"limit" minimum:"1" maximum:"50" default:"50" doc:"Items per page, 1 to 50. Defaults to 50."`
	Cursor string `query:"cursor" doc:"The nextCursor of the previous page. Omit it for the first page."`
}

// ObjectPageQuery is the limit and cursor of an operation paging full
// objects.
type ObjectPageQuery struct {
	Limit  int    `query:"limit" minimum:"1" maximum:"25" default:"25" doc:"Items per page, 1 to 25. Defaults to 25."`
	Cursor string `query:"cursor" doc:"The nextCursor of the previous page. Omit it for the first page."`
}

// Order is how one paged operation sorts its items and reads its cursors
// (add-cursor-pagination design D2).
type Order[T any] struct {
	// Key is an item's sort key, which a cursor carries.
	Key func(T) string
	// Compare orders two keys as cmp.Compare does.
	Compare func(a, b string) int
	// Valid reports whether a decoded cursor key is one this operation
	// can place in its order.
	Valid func(key string) bool
}

// Paginate returns the page of sorted that follows cursor, with at most
// limit items. sorted must already be in o's order. An empty cursor starts
// at the first item; any other is the base64url (unpadded) encoding of a
// key, and the page starts at the first item whose key sorts strictly
// after it, so a cursor still resumes when its own key is gone (spec
// pagination, "Cursors survive a re-ingest"). A cursor that does not
// decode, or whose key o does not accept, is a 422 at query.cursor.
func Paginate[T any](sorted []T, o Order[T], cursor string, limit int) (Page[T], error) {
	start := 0
	if cursor != "" {
		raw, err := base64.RawURLEncoding.DecodeString(cursor)
		key := string(raw)
		if err != nil || !o.Valid(key) {
			return Page[T]{}, huma.Error422UnprocessableEntity("validation failed", &huma.ErrorDetail{
				Location: "query.cursor", Message: "not a cursor this operation returned", Value: cursor,
			})
		}
		start = sort.Search(len(sorted), func(i int) bool { return o.Compare(o.Key(sorted[i]), key) > 0 })
	}

	end := min(start+limit, len(sorted))
	page := Page[T]{Items: sorted[start:end]}
	if end < len(sorted) && end > start {
		page.NextCursor = base64.RawURLEncoding.EncodeToString([]byte(o.Key(sorted[end-1])))
	}
	return page, nil
}
