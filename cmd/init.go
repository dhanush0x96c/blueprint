package cmd

import (
	"fmt"

	"github.com/dhanush0x96c/blueprint/internal/app"
	"github.com/dhanush0x96c/blueprint/internal/cli"
	"github.com/dhanush0x96c/blueprint/internal/prompt"
	"github.com/dhanush0x96c/blueprint/internal/scaffold"
	"github.com/dhanush0x96c/blueprint/internal/template"
	"github.com/dhanush0x96c/blueprint/internal/template/engine"
	"github.com/dhanush0x96c/blueprint/internal/ui"
	"github.com/spf13/cobra"
)

// NewInitCmd creates the init command.
func NewInitCmd(appCtx *app.Context) *cobra.Command {
	var (
		force        bool
		yes          bool
		varFlags     []string
		includeFlags []string
		excludeFlags []string
	)

	cmd := &cobra.Command{
		Use:   "init <template> [output-dir]",
		Short: "Initialize a new project",
		Long:  `Initialize a new project from a template.`,
		Args:  cobra.RangeArgs(1, 2),
		// TODO: extract RunE into a runInit helper.
		RunE: func(cmd *cobra.Command, args []string) error {
			templateName := args[0]

			var outputDir string
			if len(args) > 1 {
				outputDir = args[1]
				if !force {
					if err := cli.ValidateEmptyOrNewDir(outputDir); err != nil {
						return fmt.Errorf("init template %q: %w", templateName, err)
					}
				}
			}

			vars, err := cli.ParseVarFlags(varFlags)
			if err != nil {
				return err
			}

			enabledIncludes, err := cli.ParseIncludeFlags(includeFlags, excludeFlags)
			if err != nil {
				return err
			}

			eng := engine.NewEngine(appCtx.Resolver)
			loaded, err := eng.LoadTemplate(template.Ref(templateName))
			if err != nil {
				return fmt.Errorf("init template %q: %w", templateName, err)
			}
			if loaded.Template.Type != template.TypeProject {
				return fmt.Errorf("init template %q: template is of type %q, expected %q", templateName, loaded.Template.Type, template.TypeProject)
			}

			scaffolder := scaffold.NewScaffolder(eng, prompt.NewEngine())
			plan, err := scaffolder.Prepare(loaded, scaffold.PrepareOptions{
				OutputDir:       outputDir,
				Variables:       vars,
				EnabledIncludes: enabledIncludes,
				Interactive:     !yes,
			})
			if err != nil {
				return fmt.Errorf("init template %q: %w", templateName, err)
			}

			if outputDir == "" && !force {
				if err := cli.ValidateEmptyOrNewDir(plan.OutputDir); err != nil {
					return fmt.Errorf("init template %q: %w", templateName, err)
				}
			}

			result, err := scaffolder.Execute(plan, scaffold.ExecuteOptions{
				DryRun:    appCtx.Options.DryRun,
				Overwrite: force,
			})
			if err != nil {
				return fmt.Errorf("init template %q: %w", templateName, err)
			}

			if appCtx.Options.DryRun {
				ui.RenderDryRunResult(cmd.OutOrStdout(), result)
			} else {
				ui.RenderResult(cmd.OutOrStdout(), result)
			}

			return nil
		},
	}

	cmd.Flags().BoolVarP(
		&force,
		"force",
		"f",
		false,
		"Overwrite existing files if they exist",
	)

	cmd.Flags().BoolVarP(
		&yes,
		"yes",
		"y",
		false,
		"Accept defaults and disable prompts",
	)

	cmd.Flags().StringArrayVar(
		&varFlags,
		"var",
		nil,
		`Set a template variable (format: key=value)`,
	)

	cmd.Flags().StringArrayVar(
		&includeFlags,
		"include",
		nil,
		`Include a template addon (format: template-name)`,
	)

	cmd.Flags().StringArrayVar(
		&excludeFlags,
		"exclude",
		nil,
		`Exclude a template addon (format: template-name)`,
	)

	return cmd
}
