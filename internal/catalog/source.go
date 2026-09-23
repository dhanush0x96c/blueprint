// Package catalog defines template sources and types.
package catalog

import (
	"io/fs"
	"os"

	"github.com/dhanush0x96c/blueprint/internal/builtin/templates"
)

// SourceType represents the type of a template source.
type SourceType string

// Source type constants for supported template sources.
const (
	SourceTypeBuiltin    SourceType = "builtin"
	SourceTypeUser       SourceType = "user"
	SourceTypeDownloaded SourceType = "downloaded"
)

// Source represents a template source.
type Source struct {
	Type       SourceType
	Filesystem fs.FS
}

// NewBuiltinSource creates a source backed by the embedded builtin templates.
func NewBuiltinSource() Source {
	return Source{Type: SourceTypeBuiltin, Filesystem: templates.Templates}
}

// NewUserSource creates a source backed by the user's template directory.
func NewUserSource(path string) Source {
	return Source{Type: SourceTypeUser, Filesystem: os.DirFS(path)}
}

// NewDownloadedSource creates a source backed by the downloaded template cache.
func NewDownloadedSource(path string) Source {
	return Source{Type: SourceTypeDownloaded, Filesystem: os.DirFS(path)}
}
