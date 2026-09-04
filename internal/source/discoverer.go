// Package source provides mechanisms to discover and resolve templates across multiple sources.
package source

import (
	"fmt"
	"io/fs"
	"path"
	"strings"

	"github.com/dhanush0x96c/blueprint/internal/template"
	"github.com/dhanush0x96c/blueprint/internal/template/loader"
)

// MetadataLoader loads template metadata from a filesystem.
type MetadataLoader interface {
	LoadMetadata(fsys fs.FS, pth string) (*template.Metadata, error)
}

// DiscoverOptions contains options for template discovery.
type DiscoverOptions struct {
	Type         template.Type
	Tags         []string
	IgnoreErrors bool
}

// Discoverer discovers templates from a source.
type Discoverer struct {
	source Source
	loader MetadataLoader
}

// NewDiscoverer creates a new Discoverer backed by the provided source.
func NewDiscoverer(source Source) *Discoverer {
	return &Discoverer{
		source: source,
		loader: loader.NewLoader(),
	}
}

// Discover finds all templates and returns them keyed by template directory path.
func (d *Discoverer) Discover(opts DiscoverOptions) (map[string]*template.Metadata, error) {
	templates := make(map[string]*template.Metadata)

	err := fs.WalkDir(d.source.Filesystem, ".", func(pth string, entry fs.DirEntry, err error) error {
		if err != nil {
			if opts.IgnoreErrors {
				return nil
			}
			return err
		}

		if entry.IsDir() || entry.Name() != loader.FileName {
			return nil
		}

		meta, err := d.loader.LoadMetadata(d.source.Filesystem, pth)
		if err != nil {
			if opts.IgnoreErrors {
				return nil
			}
			return err
		}

		if opts.Type != "" && meta.Type != opts.Type {
			return nil
		}

		if len(opts.Tags) > 0 && !matchesAnyTag(meta, opts.Tags) {
			return nil
		}

		templates[path.Dir(pth)] = meta
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to discover templates from source %s: %w", string(d.source.Type), err)
	}

	return templates, nil
}

// Exists checks if a template exists with the given name.
func (d *Discoverer) Exists(name string) bool {
	templates, err := d.Discover(DiscoverOptions{IgnoreErrors: true})
	if err != nil {
		return false
	}

	for _, tmpl := range templates {
		if tmpl.Name == name {
			return true
		}
	}

	return false
}

// matchesAnyTag returns true if the template has at least one of the filter tags.
func matchesAnyTag(meta *template.Metadata, filterTags []string) bool {
	if len(meta.Tags) == 0 {
		return false
	}

	tagSet := make(map[string]struct{}, len(meta.Tags))
	for _, t := range meta.Tags {
		tagSet[strings.ToLower(t)] = struct{}{}
	}

	for _, ft := range filterTags {
		if _, ok := tagSet[strings.ToLower(ft)]; ok {
			return true
		}
	}

	return false
}
