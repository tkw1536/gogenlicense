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
	"path"
	"slices"
	"sort"
	"strings"
	"time"

	"go.tkw01536.de/gogenlicense/internal/licenses"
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

// find finds licenses according to options
func find(ctx context.Context, options Options) ([]Library, error) {
	paths := make([]string, len(options.ModulePaths))
	for idx, modPath := range options.ModulePaths {
		paths[idx] = path.Join(modPath, "...")
	}

	libs, err := licenses.Discover(ctx, paths, options.IncludeTests)
	if err != nil {
		return nil, fmt.Errorf("unable to find libraries: %w", err)
	}

	libraries := make([]Library, 0, len(libs))

	cl := &http.Client{
		Timeout: time.Minute,
	}

	for _, lib := range libs {
		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("context cancelled: %w", err)
		}

		name := lib.Path

		// do not include the 'root' paths inside the output
		if !options.IncludeRoots && slices.Contains(options.ModulePaths, name) {
			continue
		}

		matches := lib.Licenses
		if len(matches) == 0 {
			if options.SkipNoLicense {
				continue
			}
			return nil, fmt.Errorf("license classifier returned no licenses for %q", name)
		}
		if len(matches) > 1 {
			log.Printf("warning: multiple licenses detected for %q, using %q", name, matches[0].Name)
		}

		url, err := licenses.FileURL(ctx, cl, lib, lib.LicenseFile)
		if err != nil {
			log.Printf("warning: unable to determine license URL for %q: %v", name, err)
		}

		library := Library{
			Path:  name,
			Title: fmt.Sprintf("Module %s", name),

			LicenseName: matches[0].Name,
			LibraryURL:  url,
			LicenseText: normalizeNewlines(lib.LicenseText),
		}

		if !options.SkipNotices && lib.NoticeFile != "" {
			library.NoticeText = normalizeNewlines(lib.NoticeText)
			noticeURL, urlErr := licenses.FileURL(ctx, cl, lib, lib.NoticeFile)
			if urlErr != nil {
				log.Printf("warning: unable to determine notice URL for %q: %v", name, urlErr)
			}
			library.NoticeURL = noticeURL
		}

		libraries = append(libraries, library)
	}

	// sort libraries
	sort.Slice(libraries, func(i, j int) bool {
		return libraries[i].Path > libraries[j].Path
	})

	return append([]Library{goStandardLibrary}, libraries...), nil
}

var newlineReplacer = strings.NewReplacer("\r\n", "\n", "\r", "\n")

// normalizeNewlines converts CRLF and bare CR line endings to LF.
func normalizeNewlines(s string) string {
	return newlineReplacer.Replace(s)
}
