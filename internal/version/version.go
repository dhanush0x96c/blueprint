// Package version holds build-time version and release metadata.
package version

// Set at build time via ldflags
var (
	Version   = "dev"
	GitCommit = "unknown"
	BuildDate = "unknown"
)

// Info holds build-time version and release metadata.
type Info struct {
	Version   string
	GitCommit string
	BuildDate string
}

// Get returns the current build-time version metadata.
func Get() Info {
	return Info{
		Version:   Version,
		GitCommit: GitCommit,
		BuildDate: BuildDate,
	}
}
