package resolver

import (
	"os"

	"github.com/dhanush0x96c/blueprint/internal/template"
)

// RemoteResolver resolves templates stored in remote Git repositories.
type RemoteResolver struct {
	cache *repoCache
}

// NewRemoteResolver creates a resolver that stores cloned repositories in cacheDir.
func NewRemoteResolver(cacheDir string) *RemoteResolver {
	return &RemoteResolver{cache: &repoCache{dir: cacheDir}}
}

// Resolve clones a URL-addressed Git repository on first use and resolves its root as a template.
// The ref may be a full URL or a short-ref like "github:user/repo" or "gitlab:user/repo".
// An optional "@tag" suffix pins the clone to a specific Git tag, e.g. "github:user/repo@v0.2.9".
func (r *RemoteResolver) Resolve(ref template.Ref) (*template.ResolvedTemplate, error) {
	u, tag, ok := normalizeRef(string(ref))
	if !ok {
		return nil, &template.NotFoundError{Ref: string(ref)}
	}

	dir, err := r.cache.cloneIfMissing(u, tag)
	if err != nil {
		return nil, err
	}

	return &template.ResolvedTemplate{FS: os.DirFS(dir), Path: "."}, nil
}
