package cmd

import (
	"fmt"

	"github.com/dhanush0x96c/blueprint/internal/app"
	"github.com/dhanush0x96c/blueprint/internal/version"
	"github.com/spf13/cobra"
)

// NewVersionCmd creates the version command.
func NewVersionCmd(appCtx *app.Context) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print version information",
		Long:  "Print the version, commit hash, and build date of Blueprint.",
		Run: func(cmd *cobra.Command, _ []string) {
			w := cmd.OutOrStdout()
			if appCtx.Options.Verbose {
				_, _ = fmt.Fprintf(w, "Blueprint %s\n", version.Version)
				_, _ = fmt.Fprintf(w, "Git Commit: %s\n", version.GitCommit)
				_, _ = fmt.Fprintf(w, "Build Date: %s\n", version.BuildDate)
			} else {
				_, _ = fmt.Fprintf(w, "Blueprint %s\n", version.Version)
			}
		},
	}
}
