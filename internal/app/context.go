// Package app provides application runtime context and dependency injection wiring.
package app

import (
	"os"

	"github.com/dhanush0x96c/blueprint/internal/builtin/templates"
	"github.com/dhanush0x96c/blueprint/internal/config"
	"github.com/dhanush0x96c/blueprint/internal/source"
)

// Context holds runtime dependencies for the application.
type Context struct {
	Config   *config.Config
	Sources  []source.Source
	Resolver source.Resolver
	Options  Options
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

	return &Context{
		Config:   cfg,
		Sources:  sources,
		Options:  opts,
		Resolver: source.NewChainResolver(sources...),
	}
}
