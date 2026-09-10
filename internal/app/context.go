// Package app provides application runtime context and dependency injection wiring.
package app

import (
	"os"

	"github.com/dhanush0x96c/blueprint/internal/builtin/templates"
	"github.com/dhanush0x96c/blueprint/internal/config"
	"github.com/dhanush0x96c/blueprint/internal/resolver"
	"github.com/dhanush0x96c/blueprint/internal/source"
	"github.com/dhanush0x96c/blueprint/internal/source/discoverer"
)

// Context holds runtime dependencies for the application.
type Context struct {
	Config     *config.Config
	Discoverer *discoverer.MultiSourceDiscoverer
	Resolver   resolver.Resolver
	Options    Options
}

// Options holds CLI flags and runtime options.
type Options struct {
	Verbose bool
	DryRun  bool
}

// NewContext creates a new application context.
func NewContext(cfg *config.Config, opts Options) *Context {
	localFS := os.DirFS(cfg.TemplatesDir)
	builtinFS := templates.Templates

	sources := []source.Source{
		{
			Type:       source.TypeUser,
			Filesystem: localFS,
		},
		{
			Type:       source.TypeBuiltin,
			Filesystem: builtinFS,
		},
	}

	resolvers := make([]resolver.Resolver, 0, len(sources))
	for _, src := range sources {
		resolvers = append(resolvers, resolver.NewFSResolver(src))
	}

	return &Context{
		Config:     cfg,
		Discoverer: discoverer.NewMultiSourceDiscoverer(sources...),
		Resolver:   resolver.NewChainResolver(resolvers...),
		Options:    opts,
	}
}
