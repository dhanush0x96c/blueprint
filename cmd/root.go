// Package cmd implements the command-line commands for blueprint.
package cmd

import (
	"fmt"

	"github.com/dhanush0x96c/blueprint/internal/app"
	"github.com/dhanush0x96c/blueprint/internal/config"
	"github.com/dhanush0x96c/blueprint/internal/ui"
	"github.com/spf13/cobra"
)

// NewRootCmd creates the root command for blueprint.
func NewRootCmd() *cobra.Command {
	cfgLoader := config.Loader{
		EnvPrefix: "BLUEPRINT",
		CLIArgs:   map[string]string{},
	}
	appCtx := new(app.Context)
	options := app.Options{}

	cmd := &cobra.Command{
		Use:           "bp",
		Short:         "Universal project scaffolding",
		Long:          "Blueprint scaffolds projects from composable templates.",
		SilenceErrors: true,
		SilenceUsage:  true,
		PersistentPreRunE: func(_ *cobra.Command, _ []string) error {
			cfg, err := cfgLoader.Load()
			if err != nil {
				return fmt.Errorf("load config: %w", err)
			}
			ctx := app.NewContext(cfg, options)
			*appCtx = *ctx

			return nil
		},
	}

	cmd.PersistentFlags().StringVar(
		&cfgLoader.ConfigFile,
		"config",
		"",
		config.DefaultPathUsage(),
	)

	cmd.PersistentFlags().BoolVarP(
		&options.Verbose,
		"verbose",
		"v",
		false,
		"Enable verbose output",
	)

	cmd.PersistentFlags().BoolVar(
		&options.DryRun,
		"dry-run",
		false,
		"Preview actions without writing files",
	)

	cmd.AddCommand(NewInitCmd(appCtx))
	cmd.AddCommand(NewAddCmd(appCtx))
	cmd.AddCommand(NewListCmd(appCtx))
	cmd.AddCommand(NewSearchCmd(appCtx))
	cmd.AddCommand(NewVersionCmd(appCtx))

	return cmd
}

// Execute runs the root command and returns the exit code.
func Execute() int {
	cmd := NewRootCmd()
	if err := cmd.Execute(); err != nil {
		classified := classifyError(err)
		ui.RenderError(cmd.ErrOrStderr(), classified.msg, classified.hint)
		return classified.code
	}
	return ExitSuccess
}
