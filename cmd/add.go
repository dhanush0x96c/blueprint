package cmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/dhanush0x96c/blueprint/internal/app"
	"github.com/dhanush0x96c/blueprint/internal/prompt"
	"github.com/dhanush0x96c/blueprint/internal/scaffold"
	"github.com/dhanush0x96c/blueprint/internal/template"
	"github.com/dhanush0x96c/blueprint/internal/template/engine"
	"github.com/dhanush0x96c/blueprint/internal/ui"
	"github.com/spf13/cobra"
)

type addOptions struct {
	target       string
	force        bool
	yes          bool
	varFlags     []string
	includeFlags []string
	excludeFlags []string
}

// NewAddCmd creates the add command.
func NewAddCmd(appCtx *app.Context) *cobra.Command {
	var opts addOptions

	cmd := &cobra.Command{
		Use:   "add <template>",
		Short: "Add an addon to a project",
		Long:  `Add an addon template to an existing project directory.`,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runAdd(cmd, appCtx, args, opts)
		},
	}

	cmd.Flags().StringVar(
		&opts.target,
		"target",
		".",
		"Target directory",
	)

	cmd.Flags().BoolVarP(
		&opts.force,
		"force",
		"f",
		false,
		"Overwrite existing files if they exist",
	)

	cmd.Flags().BoolVarP(
		&opts.yes,
		"yes",
		"y",
		false,
		"Accept defaults and disable prompts",
	)

	cmd.Flags().StringArrayVar(
		&opts.varFlags,
		"var",
		nil,
		`Set a template variable (format: key=value)`,
	)

	cmd.Flags().StringArrayVar(
		&opts.includeFlags,
		"include",
		nil,
		`Include a template addon (format: template-name)`,
	)

	cmd.Flags().StringArrayVar(
		&opts.excludeFlags,
		"exclude",
		nil,
		`Exclude a template addon (format: template-name)`,
	)

	return cmd
}

func runAdd(cmd *cobra.Command, appCtx *app.Context, args []string, opts addOptions) error {
	templateName := args[0]

	if opts.target == "" {
		return &invalidArgumentError{
			Message: "invalid target flag: empty directory path",
		}
	}

	if err := validateExistingDir(opts.target); err != nil {
		return err
	}

	parsedVars, err := parseVarFlags(opts.varFlags)
	if err != nil {
		return err
	}

	enabledIncludes, err := parseIncludeFlags(opts.includeFlags, opts.excludeFlags)
	if err != nil {
		return err
	}

	eng := engine.NewEngine(appCtx.Resolver)
	loaded, err := eng.LoadTemplate(template.Ref(templateName))
	if err != nil {
		return fmt.Errorf("add template %q: %w", templateName, err)
	}
	if loaded.Template.Type != template.TypeAddon {
		return &invalidArgumentError{
			Message: fmt.Sprintf("add template %q: template is of type %q, expected %q", templateName, loaded.Template.Type, template.TypeAddon),
			Hint:    "Run `bp list addons` to see available addon templates.",
		}
	}

	scaffolder := scaffold.NewScaffolder(eng, prompt.NewEngine())
	plan, err := scaffolder.Prepare(loaded, scaffold.PrepareOptions{
		OutputDir:       opts.target,
		Variables:       parsedVars,
		EnabledIncludes: enabledIncludes,
		Interactive:     !opts.yes,
	})
	if err != nil {
		return fmt.Errorf("add template %q: %w", templateName, err)
	}

	result, err := scaffolder.Execute(plan, scaffold.ExecuteOptions{
		DryRun:    appCtx.Options.DryRun,
		Overwrite: opts.force,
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
}

// TODO: move directory precondition validators into a shared use-case layer in internal/app to avoid duplicating them across future clients.
// validateExistingDir ensures dir exists and is a directory.
func validateExistingDir(dir string) error {
	info, err := os.Stat(dir)
	if errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("target directory %s does not exist", dir)
	}
	if err != nil {
		return fmt.Errorf("failed to check target directory: %w", err)
	}

	if !info.IsDir() {
		return fmt.Errorf("target path %s exists and is not a directory", dir)
	}

	return nil
}
