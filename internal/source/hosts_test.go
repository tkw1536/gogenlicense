//spellchecker:words source
package source

//spellchecker:words testing
import (
	"testing"
)

func TestMatchPattern(t *testing.T) {
	tests := []struct {
		name       string
		pattern    string
		modPath    string
		wantOK     bool
		wantPrefix string
	}{
		{
			name:       "exact repo match",
			pattern:    "github.com/{org}/{repo}",
			modPath:    "github.com/org/repo",
			wantOK:     true,
			wantPrefix: "github.com/org/repo",
		},
		{
			name:       "subpackage matches repo prefix",
			pattern:    "github.com/{org}/{repo}",
			modPath:    "github.com/org/repo/sub/pkg",
			wantOK:     true,
			wantPrefix: "github.com/org/repo",
		},
		{
			name:       "golang.org/x repo",
			pattern:    "golang.org/x/{repo}",
			modPath:    "golang.org/x/mod/module",
			wantOK:     true,
			wantPrefix: "golang.org/x/mod",
		},
		{
			name:    "golang.org non-x rejected",
			pattern: "golang.org/x/{repo}",
			modPath: "golang.org/dl/go1.25",
			wantOK:  false,
		},
		{
			name:    "too few segments rejected",
			pattern: "github.com/{org}/{repo}",
			modPath: "github.com/onlyorg",
			wantOK:  false,
		},
		{
			name:    "empty segment rejected",
			pattern: "github.com/{org}/{repo}",
			modPath: "github.com//repo",
			wantOK:  false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			prefix, _, ok := matchPattern(tc.pattern, tc.modPath)
			if ok != tc.wantOK {
				t.Fatalf("matchPattern(%q, %q) ok = %v, want %v", tc.pattern, tc.modPath, ok, tc.wantOK)
			}
			if ok && prefix != tc.wantPrefix {
				t.Errorf("matchPattern(%q, %q) prefix = %q, want %q", tc.pattern, tc.modPath, prefix, tc.wantPrefix)
			}
		})
	}
}

func TestProviderSourceMeta(t *testing.T) {
	tests := []struct {
		name       string
		modPath    string
		version    string
		wantPrefix string
		wantTmpl   string
		wantNil    bool
	}{
		{
			name:       "github",
			modPath:    "github.com/org/repo/sub",
			version:    "v1.2.3",
			wantPrefix: "github.com/org/repo",
			wantTmpl:   "https://github.com/org/repo/blob/v1.2.3{/dir}/{file}",
		},
		{
			name:       "gitlab",
			modPath:    "gitlab.com/org/repo",
			version:    "v1.0.0",
			wantPrefix: "gitlab.com/org/repo",
			wantTmpl:   "https://gitlab.com/org/repo/-/blob/v1.0.0{/dir}/{file}",
		},
		{
			name:       "bitbucket",
			modPath:    "bitbucket.org/org/repo",
			version:    "v1.0.0",
			wantPrefix: "bitbucket.org/org/repo",
			wantTmpl:   "https://bitbucket.org/org/repo/src/v1.0.0{/dir}/{file}",
		},
		{
			name:       "codeberg tag",
			modPath:    "codeberg.org/org/repo",
			version:    "v1.0.0",
			wantPrefix: "codeberg.org/org/repo",
			wantTmpl:   "https://codeberg.org/org/repo/src/tag/v1.0.0{/dir}/{file}",
		},
		{
			name:       "codeberg pseudo-version",
			modPath:    "codeberg.org/org/repo",
			version:    "v0.0.0-20241129210726-2c02b8208cf8",
			wantPrefix: "codeberg.org/org/repo",
			wantTmpl:   "https://codeberg.org/org/repo/src/commit/2c02b8208cf8{/dir}/{file}",
		},
		{
			name:       "codeberg empty version",
			modPath:    "codeberg.org/org/repo",
			version:    "",
			wantPrefix: "codeberg.org/org/repo",
			wantTmpl:   "https://codeberg.org/org/repo/src/branch/HEAD{/dir}/{file}",
		},
		{
			name:       "golang.org/x",
			modPath:    "golang.org/x/mod/zip",
			version:    "v0.44.0",
			wantPrefix: "golang.org/x/mod",
			wantTmpl:   "https://cs.opensource.google/go/x/mod/+/v0.44.0:{dir/}{file}",
		},
		{
			name:       "gopkg.in short",
			modPath:    "gopkg.in/yaml.v3",
			version:    "v3.0.1",
			wantPrefix: "gopkg.in/yaml.v3",
			wantTmpl:   "https://github.com/go-yaml/yaml/blob/v3.0.1{/dir}/{file}",
		},
		{
			name:       "gopkg.in user",
			modPath:    "gopkg.in/user/pkg.v2",
			version:    "v2.1.0",
			wantPrefix: "gopkg.in/user/pkg.v2",
			wantTmpl:   "https://github.com/user/pkg/blob/v2.1.0{/dir}/{file}",
		},
		{
			name:    "gopkg.in invalid missing version",
			modPath: "gopkg.in/yaml",
			version: "v1.0.0",
			wantNil: true,
		},
		{
			name:    "gopkg.in invalid too many segments",
			modPath: "gopkg.in/a/b/c.v1",
			version: "v1.0.0",
			wantNil: true,
		},
		{
			name:    "unknown host",
			modPath: "vanity.invalid/org/repo",
			version: "v1.0.0",
			wantNil: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := providerSourceMeta(tc.modPath, tc.version)
			if tc.wantNil {
				if got != nil {
					t.Fatalf("providerSourceMeta(%q, %q) = %+v, want nil", tc.modPath, tc.version, got)
				}
				return
			}
			if got == nil {
				t.Fatalf("providerSourceMeta(%q, %q) = nil, want non-nil", tc.modPath, tc.version)
			}
			if got.Prefix != tc.wantPrefix {
				t.Errorf("Prefix = %q, want %q", got.Prefix, tc.wantPrefix)
			}
			if got.FileTemplate != tc.wantTmpl {
				t.Errorf("FileTemplate = %q, want %q", got.FileTemplate, tc.wantTmpl)
			}
		})
	}
}

func TestStripMajorVersion(t *testing.T) {
	tests := []struct {
		sub  string
		want string
	}{
		{"", ""},
		{"v2", ""},
		{"v10", ""},
		{"sub", "sub"},
		{"sub/v2", "sub"},
		{"sub/v3", "sub"},
		{"v1", "v1"},
		{"v0", "v0"},
	}
	for _, tc := range tests {
		if got := stripMajorVersion(tc.sub); got != tc.want {
			t.Errorf("stripMajorVersion(%q) = %q, want %q", tc.sub, got, tc.want)
		}
	}
}
