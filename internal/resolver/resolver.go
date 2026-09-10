// Package resolver provides mechanisms to resolve templates across sources.
package resolver

import (
	"github.com/dhanush0x96c/blueprint/internal/source"
	"github.com/dhanush0x96c/blueprint/internal/source/discoverer"
	"github.com/dhanush0x96c/blueprint/internal/template"
)

// FSResolver resolves templates from a filesystem source.
type FSResolver struct {
	discoverer *discoverer.Discoverer
}

// NewFSResolver creates a resolver backed by the provided source.
func NewFSResolver(src source.Source) *FSResolver {
	return &FSResolver{
		discoverer: discoverer.NewDiscoverer(src),
	}
}

// Resolve resolves templates from the configured source.
func (r *FSResolver) Resolve(ref template.Ref) (*template.ResolvedTemplate, error) {
	results, _ := r.discoverer.Discover()

	for _, res := range results {
		if res.Metadata != nil && res.Metadata.Name == ref.Name {
			return &template.ResolvedTemplate{
				Path: res.Path,
				FS:   res.FS,
			}, nil
		}
	}

	return nil, &template.NotFoundError{Name: ref.Name}
}
