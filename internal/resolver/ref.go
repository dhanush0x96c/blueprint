package resolver

import (
	"net/url"
	"strings"
)

// expandRef converts short-form references to full HTTPS URLs.
//
// It handles two cases:
//
//  1. Provider short-refs (colon syntax):
//     "github:user/repo" → "https://github.com/user/repo"
//     "gitlab:user/repo" → "https://gitlab.com/user/repo"
//
//  2. Bare host/path refs (no scheme, hostname contains a dot):
//     "github.com/user/repo"     → "https://github.com/user/repo"
//     "github.com/user/repo.git" → "https://github.com/user/repo.git"
//
// Any other input is returned unchanged.
func expandRef(raw string) string {
	providers := map[string]string{
		"github": "https://github.com",
		"gitlab": "https://gitlab.com",
	}

	// Provider short-refs: "github:user/repo"
	prefix, rest, found := strings.Cut(raw, ":")
	if found {
		if base, ok := providers[strings.ToLower(prefix)]; ok {
			return base + "/" + rest
		}
	}

	// Bare host/path refs: "github.com/user/repo"
	// Only apply when there is no scheme ("://") and the first path segment
	// looks like a hostname (contains a dot).
	if !strings.Contains(raw, "://") {
		if host, _, ok := strings.Cut(raw, "/"); ok && strings.Contains(host, ".") {
			return "https://" + raw
		}
	}

	return raw
}

// parseRef splits an optional "@tag" suffix from the raw reference string.
//
// The tag separator is the last '@' found within the path portion of the ref.
// This correctly handles SSH URLs that contain '@' in the userinfo section
// (e.g. ssh://git@host/path@tag) — the userinfo '@' is never mistaken for a tag.
//
//	"github:user/repo@v0.2.9"              → base="github:user/repo",                    tag="v0.2.9"
//	"github.com/user/repo@v1"              → base="github.com/user/repo",                tag="v1"
//	"ssh://git@host/user/repo.git@v2"      → base="ssh://git@host/user/repo.git",        tag="v2"
//	"https://github.com/user/repo@v1"      → base="https://github.com/user/repo",        tag="v1"
//	"github:user/repo"                     → base="github:user/repo",                    tag=""
func parseRef(raw string) (base, tag string) {
	// Locate where the path portion starts so we never split on a userinfo '@'.
	//   - For URLs with "://" (e.g. "https://host/path", "ssh://git@host/path"):
	//     the path begins at the first '/' after "://".
	//   - For everything else (short-refs "github:user/repo", bare "github.com/user/repo"):
	//     the path begins at the first '/'.
	pathStart := 0
	if idx := strings.Index(raw, "://"); idx != -1 {
		afterScheme := raw[idx+3:]
		slashInHost := strings.Index(afterScheme, "/")
		if slashInHost == -1 {
			return raw, "" // no path — no tag possible
		}
		pathStart = idx + 3 + slashInHost
	} else {
		pathStart = strings.Index(raw, "/")
		if pathStart == -1 {
			return raw, "" // no path — no tag possible
		}
	}

	if i := strings.LastIndex(raw[pathStart:], "@"); i != -1 {
		splitAt := pathStart + i
		return raw[:splitAt], raw[splitAt+1:]
	}
	return raw, ""
}

// normalizeRef parses a raw reference into a canonical *url.URL and an optional
// tag string. The normalization pipeline is:
//
//  1. Strip any "@tag" suffix (parseRef).
//  2. Expand short-refs and bare host/path refs to full HTTPS URLs (expandRef).
//  3. Parse and validate the scheme (https, http, ssh, git, file).
//  4. Strip a trailing ".git" from the path so that "repo" and "repo.git"
//     resolve to the same canonical URL and share the same cache directory.
//
// Returns (url, tag, true) on success; (nil, "", false) otherwise.
func normalizeRef(ref string) (*url.URL, string, bool) {
	base, tag := parseRef(ref)
	expanded := expandRef(base)

	u, err := url.ParseRequestURI(expanded)
	if err != nil || u.Scheme == "" {
		return nil, "", false
	}

	switch u.Scheme {
	case "https", "http", "ssh", "git", "file":
		if u.Host == "" && u.Scheme != "file" {
			return nil, "", false
		}
		// Canonicalize: strip .git so repo and repo.git share the same cache.
		u.Path = strings.TrimSuffix(u.Path, ".git")
		return u, tag, true
	default:
		return nil, "", false
	}
}
