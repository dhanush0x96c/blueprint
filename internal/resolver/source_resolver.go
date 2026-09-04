package resolver

import (
	"github.com/dhanush0x96c/blueprint/internal/template"
)

// SourceResolver resolves templates from a source.
type SourceResolver struct {
	source     Source
	discoverer *SourceDiscoverer
}

// NewSourceResolver creates a resolver backed by the provided source.
func NewSourceResolver(source Source) *SourceResolver {
	return &SourceResolver{
		source:     source,
		discoverer: NewSourceDiscoverer(source),
	}
}

// Resolve resolves templates from the configured source.
func (r *SourceResolver) Resolve(ref template.Ref) (*template.ResolvedTemplate, error) {
	templates, err := r.discoverer.Discover(DiscoverOptions{IgnoreErrors: true})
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
