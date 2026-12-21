// Package licenses discovers Go module dependencies, locates their license and
// notice files, and classifies licenses using github.com/google/licenseclassifier/v2.
//
//spellchecker:words licenses
package licenses

//spellchecker:words context path filepath slices sort strings github google licenseclassifier classifier assets golang tools packages
import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	classifier "github.com/google/licenseclassifier/v2"
	"github.com/google/licenseclassifier/v2/assets"
	"golang.org/x/tools/go/packages"
)

// Match holds a detected license name and confidence score.
type Match struct {
	Name       string
	Confidence float64
}

// Library represents a discovered Go module and its license/notice metadata.
type Library struct {
	Path        string
	Version     string
	Dir         string
	LicenseFile string
	LicenseText string
	Licenses    []Match
	NoticeFile  string
	NoticeText  string
}

// Discover loads the Go packages matching patterns, walks all reachable module
// dependencies, and returns their discovered license and notice information.
func Discover(ctx context.Context, patterns []string, includeTests bool) ([]Library, error) {
	cl, err := assets.DefaultClassifier()
	if err != nil {
		return nil, fmt.Errorf("unable to create license classifier: %w", err)
	}

	cfg := &packages.Config{
		Context: ctx,
		Mode:    packages.NeedName | packages.NeedFiles | packages.NeedImports | packages.NeedDeps | packages.NeedModule,
		Tests:   includeTests,
	}

	pkgs, err := packages.Load(cfg, patterns...)
	if err != nil {
		return nil, fmt.Errorf("unable to load packages: %w", err)
	}

	var loadErrs []string
	packages.Visit(pkgs, nil, func(pkg *packages.Package) {
		for _, e := range pkg.Errors {
			loadErrs = append(loadErrs, fmt.Sprintf("%s: %s", pkg.PkgPath, e))
		}
	})
	if len(loadErrs) > 0 {
		return nil, fmt.Errorf("errors loading packages:\n%s", strings.Join(loadErrs, "\n"))
	}

	modules := make(map[string]*packages.Module)
	packages.Visit(pkgs, func(pkg *packages.Package) bool {
		if pkg.Module == nil {
			// Standard library packages do not belong to a module.
			return false
		}
		return true
	}, func(pkg *packages.Package) {
		mod := pkg.Module
		if mod == nil {
			return
		}
		if _, exists := modules[mod.Path]; !exists {
			modules[mod.Path] = mod
		}
	})

	libs := make([]Library, 0, len(modules))
	for _, mod := range modules {
		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("context cancelled: %w", err)
		}

		dir := moduleDir(mod)
		if dir == "" {
			continue
		}

		lib := Library{
			Path:    mod.Path,
			Version: mod.Version,
			Dir:     dir,
		}

		if licFile := findLicenseFile(dir); licFile != "" {
			data, err := os.ReadFile(licFile)
			if err != nil {
				return nil, fmt.Errorf("unable to read license file %q: %w", licFile, err)
			}
			lib.LicenseFile = licFile
			lib.LicenseText = string(data)
			lib.Licenses = classify(cl, data)
		}

		if noticeFile := findNoticeFile(dir); noticeFile != "" && noticeFile != lib.LicenseFile {
			data, err := os.ReadFile(noticeFile)
			if err == nil {
				lib.NoticeFile = noticeFile
				lib.NoticeText = string(data)
			}
		}

		libs = append(libs, lib)
	}

	return libs, nil
}

func moduleDir(mod *packages.Module) string {
	if mod.Replace != nil && mod.Replace.Dir != "" {
		return mod.Replace.Dir
	}
	return mod.Dir
}

func classify(cl *classifier.Classifier, content []byte) []Match {
	results := cl.Match(content)
	if len(results.Matches) == 0 {
		return nil
	}

	matches := make([]Match, 0, len(results.Matches))
	for _, m := range results.Matches {
		if m.MatchType != "License" {
			continue
		}
		matches = append(matches, Match{
			Name:       m.Name,
			Confidence: m.Confidence,
		})
	}
	sort.Slice(matches, func(i, j int) bool {
		if matches[i].Confidence != matches[j].Confidence {
			return matches[i].Confidence > matches[j].Confidence
		}
		return matches[i].Name < matches[j].Name
	})
	return matches
}

var licenseBaseNames = []string{
	"license",
	"licence",
	"copying",
	"unlicense",
}

var licenseExtensions = []string{"", ".txt", ".md", ".rst"}

func findLicenseFile(dir string) string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}

	// First pass: exact base name with common extensions, in priority order.
	for _, base := range licenseBaseNames {
		for _, ext := range licenseExtensions {
			want := base + ext
			for _, entry := range entries {
				if entry.IsDir() || strings.EqualFold(filepath.Ext(entry.Name()), ".go") {
					continue
				}
				if strings.EqualFold(entry.Name(), want) {
					return filepath.Join(dir, entry.Name())
				}
			}
		}
	}

	// Second pass: prefixed names such as LICENSE-MIT, LICENSE.apache, COPYING.LESSER.
	var fallback []string
	for _, entry := range entries {
		if entry.IsDir() || strings.EqualFold(filepath.Ext(entry.Name()), ".go") {
			continue
		}
		lower := strings.ToLower(entry.Name())
		for _, base := range licenseBaseNames {
			if strings.HasPrefix(lower, base+"-") || strings.HasPrefix(lower, base+"_") || strings.HasPrefix(lower, base+".") {
				fallback = append(fallback, filepath.Join(dir, entry.Name()))
				break
			}
		}
	}
	if len(fallback) > 0 {
		slices.Sort(fallback)
		return fallback[0]
	}

	return ""
}

// findNoticeFile looks for a NOTICE, NOTICE.txt, or NOTICE.md file (case-insensitive) in dir.
func findNoticeFile(dir string) string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	for _, preferred := range []string{"notice", "notice.txt", "notice.md"} {
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			if strings.EqualFold(entry.Name(), preferred) {
				return filepath.Join(dir, entry.Name())
			}
		}
	}
	return ""
}
