package resolver

import (
	"crypto/sha256"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	git "github.com/go-git/go-git/v5"

	"github.com/dhanush0x96c/blueprint/internal/template"
)

// RemoteResolver resolves templates stored in remote Git repositories.
type RemoteResolver struct {
	cacheDir string
}

// NewRemoteResolver creates a resolver that stores cloned repositories in cacheDir.
func NewRemoteResolver(cacheDir string) *RemoteResolver {
	return &RemoteResolver{cacheDir: cacheDir}
}

// Resolve clones a URL-addressed Git repository on first use and resolves its root as a template.
// The ref may be a full URL or a short-ref like "github:user/repo" or "gitlab:user/repo".
func (r *RemoteResolver) Resolve(ref template.Ref) (*template.ResolvedTemplate, error) {
	url, ok := toGitURL(string(ref))
	if !ok {
		return nil, &template.NotFoundError{Ref: string(ref)}
	}

	repositoryDir := filepath.Join(r.cacheDir, cacheKey(url))
	if _, err := os.Stat(repositoryDir); err != nil {
		if !os.IsNotExist(err) {
			return nil, fmt.Errorf("check cached repository: %w", err)
		}

		if err := os.MkdirAll(r.cacheDir, 0o755); err != nil {
			return nil, fmt.Errorf("create template cache directory: %w", err)
		}
		if _, err := git.PlainClone(repositoryDir, false, &git.CloneOptions{URL: url, Depth: 1}); err != nil {
			return nil, fmt.Errorf("clone remote template: %w", err)
		}
	}

	return &template.ResolvedTemplate{FS: os.DirFS(repositoryDir), Path: "."}, nil
}

// expandRef converts provider short-refs to full HTTPS URLs.
//
//	"github:user/repo" → "https://github.com/user/repo"
//	"gitlab:user/repo" → "https://gitlab.com/user/repo"
//
// Any other input is returned unchanged.
func expandRef(raw string) string {
	providers := map[string]string{
		"github": "https://github.com",
		"gitlab": "https://gitlab.com",
	}

	prefix, rest, found := strings.Cut(raw, ":")
	if !found {
		return raw
	}

	if base, ok := providers[strings.ToLower(prefix)]; ok {
		return base + "/" + rest
	}

	return raw
}

// toGitURL expands short-refs and returns the canonical URL if it is a valid Git URL.
func toGitURL(raw string) (string, bool) {
	expanded := expandRef(raw)
	if isGitURL(expanded) {
		return expanded, true
	}
	return "", false
}

func isGitURL(ref string) bool {
	u, err := url.ParseRequestURI(ref)
	if err != nil || u.Scheme == "" {
		return false
	}

	switch u.Scheme {
	case "https", "http", "ssh", "git", "file":
		return u.Host != "" || u.Scheme == "file"
	default:
		return false
	}
}

func cacheKey(remoteURL string) string {
	sum := sha256.Sum256([]byte(remoteURL))
	return fmt.Sprintf("%x", sum[:])
}
