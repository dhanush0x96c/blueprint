package cmd

import (
	"github.com/dhanush0x96c/blueprint/internal/app"
	"github.com/dhanush0x96c/blueprint/internal/catalog"
	"github.com/dhanush0x96c/blueprint/internal/cli"
	"github.com/dhanush0x96c/blueprint/internal/template"
	"github.com/dhanush0x96c/blueprint/internal/ui"
	"github.com/spf13/cobra"
)

// NewListCmd creates the list command.
func NewListCmd(appCtx *app.Context) *cobra.Command {
	var (
		sourceFilter string
		quiet        bool
		tags         []string
	)

	cmd := &cobra.Command{
		Use:   "list [projects|addons]",
		Short: "List available templates",
		Long:  "List available templates, optionally filtered by type, source, and tags.",
		Args:  cobra.MaximumNArgs(1),
		// TODO: extract RunE into a runList helper.
		RunE: func(cmd *cobra.Command, args []string) error {
			var filterType template.Type
			showType := len(args) == 0
			if !showType {
				t, err := cli.ValidateTemplateTypeArg(args[0])
				if err != nil {
					return err
				}
				filterType = t
			}

			groups, err := appCtx.Discoverer.Discover(catalog.DiscoverOptions{
				Type:         filterType,
				Source:       catalog.SourceType(sourceFilter),
				Tags:         tags,
				IgnoreErrors: true,
			})
			if err != nil {
				return err
			}

			uiGroups := make([]ui.TemplateListGroup, 0, len(groups))
			for _, g := range groups {
				if g.Count == 0 {
					continue
				}

				entries := make([]ui.TemplateListEntry, 0, len(g.Results))
				for _, res := range g.Results {
					entries = append(entries, ui.TemplateListEntry{
						Name:        res.Metadata.Name,
						Type:        res.Metadata.Type,
						Description: res.Metadata.Description,
					})
				}
				uiGroups = append(uiGroups, ui.TemplateListGroup{
					Source:  g.Source,
					Entries: entries,
				})
			}

			ui.RenderTemplateList(cmd.OutOrStdout(), uiGroups, quiet, showType)
			return nil
		},
	}

	cmd.Flags().StringVarP(
		&sourceFilter,
		"source",
		"s",
		"",
		"Filter by source: builtin, user, downloaded (default: all)",
	)

	cmd.Flags().BoolVarP(
		&quiet,
		"quiet",
		"q",
		false,
		"Show compact output (name only)",
	)

	cmd.Flags().StringSliceVarP(
		&tags,
		"tags",
		"t",
		nil,
		"Filter by tags (comma-separated). Matches templates that contain ANY of the specified tags.",
	)

	return cmd
}
