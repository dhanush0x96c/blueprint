package resolver

import (
	"errors"

	"github.com/dhanush0x96c/blueprint/internal/template"
)

// Resolver resolves a template reference.
type Resolver interface {
	Resolve(ref template.Ref) (*template.ResolvedTemplate, error)
}

// ChainResolver is a resolver that chains multiple resolvers together.
type ChainResolver struct {
	resolvers []Resolver
}

// NewChainResolver creates a new chain resolver from the provided resolvers.
func NewChainResolver(resolvers ...Resolver) *ChainResolver {
	return &ChainResolver{resolvers: resolvers}
}

// Resolve resolves a template reference using the chain of resolvers.
func (c *ChainResolver) Resolve(ref template.Ref) (*template.ResolvedTemplate, error) {
	if len(c.resolvers) == 0 {
		return nil, &template.NotFoundError{Ref: string(ref)}
	}

	var errs []error
	for _, r := range c.resolvers {
		resolved, err := r.Resolve(ref)
		if err == nil {
			return resolved, nil
		}
		errs = append(errs, err)
	}

	return nil, errors.Join(errs...)
}
