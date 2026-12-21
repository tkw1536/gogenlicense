// Package gogenlicense implements the gogenlicense command.
// See go.tkw01536.de/gogenlicense/v2.
//
//spellchecker:words gogenlicense
package gogenlicense

//spellchecker:words context embed http path slices sort time gogenlicense internal licenses source
import (
	"context"
	_ "embed"
	"fmt"
	"log"
	"net/http"
	"path"
	"slices"
	"sort"
	"time"

	"go.tkw01536.de/gogenlicense/v2/internal/licenses"
	"go.tkw01536.de/gogenlicense/v2/internal/source"
)

// library wraps a discovered licenses.Library with formatted display metadata.
type library struct {
	licenses.Library

	Title string // like path, but with "Module" prefix

	LicenseName string
	LibraryURL  string
	NoticeURL   string
}

//go:embed resources/stdlib-license.txt
var goStdLibLicense string

// goStandardLibrary is the Go Standard Library
var goStandardLibrary = library{
	Library: licenses.Library{
		Path:        "",
		LicenseText: goStdLibLicense,
	},
	Title:       "Go Standard Library",
	LicenseName: "BSD-3-Clause",
	LibraryURL:  "https://golang.org/LICENSE",
}

// find finds licenses according to options
func find(ctx context.Context, options Options) ([]library, error) {
	paths := make([]string, len(options.ModulePaths))
	for idx, modPath := range options.ModulePaths {
		paths[idx] = path.Join(modPath, "...")
	}

	libs, err := licenses.Discover(ctx, paths, options.IncludeTests)
	if err != nil {
		return nil, fmt.Errorf("unable to find libraries: %w", err)
	}

	libraries := make([]library, 0, len(libs))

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

		var licenseName string
		switch {
		case lib.LicenseFile == "":
			if options.SkipNoLicense {
				continue
			}
			return nil, fmt.Errorf("no license file found for %q", name)
		case len(lib.Licenses) == 1:
			licenseName = lib.Licenses[0].Name
		case len(lib.Licenses) > 1:
			if options.UseFirstLicense {
				log.Printf("warning: multiple licenses detected for %q, using %q", name, lib.Licenses[0].Name)
				licenseName = lib.Licenses[0].Name
			} else {
				log.Printf("warning: multiple licenses detected for %q, including license text without name", name)
			}
		case options.RequireKnownLicense:
			return nil, fmt.Errorf("license classifier returned no licenses for %q", name)
		default:
			log.Printf("warning: unknown license for %q, including license text without name", name)
		}

		url, err := source.FileURL(ctx, cl, lib.Path, lib.Version, lib.Dir, lib.LicenseFile)
		if err != nil {
			log.Printf("warning: unable to determine license URL for %q: %v", name, err)
		}

		libEntry := library{
			Library:     lib,
			Title:       fmt.Sprintf("Module %s", name),
			LicenseName: licenseName,
			LibraryURL:  url,
		}

		if options.SkipNotices {
			libEntry.NoticeFile = ""
			libEntry.NoticeText = ""
		} else if lib.NoticeFile != "" {
			noticeURL, urlErr := source.FileURL(ctx, cl, lib.Path, lib.Version, lib.Dir, lib.NoticeFile)
			if urlErr != nil {
				log.Printf("warning: unable to determine notice URL for %q: %v", name, urlErr)
			}
			libEntry.NoticeURL = noticeURL
		}

		libraries = append(libraries, libEntry)
	}

	// sort libraries
	sort.Slice(libraries, func(i, j int) bool {
		return libraries[i].Path > libraries[j].Path
	})

	return append([]library{goStandardLibrary}, libraries...), nil
}
