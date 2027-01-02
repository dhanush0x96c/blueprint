package cmd

import (
	"fmt"
	"strings"

	"github.com/dhanush0x96c/blueprint/internal/app"
	"github.com/dhanush0x96c/blueprint/internal/search"
	"github.com/dhanush0x96c/blueprint/internal/template"
	"github.com/dhanush0x96c/blueprint/internal/ui"
	"github.com/spf13/cobra"
)

const (
	defaultSearchLimit = 30
	minSearchLimit     = 1
	maxSearchLimit     = 100
)

type searchOptions struct {
	limit        int
	sortBy       string
	owners       []string
	templateType string
	tags         []string
}

// NewSearchCmd creates the search command.
func NewSearchCmd(appCtx *app.Context) *cobra.Command {
	var opts searchOptions

	cmd := &cobra.Command{
		Use:   "search [<query>]",
		Short: "Search remote template repositories on GitHub",
		Long:  "Search remote template repositories on GitHub tagged with the bp-template topic.",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runSearch(cmd, appCtx, args, opts)
		},
	}

	cmd.Flags().IntVarP(
		&opts.limit,
		"limit",
		"l",
		defaultSearchLimit,
		"Maximum number of repositories to fetch (1-100)",
	)

	cmd.Flags().StringVar(
		&opts.sortBy,
		"sort",
		"",
		"Sort fetched repositories: stars, updated, best-match (default: best-match; stars when no query is given)",
	)

	cmd.Flags().StringSliceVar(
		&opts.owners,
		"owner",
		nil,
		"Filter results by repository owner or organization",
	)

	cmd.Flags().StringVar(
		&opts.templateType,
		"type",
		"",
		"Filter by template type: project, addon (matches bp-project / bp-addon topic)",
	)

	cmd.Flags().StringSliceVar(
		&opts.tags,
		"tags",
		nil,
		"Filter by additional GitHub topics (comma-separated, matches ALL specified topics)",
	)

	// TODO: implement --web / -w flag to open search results in the default browser.

	return cmd
}

func runSearch(cmd *cobra.Command, appCtx *app.Context, args []string, opts searchOptions) error {
	var query string
	if len(args) == 1 {
		query = strings.TrimSpace(args[0])
	}

	if opts.limit < minSearchLimit || opts.limit > maxSearchLimit {
		return &invalidArgumentError{
			Message: fmt.Sprintf("--limit must be between %d and %d (got %d)", minSearchLimit, maxSearchLimit, opts.limit),
		}
	}

	if opts.sortBy == "" {
		if query == "" {
			opts.sortBy = "stars"
		} else {
			opts.sortBy = "best-match"
		}
	}
	switch opts.sortBy {
	case "stars", "updated", "best-match":
	default:
		return &invalidArgumentError{
			Message: fmt.Sprintf("invalid --sort value %q (valid: stars, updated, best-match)", opts.sortBy),
		}
	}

	var filterType template.Type
	if opts.templateType = strings.TrimSpace(opts.templateType); opts.templateType != "" {
		t, ok := parseTemplateType(opts.templateType)
		if !ok {
			return &invalidArgumentError{
				Message: fmt.Sprintf("invalid --type value %q (valid: project, addon)", opts.templateType),
			}
		}
		filterType = t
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
		Limit:  opts.limit,
		Sort:   opts.sortBy,
		Owners: opts.owners,
		Type:   filterType,
		Tags:   opts.tags,
	})
	if err != nil {
		return err
	}

	ui.RenderSearchResults(cmd.OutOrStdout(), results)
	return nil
}
