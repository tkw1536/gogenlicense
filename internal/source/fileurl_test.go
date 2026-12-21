//spellchecker:words source
package source_test

//spellchecker:words http path filepath strings testing gogenlicense internal source
import (
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"go.tkw01536.de/gogenlicense/v2/internal/source"
)

func htmlClient(body string) *http.Client {
	return &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     make(http.Header),
				Body:       io.NopCloser(strings.NewReader(body)),
				Request:    req,
			}, nil
		}),
	}
}

func TestFileURLStaticHosts(t *testing.T) {
	dir := t.TempDir()
	lic := filepath.Join(dir, "LICENSE")

	tests := []struct {
		name    string
		modPath string
		version string
		want    string
	}{
		{
			name:    "github tagged",
			modPath: "github.com/org/repo",
			version: "v1.2.3",
			want:    "https://github.com/org/repo/blob/v1.2.3/LICENSE",
		},
		{
			name:    "github major version suffix",
			modPath: "github.com/org/repo/v2",
			version: "v2.0.1",
			want:    "https://github.com/org/repo/blob/v2.0.1/LICENSE",
		},
		{
			name:    "github subpackage major version suffix",
			modPath: "github.com/org/repo/sub/v2",
			version: "v2.0.1",
			want:    "https://github.com/org/repo/blob/v2.0.1/sub/LICENSE",
		},
		{
			name:    "github pseudo-version",
			modPath: "github.com/org/repo",
			version: "v0.0.0-20241129210726-2c02b8208cf8",
			want:    "https://github.com/org/repo/blob/2c02b8208cf8/LICENSE",
		},
		{
			name:    "github empty version uses HEAD",
			modPath: "github.com/org/repo",
			version: "",
			want:    "https://github.com/org/repo/blob/HEAD/LICENSE",
		},
		{
			name:    "gitlab",
			modPath: "gitlab.com/org/repo",
			version: "v1.0.0",
			want:    "https://gitlab.com/org/repo/-/blob/v1.0.0/LICENSE",
		},
		{
			name:    "codeberg tagged",
			modPath: "codeberg.org/org/repo",
			version: "v1.0.0",
			want:    "https://codeberg.org/org/repo/src/tag/v1.0.0/LICENSE",
		},
		{
			name:    "codeberg pseudo-version uses commit path",
			modPath: "codeberg.org/org/repo",
			version: "v0.0.0-20241129210726-2c02b8208cf8",
			want:    "https://codeberg.org/org/repo/src/commit/2c02b8208cf8/LICENSE",
		},
		{
			name:    "codeberg empty version uses branch HEAD",
			modPath: "codeberg.org/org/repo",
			version: "",
			want:    "https://codeberg.org/org/repo/src/branch/HEAD/LICENSE",
		},
		{
			name:    "golang.org/x",
			modPath: "golang.org/x/mod",
			version: "v0.44.0",
			want:    "https://cs.opensource.google/go/x/mod/+/v0.44.0:LICENSE",
		},
		{
			name:    "gopkg.in short",
			modPath: "gopkg.in/yaml.v3",
			version: "v3.0.1",
			want:    "https://github.com/go-yaml/yaml/blob/v3.0.1/LICENSE",
		},
		{
			name:    "gopkg.in user",
			modPath: "gopkg.in/user/pkg.v2",
			version: "v2.1.0",
			want:    "https://github.com/user/pkg/blob/v2.1.0/LICENSE",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Pass nil client to prove static hosts never hit the network.
			got, err := source.FileURL(t.Context(), nil, tc.modPath, tc.version, dir, lic)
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

	tests := []struct {
		name    string
		modPath string
		version string
		body    string
		want    string
		wantErr bool
	}{
		{
			name:    "go-import resolves known host with version",
			modPath: "vanity.invalid/custom",
			version: "v1.2.3",
			body: `<!DOCTYPE html><html><head>
				<meta name=go-import content="vanity.invalid/custom git https://github.com/org/custom.git">
			</head></html>`,
			want: "https://github.com/org/custom/blob/v1.2.3/LICENSE",
		},
		{
			name:    "prefers versioned go-import over go-source for known hosts",
			modPath: "vanity.invalid/custom",
			version: "v1.2.3",
			body: `<!DOCTYPE html><html><head>
				<meta name="go-import" content="vanity.invalid/custom git https://github.com/org/custom.git">
				<meta name="go-source" content="vanity.invalid/custom _ _ https://git.vanity.invalid/org/custom/blob/main{/dir}/{file}#L{line}">
			</head></html>`,
			want: "https://github.com/org/custom/blob/v1.2.3/LICENSE",
		},
		{
			name:    "falls back to go-source for unsupported host",
			modPath: "vanity.invalid/custom/sub",
			version: "v1.2.3",
			body: `<!DOCTYPE html><html><head>
				<meta name="go-import" content="vanity.invalid/custom git https://git.vanity.invalid/org/custom.git">
				<meta name="go-source" content="vanity.invalid/custom _ _ https://git.vanity.invalid/org/custom/blob/main{/dir}/{file}#L{line}">
			</head></html>`,
			want: "https://git.vanity.invalid/org/custom/blob/main/sub/LICENSE",
		},
		{
			name:    "uses go-source when go-import is missing",
			modPath: "vanity.invalid/custom",
			version: "v1.2.3",
			body: `<!DOCTYPE html><html><head>
				<meta name="go-source" content="vanity.invalid/custom _ _ https://git.vanity.invalid/org/custom/blob/main{/dir}/{file}#L{line}">
			</head></html>`,
			want: "https://git.vanity.invalid/org/custom/blob/main/LICENSE",
		},
		{
			name:    "error when neither tag yields a url",
			modPath: "vanity.invalid/custom",
			version: "v1.2.3",
			body: `<!DOCTYPE html><html><head><title>no tag</title></head><body>
				<meta name="go-import" content="vanity.invalid/custom git https://git.vanity.invalid/org/custom.git">
			</body></html>`,
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := source.FileURL(t.Context(), htmlClient(tc.body), tc.modPath, tc.version, dir, lic)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("FileURL() = %q, want error", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("FileURL() unexpected error: %v", err)
			}
			if got != tc.want {
				t.Errorf("FileURL() = %q, want %q", got, tc.want)
			}
		})
	}
}
