// Package gogenlicense implements the gogenlicense command.
// See go.tkw01536.de/gogenlicense/cmd/gogenlicense.
package gogenlicense

// spellchecker: words stdlib libraryurl findgit gogenlicense

import (
	"context"
	_ "embed"
	"fmt"
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/google/go-licenses/v2/licenses"
	"go.tkw01536.de/gogenlicense/internal/fileurl"
)

// Library is an internal representation of a library
type Library struct {
	Path  string
	Title string // like path, but with "Module" prefix

	LicenseName string
	LicenseText string
	LibraryURL  string

	NoticeText string
	NoticeURL  string
}

//go:embed resources/stdlib-license.txt
var goStdLibLicense string

// goStandardLibrary is the Go Standard Library
var goStandardLibrary = Library{
	Path:        "",
	Title:       "Go Standard Library",
	LicenseName: "BSD-3-Clause",
	LicenseText: goStdLibLicense,
	LibraryURL:  "https://golang.org/LICENSE",
}

// Some of the code below has been adapted from the 'save' and 'csv' commands of the github.com/google/go-licenses/licenses package.
// It implements the same functionality as the original commands, however it does not output to the command line
// but into a string that is further processed.
//
// For a copy of the license, see legal/notices.go.

// find finds licenses according to options
func find(ctx context.Context, options Options) ([]Library, error) {

	classifier, err := licenses.NewClassifier()
	if err != nil {
		return nil, fmt.Errorf("unable to create classifier: %w", err)
	}

	paths := make([]string, len(options.ModulePaths))
	for idx, modPath := range options.ModulePaths {
		paths[idx] = path.Join(modPath, "...")
	}

	libs, err := licenses.Libraries(ctx, classifier, options.IncludeTests, nil, paths...)
	if err != nil {
		return nil, fmt.Errorf("unable to find libraries: %w", err)
	}

	libraries := make([]Library, 0, len(libs))

	cl := &http.Client{
		Timeout: time.Minute,
	}

	for _, lib := range libs {
		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("context cancelled: %v", err)
		}

		name := lib.Name()

		// do not include the 'root' paths inside the output
		if !options.IncludeRoots && slices.Contains(options.ModulePaths, name) {
			continue
		}

		// do not include anything where the license file is a .go file.
		// That's a potential bug in "github.com/google/go-licenses/licenses".
		if strings.EqualFold(filepath.Ext(lib.LicenseFile), ".go") {
			continue
		}

		licenses := lib.Licenses
		if len(licenses) == 0 {
			if options.SkipNoLicense {
				continue
			}
			return nil, fmt.Errorf("license classifier returned no licenses for %q", name)
		}
		if len(licenses) > 1 {
			log.Printf("warning: multiple licenses detected for %q, using %q", name, licenses[0].Name)
		}

		licenseText, err := os.ReadFile(lib.LicenseFile)
		if err != nil {
			return nil, fmt.Errorf("unable to read license file %q: %w", lib.LicenseFile, err)
		}

		url, err := fileurl.FileURL(lib, ctx, cl, lib.LicenseFile)
		if err != nil {
			log.Printf("warning: unable to determine license URL for %q: %v", name, err)
		}

		library := Library{
			Path:  name,
			Title: fmt.Sprintf("Module %s", name),

			LicenseName: licenses[0].Name,
			LibraryURL:  url,
			LicenseText: normalizeNewlines(string(licenseText)),
		}

		if !options.SkipNotices {
			if noticeFile := findNoticeFile(filepath.Dir(lib.LicenseFile)); noticeFile != "" && noticeFile != lib.LicenseFile {
				noticeText, err := os.ReadFile(noticeFile)
				if err == nil {
					library.NoticeText = normalizeNewlines(string(noticeText))
					noticeURL, urlErr := fileurl.FileURL(lib, ctx, cl, noticeFile)
					if urlErr != nil {
						log.Printf("warning: unable to determine notice URL for %q: %v", name, urlErr)
					}
					library.NoticeURL = noticeURL
				}
			}
		}

		libraries = append(libraries, library)
	}

	// sort libraries
	sort.Slice(libraries, func(i, j int) bool {
		return libraries[i].Path > libraries[j].Path
	})

	return append([]Library{goStandardLibrary}, libraries...), nil
}

func normalizeNewlines(s string) string {
	return strings.ReplaceAll(s, "\r\n", "\n")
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
