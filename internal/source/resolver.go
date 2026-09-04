package source

import (
	"github.com/dhanush0x96c/blueprint/internal/template"
)

// FSResolver resolves templates from a filesystem source.
type FSResolver struct {
	source     Source
	discoverer *Discoverer
}

// NewFSResolver creates a resolver backed by the provided source.
func NewFSResolver(source Source) *FSResolver {
	return &FSResolver{
		source:     source,
		discoverer: NewDiscoverer(source),
	}
}

// Resolve resolves templates from the configured source.
func (r *FSResolver) Resolve(ref template.Ref) (*template.ResolvedTemplate, error) {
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
