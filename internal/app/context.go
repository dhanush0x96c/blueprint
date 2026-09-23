// Package app provides application runtime context and dependency injection wiring.
package app

import (
	"github.com/dhanush0x96c/blueprint/internal/catalog"
	"github.com/dhanush0x96c/blueprint/internal/config"
	"github.com/dhanush0x96c/blueprint/internal/resolver"
)

// Context holds runtime dependencies for the application.
type Context struct {
	Config     *config.Config
	Discoverer *catalog.MultiSourceDiscoverer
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
	userSource := catalog.NewUserSource(cfg.TemplatesDir)
	downloadedSource := catalog.NewDownloadedSource(cfg.CacheDir)
	builtinSource := catalog.NewBuiltinSource()

	return &Context{
		Config: cfg,
		Discoverer: catalog.NewMultiSourceDiscoverer(
			userSource,
			downloadedSource,
			builtinSource,
		),
		Resolver: resolver.NewChainResolver(
			resolver.NewRemoteResolver(cfg.CacheDir),
			resolver.NewFSResolver(userSource),
			resolver.NewFSResolver(builtinSource),
		),
		Options: opts,
	}
}
