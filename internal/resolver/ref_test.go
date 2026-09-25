package resolver

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParseRef(t *testing.T) {
	tests := []struct {
		name     string
		raw      string
		wantBase string
		wantTag  string
	}{
		{
			name:     "short-ref with tag",
			raw:      "github:user/repo@v0.2.9",
			wantBase: "github:user/repo",
			wantTag:  "v0.2.9",
		},
		{
			name:     "full https URL with tag",
			raw:      "https://github.com/user/repo@v1.0.0",
			wantBase: "https://github.com/user/repo",
			wantTag:  "v1.0.0",
		},
		{
			name:     "short-ref without tag",
			raw:      "github:user/repo",
			wantBase: "github:user/repo",
			wantTag:  "",
		},
		{
			name:     "full URL without tag",
			raw:      "https://github.com/user/repo",
			wantBase: "https://github.com/user/repo",
			wantTag:  "",
		},
		{
			name:     "gitlab short-ref with tag",
			raw:      "gitlab:org/project@main",
			wantBase: "gitlab:org/project",
			wantTag:  "main",
		},
		{
			name:     "bare host/path with tag",
			raw:      "github.com/user/repo@v2",
			wantBase: "github.com/user/repo",
			wantTag:  "v2",
		},
		// SSH URLs contain '@' in userinfo — must not be treated as a tag separator.
		{
			name:     "ssh URL with userinfo — no tag",
			raw:      "ssh://git@git.example.com/user/repo.git",
			wantBase: "ssh://git@git.example.com/user/repo.git",
			wantTag:  "",
		},
		{
			name:     "ssh URL with userinfo and path tag",
			raw:      "ssh://git@git.example.com/user/repo.git@v2",
			wantBase: "ssh://git@git.example.com/user/repo.git",
			wantTag:  "v2",
		},
		// No path means no tag is possible.
		{
			name:     "hostname only — no path",
			raw:      "github.com",
			wantBase: "github.com",
			wantTag:  "",
		},
		{
			name:     "https URL with no path",
			raw:      "https://example.com",
			wantBase: "https://example.com",
			wantTag:  "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			base, tag := parseRef(tt.raw)
			assert.Equal(t, tt.wantBase, base)
			assert.Equal(t, tt.wantTag, tag)
		})
	}
}

