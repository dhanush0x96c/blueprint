// Package resolver provides mechanisms to resolve templates across sources.
package resolver

import (
	"github.com/dhanush0x96c/blueprint/internal/catalog"
	"github.com/dhanush0x96c/blueprint/internal/template"
)

// FSResolver resolves templates from a filesystem source.
type FSResolver struct {
	discoverer *catalog.Discoverer
}

// NewFSResolver creates a resolver backed by the provided source.
func NewFSResolver(src catalog.Source) *FSResolver {
	return &FSResolver{
		discoverer: catalog.NewDiscoverer(src),
	}
}

// Resolve resolves templates from the configured source.
func (r *FSResolver) Resolve(ref template.Ref) (*template.ResolvedTemplate, error) {
	results, _ := r.discoverer.Discover()

	for _, res := range results {
		if res.Metadata != nil && res.Metadata.Name == string(ref) {
			return &template.ResolvedTemplate{
				Path: res.Path,
				FS:   res.FS,
			}, nil
		}
	}

	return nil, &template.NotFoundError{Ref: string(ref)}
}
