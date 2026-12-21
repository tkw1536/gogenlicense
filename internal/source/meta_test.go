//spellchecker:words source
package source_test

//spellchecker:words http strings testing gogenlicense internal source
import (
	"io"
	"net/http"
	"strings"
	"testing"

	"go.tkw01536.de/gogenlicense/v2/internal/source"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestParseMeta(t *testing.T) {
	tests := []struct {
		name       string
		modPath    string
		html       string
		wantImport *source.ImportMeta
		wantSource *source.SourceMeta
	}{
		{
			name:    "both tags",
			modPath: "vanity.invalid/custom",
			html: `<!DOCTYPE html><html><head>
				<meta name=go-import content="vanity.invalid/custom git https://git.vanity.invalid/org/custom.git">
				<meta name="go-source" content="vanity.invalid/custom https://git.vanity.invalid/org/custom https://git.vanity.invalid/org/custom/tree/main{/dir} https://git.vanity.invalid/org/custom/blob/main{/dir}/{file}#L{line}">
			</head></html>`,
			wantImport: &source.ImportMeta{
				Prefix:  "vanity.invalid/custom",
				VCS:     "git",
				RepoURL: "https://git.vanity.invalid/org/custom.git",
			},
			wantSource: &source.SourceMeta{
				Prefix:       "vanity.invalid/custom",
				Home:         "https://git.vanity.invalid/org/custom",
				DirTemplate:  "https://git.vanity.invalid/org/custom/tree/main{/dir}",
				FileTemplate: "https://git.vanity.invalid/org/custom/blob/main{/dir}/{file}#L{line}",
			},
		},
		{
			name:    "content before name and uppercase tags",
			modPath: "vanity.invalid/custom/sub",
			html: `<!DOCTYPE html><HTML><HEAD>
				<META CONTENT="vanity.invalid/custom git https://git.vanity.invalid/org/custom" NAME="go-import">
				<META CONTENT="vanity.invalid/custom _ _ https://git.invalid/custom/blob/main{/dir}/{file}#L{line}" NAME="go-source">
			</HEAD></HTML>`,
			wantImport: &source.ImportMeta{
				Prefix:  "vanity.invalid/custom",
				VCS:     "git",
				RepoURL: "https://git.vanity.invalid/org/custom",
			},
			wantSource: &source.SourceMeta{
				Prefix:       "vanity.invalid/custom",
				Home:         "_",
				DirTemplate:  "_",
				FileTemplate: "https://git.invalid/custom/blob/main{/dir}/{file}#L{line}",
			},
		},
		{
			name:    "skips non-matching prefix",
			modPath: "vanity.invalid/custom",
			html: `<!DOCTYPE html><html><head>
				<meta name="go-import" content="vanity.invalid/cust git https://git.vanity.invalid/org/wrong.git">
				<meta name="go-import" content="vanity.invalid/custom git https://git.vanity.invalid/org/right.git">
			</head></html>`,
			wantImport: &source.ImportMeta{
				Prefix:  "vanity.invalid/custom",
				VCS:     "git",
				RepoURL: "https://git.vanity.invalid/org/right.git",
			},
		},
		{
			name:    "self-closing with entities and other meta tags first",
			modPath: "vanity.invalid/custom",
			html: `<!DOCTYPE html><html><head>
				<meta charset="utf-8">
				<meta name="description" content="example &amp; more"/>
				<meta name="go-import" content="vanity.invalid/custom git https://git.vanity.invalid/org/custom.git" />
			</head></html>`,
			wantImport: &source.ImportMeta{
				Prefix:  "vanity.invalid/custom",
				VCS:     "git",
				RepoURL: "https://git.vanity.invalid/org/custom.git",
			},
		},
		{
			name:    "ignores tags after head",
			modPath: "vanity.invalid/custom",
			html: `<!DOCTYPE html><html><head><title>none</title></head><body>
				<meta name="go-import" content="vanity.invalid/custom git https://git.vanity.invalid/org/custom.git">
				<meta name="go-source" content="vanity.invalid/custom _ _ https://git.invalid/blob/main{/dir}/{file}">
			</body></html>`,
		},
		{
			name:    "ignores tags inside body without closing head",
			modPath: "vanity.invalid/custom",
			html: `<!DOCTYPE html><html><head><body>
				<meta name="go-import" content="vanity.invalid/custom git https://git.vanity.invalid/org/custom.git">
			</body></html>`,
		},
		{
			name:    "returns parsed meta if later HTML causes xml error without closing head",
			modPath: "vanity.invalid/custom",
			html: `<!doctype html><html lang=en><meta name=go-import content="vanity.invalid/custom git https://git.vanity.invalid/org/custom"><meta name=go-source content="vanity.invalid/custom _ _ https://git.vanity.invalid/org/custom/blob/main{/dir}/{file}#L{line}">
<p>Visit <a href=https://git.vanity.invalid/org/custom>home</a>`,
			wantImport: &source.ImportMeta{
				Prefix:  "vanity.invalid/custom",
				VCS:     "git",
				RepoURL: "https://git.vanity.invalid/org/custom",
			},
			wantSource: &source.SourceMeta{
				Prefix:       "vanity.invalid/custom",
				Home:         "_",
				DirTemplate:  "_",
				FileTemplate: "https://git.vanity.invalid/org/custom/blob/main{/dir}/{file}#L{line}",
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := source.ParseMeta(strings.NewReader(tc.html), tc.modPath)
			if err != nil {
				t.Fatalf("ParseMeta() unexpected error: %v", err)
			}
			if (got.Import == nil) != (tc.wantImport == nil) {
				t.Fatalf("Import = %+v, want %+v", got.Import, tc.wantImport)
			}
			if got.Import != nil && *got.Import != *tc.wantImport {
				t.Errorf("Import = %+v, want %+v", *got.Import, *tc.wantImport)
			}
			if (got.Source == nil) != (tc.wantSource == nil) {
				t.Fatalf("Source = %+v, want %+v", got.Source, tc.wantSource)
			}
			if got.Source != nil && *got.Source != *tc.wantSource {
				t.Errorf("Source = %+v, want %+v", *got.Source, *tc.wantSource)
			}
		})
	}
}

func TestSourceMetaFileURL(t *testing.T) {
	tests := []struct {
		name string
		tmpl string
		rel  string
		want string
	}{
		{
			name: "root file strips slash-dir and line fragment",
			tmpl: "https://git.invalid/org/repo/blob/main{/dir}/{file}#L{line}",
			rel:  "LICENSE",
			want: "https://git.invalid/org/repo/blob/main/LICENSE",
		},
		{
			name: "nested file expands slash-dir",
			tmpl: "https://git.invalid/org/repo/blob/main{/dir}/{file}#L{line}",
			rel:  "pkg/sub/LICENSE",
			want: "https://git.invalid/org/repo/blob/main/pkg/sub/LICENSE",
		},
		{
			name: "dir placeholder without leading slash",
			tmpl: "https://git.invalid/org/repo/raw?dir={dir}&file={file}",
			rel:  "pkg/LICENSE",
			want: "https://git.invalid/org/repo/raw?dir=pkg&file=LICENSE",
		},
		{
			name: "underscore placeholder returns empty",
			tmpl: "_",
			rel:  "LICENSE",
			want: "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := source.SourceMeta{FileTemplate: tc.tmpl}
			if got := s.FileURL(tc.rel); got != tc.want {
				t.Errorf("FileURL(%q) = %q, want %q", tc.rel, got, tc.want)
			}
		})
	}
}

func TestFetchMeta(t *testing.T) {
	var gotURL string
	client := &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			gotURL = req.URL.String()
			body := `<!DOCTYPE html><html><head>
				<meta name="go-source" content="vanity.invalid/custom _ _ https://git.invalid/custom/blob/main{/dir}/{file}#L{line}">
			</head></html>`
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     make(http.Header),
				Body:       io.NopCloser(strings.NewReader(body)),
				Request:    req,
			}, nil
		}),
	}

	meta, err := source.FetchMeta(t.Context(), client, "vanity.invalid/custom")
	if err != nil {
		t.Fatalf("FetchMeta() unexpected error: %v", err)
	}
	if gotURL != "https://vanity.invalid/custom?go-get=1" {
		t.Errorf("fetched URL = %q, want %q", gotURL, "https://vanity.invalid/custom?go-get=1")
	}
	if meta.Import != nil {
		t.Errorf("Import = %+v, want nil", meta.Import)
	}
	if meta.Source == nil {
		t.Fatal("expected non-nil Source")
	}
}
