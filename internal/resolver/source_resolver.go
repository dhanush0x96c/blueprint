package resolver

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

// SourceResolver resolves templates from a source.
type SourceResolver struct {
	source Source
	loader MetadataLoader
}

// NewSourceResolver creates a resolver backed by the provided source.
func NewSourceResolver(source Source) *SourceResolver {
	return &SourceResolver{source: source, loader: loader.NewLoader()}
}

// Resolve resolves templates from the configured source.
func (r *SourceResolver) Resolve(ref template.Ref) (*template.ResolvedTemplate, error) {
	templates, err := r.Discover(DiscoverOptions{IgnoreErrors: true})
	if err != nil {
		return nil, err
	}

	for pth, tmpl := range templates {
		if tmpl.Name == ref.Name {
			return &template.ResolvedTemplate{
				Path: pth,
				FS:   r.source.Filesystem,
			}, nil
		}
	}

	return nil, &template.NotFoundError{Name: ref.Name}
}

// Discover finds all templates and returns them keyed by template directory path.
func (r *SourceResolver) Discover(opts DiscoverOptions) (map[string]*template.Metadata, error) {
	templates := make(map[string]*template.Metadata)

	err := fs.WalkDir(r.source.Filesystem, ".", func(pth string, d fs.DirEntry, err error) error {
		if err != nil {
			if opts.IgnoreErrors {
				return nil
			}
			return err
		}

		if d.IsDir() || d.Name() != loader.FileName {
			return nil
		}

		meta, err := r.loader.LoadMetadata(r.source.Filesystem, pth)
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
		return nil, fmt.Errorf("failed to discover templates from source %s: %w", string(r.source.Type), err)
	}

	return templates, nil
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

// Exists checks if a template exists with the given name.
func (r *SourceResolver) Exists(name string) bool {
	templates, err := r.Discover(DiscoverOptions{IgnoreErrors: true})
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
