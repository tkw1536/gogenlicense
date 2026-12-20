package licenses_test

import (
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"go.tkw01536.de/gogenlicense/v2/internal/licenses"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestFileURLStaticHosts(t *testing.T) {
	dir := t.TempDir()
	lic := filepath.Join(dir, "LICENSE")

	tests := []struct {
		name string
		lib  licenses.Library
		want string
	}{
		{
			name: "github tagged",
			lib:  licenses.Library{Path: "github.com/org/repo", Version: "v1.2.3", Dir: dir},
			want: "https://github.com/org/repo/blob/v1.2.3/LICENSE",
		},
		{
			name: "github major version suffix",
			lib:  licenses.Library{Path: "github.com/org/repo/v2", Version: "v2.0.1", Dir: dir},
			want: "https://github.com/org/repo/blob/v2.0.1/LICENSE",
		},
		{
			name: "github pseudo-version",
			lib:  licenses.Library{Path: "github.com/org/repo", Version: "v0.0.0-20241129210726-2c02b8208cf8", Dir: dir},
			want: "https://github.com/org/repo/blob/2c02b8208cf8/LICENSE",
		},
		{
			name: "github empty version uses HEAD",
			lib:  licenses.Library{Path: "github.com/org/repo", Version: "", Dir: dir},
			want: "https://github.com/org/repo/blob/HEAD/LICENSE",
		},
		{
			name: "gitlab",
			lib:  licenses.Library{Path: "gitlab.com/org/repo", Version: "v1.0.0", Dir: dir},
			want: "https://gitlab.com/org/repo/-/blob/v1.0.0/LICENSE",
		},
		{
			name: "codeberg",
			lib:  licenses.Library{Path: "codeberg.org/org/repo", Version: "v1.0.0", Dir: dir},
			want: "https://codeberg.org/org/repo/src/tag/v1.0.0/LICENSE",
		},
		{
			name: "golang.org/x",
			lib:  licenses.Library{Path: "golang.org/x/mod", Version: "v0.44.0", Dir: dir},
			want: "https://cs.opensource.google/go/x/mod/+/v0.44.0:LICENSE",
		},
		{
			name: "gopkg.in short",
			lib:  licenses.Library{Path: "gopkg.in/yaml.v3", Version: "v3.0.1", Dir: dir},
			want: "https://github.com/go-yaml/yaml/blob/v3.0.1/LICENSE",
		},
		{
			name: "gopkg.in user",
			lib:  licenses.Library{Path: "gopkg.in/user/pkg.v2", Version: "v2.1.0", Dir: dir},
			want: "https://github.com/user/pkg/blob/v2.1.0/LICENSE",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := licenses.FileURL(t.Context(), nil, tc.lib, lic)
			if err != nil {
				t.Fatalf("FileURL() unexpected error: %v", err)
			}
			if got != tc.want {
				t.Errorf("FileURL() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestFileURLVanityDomain(t *testing.T) {
	dir := t.TempDir()
	lic := filepath.Join(dir, "LICENSE")

	var called bool
	client := &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			called = true
			body := `<!DOCTYPE html><html><head>
				<meta name=go-import content="vanity.invalid/custom git https://github.com/org/custom.git">
			</head></html>`
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     make(http.Header),
				Body:       io.NopCloser(strings.NewReader(body)),
				Request:    req,
			}, nil
		}),
	}

	lib := licenses.Library{
		Path:    "vanity.invalid/custom",
		Version: "v1.2.3",
		Dir:     dir,
	}
	got, err := licenses.FileURL(t.Context(), client, lib, lic)
	if !called {
		t.Fatal("expected HTTP client to be called for vanity domain")
	}
	if err != nil {
		t.Fatalf("FileURL() unexpected error: %v", err)
	}
	want := "https://github.com/org/custom/blob/v1.2.3/LICENSE"
	if got != want {
		t.Errorf("FileURL() = %q, want %q", got, want)
	}
}
