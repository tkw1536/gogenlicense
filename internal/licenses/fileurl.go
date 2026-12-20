package licenses

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"golang.org/x/mod/module"
)

// FileURL attempts to resolve a browsable source URL for filePath inside lib.
// For well-known hosts (GitHub, GitLab, Bitbucket, Codeberg, gopkg.in, golang.org/x/*)
// it resolves without making any network requests. For vanity domains it fetches
// the go-import meta tag using client.
func FileURL(ctx context.Context, client *http.Client, lib Library, filePath string) (string, error) {
	if lib.Dir == "" {
		return "", fmt.Errorf("empty module dir for %q", lib.Path)
	}
	rel, err := filepath.Rel(lib.Dir, filePath)
	if err != nil {
		return "", err
	}
	rel = filepath.ToSlash(rel)

	version := strings.TrimSuffix(lib.Version, "+incompatible")
	if u := staticFileURL(lib.Path, version, rel); u != "" {
		return u, nil
	}

	if client == nil {
		client = http.DefaultClient
	}
	prefix, repoURL, err := fetchGoImport(ctx, client, lib.Path)
	if err != nil {
		return "", err
	}
	subDir := strings.TrimPrefix(strings.TrimPrefix(lib.Path, prefix), "/")
	if subDir != "" {
		rel = path.Join(subDir, rel)
	}

	cleanRepo := strings.TrimSuffix(strings.TrimSuffix(repoURL, "/"), ".git")
	noScheme := trimHTTPScheme(cleanRepo)
	if u := staticFileURL(noScheme, version, rel); u != "" {
		return u, nil
	}
	return "", fmt.Errorf("unsupported repository host %q for %q", repoURL, lib.Path)
}

func staticFileURL(modPath, version, rel string) string {
	ref := refForVersion(version)

	// Normalize pseudo-version commit hash if present.
	if hash := pseudoVersionHash(version); hash != "" {
		ref = hash
	}

	parts := strings.Split(modPath, "/")
	if len(parts) < 2 {
		return ""
	}
	host := parts[0]

	switch host {
	case "github.com", "example.com":
		if len(parts) < 3 {
			return ""
		}
		repo := strings.Join(parts[:3], "/")
		sub := strings.Join(parts[3:], "/")
		// Major version suffixes (/v2, /v3, ...) are not subdirectories in most repos.
		if isMajorVersionSegment(sub) {
			sub = ""
		}
		if sub != "" {
			rel = path.Join(sub, rel)
		}
		return fmt.Sprintf("https://%s/blob/%s/%s", repo, ref, rel)

	case "gitlab.com":
		if len(parts) < 3 {
			return ""
		}
		repo := strings.Join(parts[:3], "/")
		sub := strings.Join(parts[3:], "/")
		if isMajorVersionSegment(sub) {
			sub = ""
		}
		if sub != "" {
			rel = path.Join(sub, rel)
		}
		return fmt.Sprintf("https://%s/-/blob/%s/%s", repo, ref, rel)

	case "bitbucket.org":
		if len(parts) < 3 {
			return ""
		}
		repo := strings.Join(parts[:3], "/")
		sub := strings.Join(parts[3:], "/")
		if isMajorVersionSegment(sub) {
			sub = ""
		}
		if sub != "" {
			rel = path.Join(sub, rel)
		}
		return fmt.Sprintf("https://%s/src/%s/%s", repo, ref, rel)

	case "codeberg.org":
		if len(parts) < 3 {
			return ""
		}
		repo := strings.Join(parts[:3], "/")
		sub := strings.Join(parts[3:], "/")
		if isMajorVersionSegment(sub) {
			sub = ""
		}
		if sub != "" {
			rel = path.Join(sub, rel)
		}
		if version == "" {
			return fmt.Sprintf("https://%s/src/branch/HEAD/%s", repo, rel)
		}
		return fmt.Sprintf("https://%s/src/tag/%s/%s", repo, ref, rel)

	case "golang.org":
		if len(parts) < 3 || parts[1] != "x" {
			return ""
		}
		repo := parts[2]
		sub := strings.Join(parts[3:], "/")
		if sub != "" {
			rel = path.Join(sub, rel)
		}
		if version == "" {
			ref = "HEAD"
		}
		return fmt.Sprintf("https://cs.opensource.google/go/x/%s/+/%s:%s", repo, ref, rel)

	case "gopkg.in":
		return gopkgInFileURL(parts[1:], ref, rel)
	}

	return ""
}

func gopkgInFileURL(rest []string, ref, rel string) string {
	switch len(rest) {
	case 1:
		name, _, ok := strings.Cut(rest[0], ".v")
		if !ok || name == "" {
			return ""
		}
		return fmt.Sprintf("https://github.com/go-%s/%s/blob/%s/%s", name, name, ref, rel)
	case 2:
		name, _, ok := strings.Cut(rest[1], ".v")
		if !ok || name == "" {
			return ""
		}
		return fmt.Sprintf("https://github.com/%s/%s/blob/%s/%s", rest[0], name, ref, rel)
	default:
		return ""
	}
}

func refForVersion(version string) string {
	if version == "" {
		return "HEAD"
	}
	return version
}

func pseudoVersionHash(version string) string {
	if !module.IsPseudoVersion(version) {
		return ""
	}
	rev, err := module.PseudoVersionRev(version)
	if err != nil {
		return ""
	}
	return rev
}

var majorVersionRe = regexp.MustCompile(`^v[2-9]\d*$`)

func isMajorVersionSegment(s string) bool {
	return majorVersionRe.MatchString(s)
}

func trimHTTPScheme(u string) string {
	u = strings.TrimPrefix(u, "https://")
	u = strings.TrimPrefix(u, "http://")
	return u
}

var goImportMetaRe = regexp.MustCompile(`(?is)<meta[^>]*name=["']?go-import["']?[^>]*content=["']([^"']+)["']`)
var goImportContentRe = regexp.MustCompile(`(?is)<meta[^>]*content=["']([^"']+)["'][^>]*name=["']?go-import["']?`)

func fetchGoImport(ctx context.Context, client *http.Client, modPath string) (prefix, repoURL string, err error) {
	u := fmt.Sprintf("https://%s?go-get=1", modPath)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return "", "", err
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", "", err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return "", "", fmt.Errorf("unexpected status %d fetching %s", resp.StatusCode, u)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", "", err
	}

	for _, re := range []*regexp.Regexp{goImportMetaRe, goImportContentRe} {
		for _, m := range re.FindAllSubmatch(body, -1) {
			fields := strings.Fields(string(m[1]))
			if len(fields) == 3 {
				return fields[0], fields[2], nil
			}
		}
	}
	return "", "", fmt.Errorf("no go-import meta tag found at %s", u)
}
