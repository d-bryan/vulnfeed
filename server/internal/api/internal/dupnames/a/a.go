// Package a holds a type named Reference, for the duplicate-schema-name
// test in internal/api. Package b holds another one.
package a

// Reference collides by name with b.Reference.
type Reference struct {
	URL string `json:"url"`
}