func TestNormalizeRef(t *testing.T) {
	// The canonical URL that all equivalent forms of "github.com/user/repo" must produce.
	const canonicalURL = "https://github.com/user/repo"

	tests := []struct {
		name    string
		ref     string
		wantURL string
		wantTag string
		wantOK  bool
	}{
		// Provider short-refs
		{
			name:    "github short-ref without tag",
			ref:     "github:user/repo",
			wantURL: canonicalURL,
			wantOK:  true,
		},
		{
			name:    "github short-ref with tag",
			ref:     "github:user/repo@v0.2.9",
			wantURL: canonicalURL,
			wantTag: "v0.2.9",
			wantOK:  true,
		},
		{
			name:    "github short-ref with .git suffix",
			ref:     "github:user/repo.git",
			wantURL: canonicalURL,
			wantOK:  true,
		},
		{
			name:    "gitlab short-ref with tag",
			ref:     "gitlab:org/project@v1.0.0",
			wantURL: "https://gitlab.com/org/project",
			wantTag: "v1.0.0",
			wantOK:  true,
		},

		// Full HTTPS URLs
		{
			name:    "full https URL without tag",
			ref:     "https://github.com/user/repo",
			wantURL: canonicalURL,
			wantOK:  true,
		},
		{
			name:    "full https URL with .git suffix",
			ref:     "https://github.com/user/repo.git",
			wantURL: canonicalURL,
			wantOK:  true,
		},
		{
			name:    "full https URL with tag",
			ref:     "https://github.com/user/repo@v2",
			wantURL: canonicalURL,
			wantTag: "v2",
			wantOK:  true,
		},
		{
			name:    "full https URL with .git suffix and tag",
			ref:     "https://github.com/user/repo.git@v2",
			wantURL: canonicalURL,
			wantTag: "v2",
			wantOK:  true,
		},

		// Bare host/path refs (no scheme)
		{
			name:    "bare host/path ref",
			ref:     "github.com/user/repo",
			wantURL: canonicalURL,
			wantOK:  true,
		},
		{
			name:    "bare host/path ref with .git suffix",
			ref:     "github.com/user/repo.git",
			wantURL: canonicalURL,
			wantOK:  true,
		},
		{
			name:    "bare host/path ref with tag",
			ref:     "github.com/user/repo@v0.2.9",
			wantURL: canonicalURL,
			wantTag: "v0.2.9",
			wantOK:  true,
		},
		{
			name:    "bare host/path ref with .git suffix and tag",
			ref:     "github.com/user/repo.git@v0.2.9",
			wantURL: canonicalURL,
			wantTag: "v0.2.9",
			wantOK:  true,
		},

		// Remotes other than github/gitlab — fully expanded URLs are accepted as-is.
		// normalizeRef only validates the scheme; whether the URL actually hosts a
		// git repository is discovered at clone time.
		{
			name:    "bitbucket https URL",
			ref:     "https://bitbucket.org/user/repo",
			wantURL: "https://bitbucket.org/user/repo",
			wantOK:  true,
		},
		{
			name:    "bitbucket bare host/path",
			ref:     "bitbucket.org/user/repo",
			wantURL: "https://bitbucket.org/user/repo",
			wantOK:  true,
		},
		{
			name:    "codeberg https URL",
			ref:     "https://codeberg.org/user/repo",
			wantURL: "https://codeberg.org/user/repo",
			wantOK:  true,
		},
		{
			name:    "self-hosted gitea instance",
			ref:     "https://git.example.com/user/repo",
			wantURL: "https://git.example.com/user/repo",
			wantOK:  true,
		},
		{
			name:    "ssh remote — no tag",
			ref:     "ssh://git@git.example.com/user/repo.git",
			wantURL: "ssh://git@git.example.com/user/repo",
			wantOK:  true,
		},
		{
			name:    "ssh remote with tag",
			ref:     "ssh://git@git.example.com/user/repo.git@v2",
			wantURL: "ssh://git@git.example.com/user/repo",
			wantTag: "v2",
			wantOK:  true,
		},

		// Non-git URLs with a supported scheme are accepted by normalizeRef —
		// URL normalization cannot know whether a host serves git. The failure
		// surfaces later when git.PlainClone is called.
		{
			name:    "arbitrary https URL accepted",
			ref:     "https://example.com/not-a-repo",
			wantURL: "https://example.com/not-a-repo",
			wantOK:  true,
		},
		{
			name:    "https URL with no path accepted",
			ref:     "https://example.com",
			wantURL: "https://example.com",
			wantOK:  true,
		},

		// Rejected inputs
		{
			name:   "plain template name — not a URL",
			ref:    "go-cli",
			wantOK: false,
		},
		{
			name:   "user/repo without hostname — not a URL",
			ref:    "user/repo",
			wantOK: false,
		},
		{
			name:   "hostname only — no path segment",
			ref:    "github.com",
			wantOK: false,
		},
		{
			name:   "unknown scheme rejected",
			ref:    "ftp://example.com/repo",
			wantOK: false,
		},
		{
			name:   "https URL missing host rejected",
			ref:    "https:///no-host",
			wantOK: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u, tag, ok := normalizeRef(tt.ref)
			assert.Equal(t, tt.wantOK, ok)
			if tt.wantOK {
				assert.Equal(t, tt.wantURL, u.String())
				assert.Equal(t, tt.wantTag, tag)
			} else {
				assert.Nil(t, u)
			}
		})
	}
}
