// Package b holds a type named Reference, for the duplicate-schema-name
// test in internal/api. Package a holds another one.
package b

// Reference collides by name with a.Reference.
type Reference struct {
	Source string `json:"source"`
}
