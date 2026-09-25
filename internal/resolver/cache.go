package resolver

import (
	"crypto/sha256"
	"fmt"
	"net/url"
	"os"
	"path/filepath"

	git "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
)

// repoCache manages the local clone cache directory.
// Each (url, tag) pair maps to a unique subdirectory keyed by a content hash.
type repoCache struct {
	dir string
}

// path returns the expected local directory for a given (url, tag) pair.
func (c *repoCache) path(u *url.URL, tag string) string {
	return filepath.Join(c.dir, cacheKey(u, tag))
}

// cloneIfMissing ensures a shallow clone of the given repository exists in the
// cache. If the directory is already present it is reused. Otherwise the cache
// root is created, the repository is cloned, and the directory path is returned.
func (c *repoCache) cloneIfMissing(u *url.URL, tag string) (string, error) {
	dir := c.path(u, tag)

	if _, err := os.Stat(dir); err != nil {
		if !os.IsNotExist(err) {
			return "", fmt.Errorf("check cached repository: %w", err)
		}

		if err := os.MkdirAll(c.dir, 0o755); err != nil {
			return "", fmt.Errorf("create template cache directory: %w", err)
		}

		cloneOpts := &git.CloneOptions{URL: u.String(), Depth: 1}
		if tag != "" {
			cloneOpts.ReferenceName = plumbing.NewTagReferenceName(tag)
		}
		if _, err := git.PlainClone(dir, false, cloneOpts); err != nil {
			return "", fmt.Errorf("clone remote template: %w", err)
		}
	}

	return dir, nil
}

// cacheKey produces a stable directory name for a (url, tag) pair.
// The tag is folded into the hash so that different tagged versions of the
// same repository are stored in separate cache directories.
func cacheKey(u *url.URL, tag string) string {
	key := u.String()
	if tag != "" {
		key += "@" + tag
	}
	sum := sha256.Sum256([]byte(key))
	return fmt.Sprintf("%x", sum[:])
}
