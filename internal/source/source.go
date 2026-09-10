// Package source defines template sources and types.
package source

import "io/fs"

// Type represents the type of a template source.
type Type string

// Source type constants for supported template sources.
const (
	TypeBuiltin Type = "builtin"
	TypeUser    Type = "user"
)

// Source represents a template source.
type Source struct {
	Type       Type
	Filesystem fs.FS
}
