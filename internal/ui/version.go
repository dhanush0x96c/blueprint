package ui

import (
	"io"

	"github.com/dhanush0x96c/blueprint/internal/version"
)

// RenderVersion prints the version information of Blueprint.
// When verbose is true, the git commit and build date are also included.
func RenderVersion(w io.Writer, info version.Info, verbose bool) {
	write(w, "Blueprint %s\n", info.Version)
	if verbose {
		write(w, "Git Commit: %s\n", info.GitCommit)
		write(w, "Build Date: %s\n", info.BuildDate)
	}
}
