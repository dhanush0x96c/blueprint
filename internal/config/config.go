// Package config handles configuration loading, environment variables, and filesystem paths.
package config

// Config is the root configuration model for the application.
type Config struct {
	TemplatesDir string `yaml:"templates_dir"`
	CacheDir     string `yaml:"cache_dir"`
}
