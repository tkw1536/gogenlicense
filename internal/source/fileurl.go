//spellchecker:words source
package source

//spellchecker:words context http path filepath strings
import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"path"
	"path/filepath"
	"strings"
)

// FileURL resolves a browsable source URL for filePath inside the module at
// modDir (with import path modPath and version).
//
// Matching pkg.go.dev's internal/source, it checks the known-host table first
// to avoid unnecessary network requests and guarantee versioned links. For
// vanity domains it fetches go-import and go-source meta tags using client.
func FileURL(ctx context.Context, client *http.Client, modPath, version, modDir, filePath string) (string, error) {
	if modDir == "" {
		return "", fmt.Errorf("empty module dir for %q", modPath)
	}
	rel, err := filepath.Rel(modDir, filePath)
	if err != nil {
		return "", err
	}
	rel = filepath.ToSlash(rel)
	version = strings.TrimSuffix(version, "+incompatible")

	if src := providerSourceMeta(modPath, version); src != nil {
		fileRel := joinSubDir(modPath, src.Prefix, rel, true)
		if u := src.FileURL(fileRel); u != "" {
			return u, nil
		}
	}

	meta, err := FetchMeta(ctx, client, modPath)
	if err != nil {
		return "", err
	}

	if meta.Import != nil {
		if repoPath := parseRepoPath(meta.Import.RepoURL); repoPath != "" {
			if src := providerSourceMeta(repoPath, version); src != nil {
				importRel := joinSubDir(modPath, meta.Import.Prefix, rel, true)
				if u := src.FileURL(importRel); u != "" {
					return u, nil
				}
			}
		}
	}

	if meta.Source != nil {
		sourceRel := joinSubDir(modPath, meta.Source.Prefix, rel, false)
		if u := meta.Source.FileURL(sourceRel); u != "" {
			return u, nil
		}
	}

	if meta.Import != nil {
		return "", fmt.Errorf("unsupported repository host %q for %q", meta.Import.RepoURL, modPath)
	}
	return "", fmt.Errorf("no supported repository URL or go-source template for %q", modPath)
}

func joinSubDir(modPath, prefix, rel string, stripMajor bool) string {
	subDir := strings.TrimPrefix(strings.TrimPrefix(modPath, prefix), "/")
	if stripMajor {
		subDir = stripMajorVersion(subDir)
	}
	if subDir == "" {
		return rel
	}
	return path.Join(subDir, rel)
}

func parseRepoPath(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return ""
	}
	p := strings.TrimSuffix(strings.TrimSuffix(u.Path, "/"), ".git")
	return u.Host + p
}
