// Package source fetches and parses go-import and go-source HTML meta tags
// for Go vanity import paths.
//
//spellchecker:words source
package source

//spellchecker:words context encoding errors http path strings
import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path"
	"strings"
)

const maxBodyBytes = 1 << 20

// ImportMeta represents a parsed go-import meta tag:
//
//	<meta name="go-import" content="prefix vcs repo-url">
type ImportMeta struct {
	Prefix  string
	VCS     string
	RepoURL string
}

// SourceMeta represents a parsed go-source meta tag:
//
//	<meta name="go-source" content="prefix home dir-template file-template">
type SourceMeta struct {
	Prefix       string
	Home         string
	DirTemplate  string
	FileTemplate string
}

// FileURL expands FileTemplate for a repository-relative slash-separated file path.
// It returns "" if FileTemplate is empty or the placeholder "_".
func (s SourceMeta) FileURL(rel string) string {
	tmpl := s.FileTemplate
	if tmpl == "" || tmpl == "_" {
		return ""
	}

	// Strip URL fragments containing {line} (such as "#L{line}") since we link to the file itself.
	if i := strings.IndexByte(tmpl, '#'); i != -1 && strings.Contains(tmpl[i:], "{line}") {
		tmpl = tmpl[:i]
	}

	rel = strings.TrimPrefix(path.Clean("/"+rel), "/")
	dir := path.Dir(rel)
	if dir == "." {
		dir = ""
	}
	file := path.Base(rel)

	slashDir := ""
	dirSlash := ""
	if dir != "" {
		slashDir = "/" + dir
		dirSlash = dir + "/"
	}

	r := strings.NewReplacer(
		"{/dir}", slashDir,
		"{dir/}", dirSlash,
		"{dir}", dir,
		"{file}", file,
		"{line}", "",
	)
	return r.Replace(tmpl)
}

// Meta holds the go-import and go-source meta tags parsed for a module path.
type Meta struct {
	Import *ImportMeta
	Source *SourceMeta
}

// FetchMeta fetches https://<modPath>?go-get=1 using client and parses its
// go-import and go-source meta tags.
func FetchMeta(ctx context.Context, client *http.Client, modPath string) (Meta, error) {
	if client == nil {
		client = http.DefaultClient
	}
	u := fmt.Sprintf("https://%s?go-get=1", modPath)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return Meta{}, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return Meta{}, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return Meta{}, fmt.Errorf("unexpected status %d fetching %s", resp.StatusCode, u)
	}

	meta, err := ParseMeta(io.LimitReader(resp.Body, maxBodyBytes), modPath)
	if err != nil {
		return Meta{}, fmt.Errorf("parsing meta tags at %s: %w", u, err)
	}
	if meta.Import == nil && meta.Source == nil {
		return Meta{}, fmt.Errorf("no go-import or go-source meta tag found at %s", u)
	}
	return meta, nil
}

// ParseMeta streams an HTML document using encoding/xml in lenient mode
// (matching cmd/go and pkg.go.dev) and extracts the first matching go-import
// and go-source meta tags before </head> or <body>.
//
// If modPath is non-empty, only tags whose prefix matches modPath (equal or
// path-segment prefix) are returned.
func ParseMeta(r io.Reader, modPath string) (Meta, error) {
	d := xml.NewDecoder(r)
	d.Strict = false
	d.AutoClose = xml.HTMLAutoClose
	d.Entity = xml.HTMLEntity

	var meta Meta
	for {
		tok, err := d.RawToken()
		if err != nil {
			if errors.Is(err, io.EOF) || meta.Import != nil || meta.Source != nil {
				return meta, nil
			}
			return Meta{}, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if strings.EqualFold(t.Name.Local, "body") {
				return meta, nil
			}
			if !strings.EqualFold(t.Name.Local, "meta") {
				continue
			}
			name := attrValue(t.Attr, "name")
			if name != "go-import" && name != "go-source" {
				continue
			}
			fields := strings.Fields(attrValue(t.Attr, "content"))
			switch name {
			case "go-import":
				if meta.Import == nil && len(fields) == 3 && matchesPrefix(modPath, fields[0]) {
					meta.Import = &ImportMeta{
						Prefix:  fields[0],
						VCS:     fields[1],
						RepoURL: fields[2],
					}
				}
			case "go-source":
				if meta.Source == nil && len(fields) == 4 && matchesPrefix(modPath, fields[0]) {
					meta.Source = &SourceMeta{
						Prefix:       fields[0],
						Home:         fields[1],
						DirTemplate:  fields[2],
						FileTemplate: fields[3],
					}
				}
			}
			if meta.Import != nil && meta.Source != nil {
				return meta, nil
			}
		case xml.EndElement:
			if strings.EqualFold(t.Name.Local, "head") {
				return meta, nil
			}
		}
	}
}

func matchesPrefix(modPath, prefix string) bool {
	if modPath == "" {
		return true
	}
	return modPath == prefix || strings.HasPrefix(modPath, prefix+"/")
}

func attrValue(attrs []xml.Attr, name string) string {
	for _, a := range attrs {
		if strings.EqualFold(a.Name.Local, name) {
			return a.Value
		}
	}
	return ""
}
