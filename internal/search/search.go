// Package search queries remote template repositories on GitHub.
package search

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/dhanush0x96c/blueprint/internal/template"
	"github.com/google/go-github/v93/github"
)

const (
	topicTemplate = "bp-template"
	topicProject  = "bp-project"
	topicAddon    = "bp-addon"
)

// Options configures a remote template search on GitHub.
type Options struct {
	Query  string
	Limit  int
	Sort   string
	Owners []string
	Type   string
	Tags   []string
}

// Result represents a matching remote template repository.
type Result struct {
	Ref         string
	Type        template.Type
	Stars       int
	UpdatedAt   time.Time
	Description string
}

// GitHubSearcher searches GitHub repositories tagged with bp-template.
type GitHubSearcher struct {
	client *github.Client
}

// NewGitHubSearcher creates a GitHubSearcher. If token is non-empty, requests
// are authenticated to increase GitHub API rate limits.
func NewGitHubSearcher(token string) (*GitHubSearcher, error) {
	var opts []github.ClientOptionsFunc
	if token != "" {
		opts = append(opts, github.WithAuthToken(token))
	}
	client, err := github.NewClient(opts...)
	if err != nil {
		return nil, fmt.Errorf("create GitHub client: %w", err)
	}
	return &GitHubSearcher{client: client}, nil
}

// Search queries GitHub for template repositories matching opts.
func (s *GitHubSearcher) Search(ctx context.Context, opts Options) ([]Result, error) {
	query := buildQuery(opts)
	searchOpts := &github.SearchOptions{
		ListOptions: github.ListOptions{
			PerPage: opts.Limit,
		},
	}

	if opts.Sort == "stars" || opts.Sort == "updated" {
		searchOpts.Sort = opts.Sort
		searchOpts.Order = "desc"
	}

	res, _, err := s.client.Search.Repositories(ctx, query, searchOpts)
	if err != nil {
		return nil, formatSearchError(err)
	}

	results := make([]Result, 0, len(res.Repositories))
	for _, repo := range res.Repositories {
		var updated time.Time
		if repo.UpdatedAt != nil {
			updated = repo.UpdatedAt.Time
		}
		results = append(results, Result{
			Ref:         "github:" + repo.GetFullName(),
			Type:        detectTemplateType(repo.Topics),
			Stars:       repo.GetStargazersCount(),
			UpdatedAt:   updated,
			Description: repo.GetDescription(),
		})
	}

	return results, nil
}

func buildQuery(opts Options) string {
	var parts []string
	if q := strings.TrimSpace(opts.Query); q != "" {
		parts = append(parts, q)
	}

	parts = append(parts, "topic:"+topicTemplate)

	switch strings.ToLower(opts.Type) {
	case string(template.TypeProject):
		parts = append(parts, "topic:"+topicProject)
	case string(template.TypeAddon):
		parts = append(parts, "topic:"+topicAddon)
	}

	for _, tag := range opts.Tags {
		if t := strings.TrimSpace(tag); t != "" {
			parts = append(parts, "topic:"+t)
		}
	}

	for _, owner := range opts.Owners {
		if o := strings.TrimSpace(owner); o != "" {
			parts = append(parts, "user:"+o)
		}
	}

	return strings.Join(parts, " ")
}

func detectTemplateType(topics []string) template.Type {
	if slices.Contains(topics, topicProject) {
		return template.TypeProject
	}
	if slices.Contains(topics, topicAddon) {
		return template.TypeAddon
	}
	return ""
}

func formatSearchError(err error) error {
	var rateLimitErr *github.RateLimitError
	var abuseErr *github.AbuseRateLimitError
	if errors.As(err, &rateLimitErr) || errors.As(err, &abuseErr) {
		return errors.New("GitHub API rate limit exceeded; set GITHUB_TOKEN to increase rate limits")
	}

	var errResp *github.ErrorResponse
	if errors.As(err, &errResp) && errResp.Response != nil && errResp.Response.StatusCode == http.StatusUnauthorized {
		return errors.New("GitHub authentication failed; check your GITHUB_TOKEN")
	}

	return fmt.Errorf("search GitHub repositories: %w", err)
}
