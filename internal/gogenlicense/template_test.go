package gogenlicense

import (
	"bytes"
	"flag"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.tkw01536.de/gogenlicense/v2/internal/licenses"
)

// spellchecker: words gogenlicense godoc asheading gofmt

var updateGolden = flag.Bool("update", false, "update golden test files")

func TestTemplatePrefix(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		prefix string
		want   string
	}{
		{
			name:   "single line",
			input:  "hello",
			prefix: "// ",
			want:   "// hello",
		},
		{
			name:   "multiline",
			input:  "line 1\nline 2\nline 3",
			prefix: "> ",
			want:   "> line 1\n> line 2\n> line 3",
		},
		{
			name:   "trims trailing newlines",
			input:  "line 1\nline 2\n",
			prefix: " ",
			want:   " line 1\n line 2\n ",
		},
		{
			name:   "empty string",
			input:  "",
			prefix: "// ",
			want:   "// ",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			// Execute via a cloned template so we don't mutate the package-level template set.
			tmpl, err := templates.Clone()
			if err != nil {
				t.Fatal(err)
			}
			tmpl, err = tmpl.New("test-prefix-exec").Parse(`{{ prefix .Input .Prefix }}`)
			if err != nil {
				t.Fatal(err)
			}
			data := struct {
				Input  string
				Prefix string
			}{Input: tc.input, Prefix: tc.prefix}
			if err := tmpl.Execute(&buf, data); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got := buf.String(); got != tc.want {
				t.Errorf("prefix(%q, %q) = %q, want %q", tc.input, tc.prefix, got, tc.want)
			}
		})
	}
}

func TestTemplateAsHeading(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "module path",
			input: "Module git.vanity.invalid/foo/bar",
			want:  "Module git vanity invalid foo bar",
		},
		{
			name:  "collapses repeated punctuation",
			input: "foo---bar///baz..v2",
			want:  "foo bar baz v2",
		},
		{
			name:  "leading punctuation produces single space",
			input: "!!hello",
			want:  " hello",
		},
		{
			name:  "unicode letters and digits preserved",
			input: "Mödül_123",
			want:  "Mödül 123",
		},
		{
			name:  "empty string",
			input: "",
			want:  "",
		},
	}

	tmpl, err := templates.Clone()
	if err != nil {
		t.Fatal(err)
	}
	tmpl, err = tmpl.New("test-asheading").Parse(`{{ asheading . }}`)
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			if err := tmpl.Execute(&buf, tc.input); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got := buf.String(); got != tc.want {
				t.Errorf("asheading(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestGenerateGolden(t *testing.T) {
	tests := []struct {
		name      string
		libraries []library
		opts      Options
	}{
		{
			name: "full_with_notice_and_special_chars",
			opts: Options{
				OutPackage:      "legal",
				DeclarationName: "Notices",
			},
			libraries: []library{
				{
					Library: licenses.Library{
						Path:        "",
						LicenseText: "Copyright Go Authors.\nAll rights reserved.",
					},
					Title:       "Go Standard Library",
					LicenseName: "BSD-3-Clause",
					LibraryURL:  "https://golang.org/LICENSE",
				},
				{
					Library: licenses.Library{
						Path:        "example.com/alpha",
						LicenseText: "Licensed under Apache 2.0.\nQuotes: \"hi\" `raw` \\slash",
						NoticeText:  "Alpha NOTICE content.\nSecond line.",
					},
					Title:       "Module example.com/alpha",
					LicenseName: "Apache-2.0",
					LibraryURL:  "https://example.com/alpha/blob/v1.0.0/LICENSE",
					NoticeURL:   "https://example.com/alpha/blob/v1.0.0/NOTICE",
				},
			},
		},
		{
			name: "empty_library_url",
			opts: Options{
				OutPackage:      "custompkg",
				DeclarationName: "CustomNotices",
			},
			libraries: []library{
				{
					Library: licenses.Library{
						Path:        "example.com/nourl",
						LicenseText: "MIT License text without URL.",
					},
					Title:       "Module example.com/nourl",
					LicenseName: "MIT",
					LibraryURL:  "",
				},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := generate(tc.libraries, tc.opts)
			if err != nil {
				t.Fatalf("generate() unexpected error: %v", err)
			}
			got, err := gofmt(raw)
			if err != nil {
				t.Fatalf("gofmt() unexpected error: %v", err)
			}

			// Verify output is syntactically valid Go code.
			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, tc.name+".go", got, parser.ParseComments)
			if err != nil {
				t.Fatalf("generated code failed to parse: %v\n%s", err, got)
			}
			if file.Name.Name != tc.opts.OutPackage {
				t.Errorf("package name = %q, want %q", file.Name.Name, tc.opts.OutPackage)
			}

			goldenPath := filepath.Join("testdata", tc.name+".golden")
			if *updateGolden {
				if err := os.MkdirAll(filepath.Dir(goldenPath), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(goldenPath, []byte(got), 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}

			wantBytes, err := os.ReadFile(goldenPath)
			if err != nil {
				t.Fatalf("failed to read golden file %s (run with -update to create): %v", goldenPath, err)
			}
			if want := string(wantBytes); got != want {
				t.Errorf("output mismatch for %s:\n--- got ---\n%s\n--- want ---\n%s", goldenPath, got, want)
			}
		})
	}
}

func TestGenerateDocIncludesTextWhenURLIsEmpty(t *testing.T) {
	libs := []library{
		{
			Library: licenses.Library{
				Path:        "example.com/nourl",
				LicenseText: "UNIQUE_MIT_TEXT",
			},
			Title:       "Module example.com/nourl",
			LicenseName: "MIT",
			LibraryURL:  "",
		},
	}
	src, err := generate(libs, Options{OutPackage: "p", DeclarationName: "N"})
	if err != nil {
		t.Fatalf("generate() unexpected error: %v", err)
	}
	// Both the constant value and the godoc comment should contain the license text.
	if !strings.Contains(src, `const N = "`) || !strings.Contains(src, "UNIQUE_MIT_TEXT") {
		t.Fatalf("expected UNIQUE_MIT_TEXT in generated constant")
	}
	constIdx := strings.Index(src, "const N = ")
	docPart := src[:constIdx]
	if !strings.Contains(docPart, "UNIQUE_MIT_TEXT") {
		t.Errorf("expected UNIQUE_MIT_TEXT in doc comment even when LibraryURL is empty")
	}
}

func TestNormalizeNewlines(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "LF unchanged", input: "a\nb\n", want: "a\nb\n"},
		{name: "CRLF to LF", input: "a\r\nb\r\n", want: "a\nb\n"},
		{name: "bare CR to LF", input: "a\rb\r", want: "a\nb\n"},
		{name: "mixed line endings", input: "a\r\nb\rc\nd\r\r\n", want: "a\nb\nc\nd\n\n"},
		{name: "empty string", input: "", want: ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := normalizeNewlines(tc.input); got != tc.want {
				t.Errorf("normalizeNewlines(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}
