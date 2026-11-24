package api

// Page is the response body of every paged operation (ADR-005). Its schema
// is named Page followed by the item type's name, for example PageString or
// PageCve (spike S2).
//
// Items is required but, like every array, nullable (spike S2 decision D2;
// huma.DefaultArrayNullable stays at its default, true). NextCursor is absent
// on the last page. How cursors are made and validated belongs to
// add-cursor-pagination.
type Page[T any] struct {
	Items      []T    `json:"items" doc:"Items on this page, in sort-key order."`
	NextCursor string `json:"nextCursor,omitempty" doc:"Opaque cursor for the next page. Absent on the last page."`
}
