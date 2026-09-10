// Package catalog defines template sources and types.
package catalog

import "io/fs"

// SourceType represents the type of a template source.
type SourceType string

// Source type constants for supported template sources.
const (
	SourceTypeBuiltin SourceType = "builtin"
	SourceTypeUser    SourceType = "user"
)

// Source represents a template source.
type Source struct {
	Type       SourceType
	Filesystem fs.FS
}
