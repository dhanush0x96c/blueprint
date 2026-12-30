package cmd

import (
	"fmt"
	"strings"

	"github.com/dhanush0x96c/blueprint/internal/app"
	"github.com/dhanush0x96c/blueprint/internal/cli"
	"github.com/dhanush0x96c/blueprint/internal/search"
	"github.com/dhanush0x96c/blueprint/internal/ui"
	"github.com/spf13/cobra"
)

const (
	defaultSearchLimit = 30
	minSearchLimit     = 1
	maxSearchLimit     = 100
)

// NewSearchCmd creates the search command.
func NewSearchCmd(appCtx *app.Context) *cobra.Command {
	var (
		limit        int
		sortBy       string
		owners       []string
		templateType string
		tags         []string
	)

	cmd := &cobra.Command{
		Use:   "search [<query>]",
		Short: "Search remote template repositories on GitHub",
		Long:  "Search remote template repositories on GitHub tagged with the bp-template topic.",
		Args:  cobra.MaximumNArgs(1),
		// TODO: extract RunE into a runSearch helper.
		RunE: func(cmd *cobra.Command, args []string) error {
			var query string
			if len(args) == 1 {
				query = strings.TrimSpace(args[0])
			}

			if limit < minSearchLimit || limit > maxSearchLimit {
				return &cli.InvalidArgumentError{
					Message: fmt.Sprintf("--limit must be between %d and %d (got %d)", minSearchLimit, maxSearchLimit, limit),
				}
			}

			if sortBy == "" {
				if query == "" {
					sortBy = "stars"
				} else {
					sortBy = "best-match"
				}
			}
			switch sortBy {
			case "stars", "updated", "best-match":
			default:
				return &cli.InvalidArgumentError{
					Message: fmt.Sprintf("invalid --sort value %q (valid: stars, updated, best-match)", sortBy),
				}
			}

			templateType = strings.ToLower(strings.TrimSpace(templateType))
			switch templateType {
			case "", "project", "addon":
			default:
				return &cli.InvalidArgumentError{
					Message: fmt.Sprintf("invalid --type value %q (valid: project, addon)", templateType),
				}
			}

			var token string
			if appCtx.Config != nil {
				token = appCtx.Config.GitHubToken
			}
			searcher, err := search.NewGitHubSearcher(token)
			if err != nil {
				return err
			}
			results, err := searcher.Search(cmd.Context(), search.Options{
				Query:  query,
				Limit:  limit,
				Sort:   sortBy,
				Owners: owners,
				Type:   templateType,
				Tags:   tags,
			})
			if err != nil {
				return err
			}

			ui.RenderSearchResults(cmd.OutOrStdout(), results)
			return nil
		},
	}

	cmd.Flags().IntVarP(
		&limit,
		"limit",
		"l",
		defaultSearchLimit,
		"Maximum number of repositories to fetch (1-100)",
	)

	cmd.Flags().StringVar(
		&sortBy,
		"sort",
		"",
		"Sort fetched repositories: stars, updated, best-match (default: best-match; stars when no query is given)",
	)

	cmd.Flags().StringSliceVar(
		&owners,
		"owner",
		nil,
		"Filter results by repository owner or organization",
	)

	cmd.Flags().StringVar(
		&templateType,
		"type",
		"",
		"Filter by template type: project, addon (matches bp-project / bp-addon topic)",
	)

	cmd.Flags().StringSliceVar(
		&tags,
		"tags",
		nil,
		"Filter by additional GitHub topics (comma-separated, matches ALL specified topics)",
	)

	// TODO: implement --web / -w flag to open search results in the default browser.

	return cmd
}
