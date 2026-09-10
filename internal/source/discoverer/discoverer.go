// Package discoverer provides mechanisms to discover templates across sources.
package discoverer

import (
	"errors"
	"fmt"
	"io/fs"
	"path"

	"github.com/dhanush0x96c/blueprint/internal/source"
	"github.com/dhanush0x96c/blueprint/internal/template"
	"github.com/dhanush0x96c/blueprint/internal/template/loader"
)

// MetadataLoader loads template metadata from a filesystem.
type MetadataLoader interface {
	LoadMetadata(fsys fs.FS, pth string) (*template.Metadata, error)
}

// Result represents a discovered template within a source filesystem.
type Result struct {
	FS       fs.FS
	Path     string
	Metadata *template.Metadata
}

// Discoverer discovers templates from a single source without options.
type Discoverer struct {
	source source.Source
	loader MetadataLoader
}

// NewDiscoverer creates a new single-source Discoverer.
func NewDiscoverer(src source.Source) *Discoverer {
	return &Discoverer{
		source: src,
		loader: loader.NewLoader(),
	}
}

// Discover finds all templates in the source filesystem.
// It returns an array of discovered template results and any combined errors encountered during discovery.
func (d *Discoverer) Discover() ([]Result, error) {
	if d.source.Filesystem == nil {
		return nil, nil
	}

	var (
		results []Result
		errs    []error
	)

	err := fs.WalkDir(d.source.Filesystem, ".", func(pth string, entry fs.DirEntry, err error) error {
		if err != nil {
			errs = append(errs, err)
			return nil
		}

		if entry.IsDir() || entry.Name() != loader.FileName {
			return nil
		}

		meta, err := d.loader.LoadMetadata(d.source.Filesystem, pth)
		if err != nil {
			errs = append(errs, fmt.Errorf("failed to load metadata at %s: %w", pth, err))
			return nil
		}

		results = append(results, Result{
			FS:       d.source.Filesystem,
			Path:     path.Dir(pth),
			Metadata: meta,
		})
		return nil
	})
	if err != nil {
		errs = append(errs, err)
	}

	return results, errors.Join(errs...)
}
