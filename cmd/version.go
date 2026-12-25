package cmd

import (
	"github.com/dhanush0x96c/blueprint/internal/app"
	"github.com/dhanush0x96c/blueprint/internal/ui"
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
			ui.RenderVersion(cmd.OutOrStdout(), version.Get(), appCtx.Options.Verbose)
		},
	}
}
