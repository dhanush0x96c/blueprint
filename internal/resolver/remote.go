package resolver

import (
	"crypto/sha256"
	"fmt"
	"net/url"
	"os"
	"path/filepath"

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
func (r *RemoteResolver) Resolve(ref template.Ref) (*template.ResolvedTemplate, error) {
	if !isGitURL(ref.Name) {
		return nil, &template.NotFoundError{Name: ref.Name}
	}

	repositoryDir := filepath.Join(r.cacheDir, cacheKey(ref.Name))
	if _, err := os.Stat(repositoryDir); err != nil {
		if !os.IsNotExist(err) {
			return nil, fmt.Errorf("check cached repository: %w", err)
		}

		if err := os.MkdirAll(r.cacheDir, 0o755); err != nil {
			return nil, fmt.Errorf("create template cache directory: %w", err)
		}
		if _, err := git.PlainClone(repositoryDir, false, &git.CloneOptions{URL: ref.Name, Depth: 1}); err != nil {
			return nil, fmt.Errorf("clone remote template: %w", err)
		}
	}

	return &template.ResolvedTemplate{FS: os.DirFS(repositoryDir), Path: "."}, nil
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
