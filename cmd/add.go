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

// NewAddCmd creates the add command.
func NewAddCmd(appCtx *app.Context) *cobra.Command {
	var (
		target       string
		force        bool
		yes          bool
		varFlags     []string
		includeFlags []string
		excludeFlags []string
	)

	cmd := &cobra.Command{
		Use:   "add <template>",
		Short: "Add an addon to a project",
		Long:  `Add an addon template to an existing project directory.`,
		Args:  cobra.ExactArgs(1),
		// TODO: extract RunE into a runAdd helper.
		RunE: func(cmd *cobra.Command, args []string) error {
			templateName := args[0]

			if target == "" {
				return fmt.Errorf("invalid target flag: empty directory path")
			}

			if err := cli.ValidateExistingDir(target); err != nil {
				return err
			}

			parsedVars, err := cli.ParseVarFlags(varFlags)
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
				return fmt.Errorf("add template %q: %w", templateName, err)
			}
			if loaded.Template.Type != template.TypeAddon {
				return fmt.Errorf("add template %q: template is of type %q, expected %q", templateName, loaded.Template.Type, template.TypeAddon)
			}

			scaffolder := scaffold.NewScaffolder(eng, prompt.NewEngine())
			plan, err := scaffolder.Prepare(loaded, scaffold.PrepareOptions{
				OutputDir:       target,
				Variables:       parsedVars,
				EnabledIncludes: enabledIncludes,
				Interactive:     !yes,
			})
			if err != nil {
				return fmt.Errorf("add template %q: %w", templateName, err)
			}

			result, err := scaffolder.Execute(plan, scaffold.ExecuteOptions{
				DryRun:    appCtx.Options.DryRun,
				Overwrite: force,
			})
			if err != nil {
				return fmt.Errorf("add template %q: %w", templateName, err)
			}

			if appCtx.Options.DryRun {
				ui.RenderDryRunResult(cmd.OutOrStdout(), result)
			} else {
				ui.RenderResult(cmd.OutOrStdout(), result)
			}

			return nil
		},
	}

	cmd.Flags().StringVar(
		&target,
		"target",
		".",
		"Target directory",
	)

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
