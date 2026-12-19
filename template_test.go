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
			input: "Module github.com/foo/bar",
			want:  "Module github com foo bar",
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
		libraries []Library
		opts      Options
	}{
		{
			name: "full_with_notice_and_special_chars",
			opts: Options{
				OutPackage:      "legal",
				DeclarationName: "Notices",
			},
			libraries: []Library{
				{
					Path:        "",
					Title:       "Go Standard Library",
					LicenseName: "BSD-3-Clause",
					LicenseText: "Copyright Go Authors.\nAll rights reserved.",
					LibraryURL:  "https://golang.org/LICENSE",
				},
				{
					Path:        "example.com/alpha",
					Title:       "Module example.com/alpha",
					LicenseName: "Apache-2.0",
					LicenseText: "Licensed under Apache 2.0.\nQuotes: \"hi\" `raw` \\slash",
					LibraryURL:  "https://example.com/alpha/blob/v1.0.0/LICENSE",
					NoticeText:  "Alpha NOTICE content.\nSecond line.",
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
			libraries: []Library{
				{
					Path:        "example.com/nourl",
					Title:       "Module example.com/nourl",
					LicenseName: "MIT",
					LicenseText: "MIT License text without URL.",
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

func TestGenerateDocOmitsTextWhenURLIsEmpty(t *testing.T) {
	// Documents current doc.txt.tpl behavior: license text is only rendered in
	// godoc comments when LibraryURL is non-empty.
	libs := []Library{
		{
			Path:        "example.com/nourl",
			Title:       "Module example.com/nourl",
			LicenseName: "MIT",
			LicenseText: "UNIQUE_MIT_TEXT",
			LibraryURL:  "",
		},
	}
	src, err := generate(libs, Options{OutPackage: "p", DeclarationName: "N"})
	if err != nil {
		t.Fatalf("generate() unexpected error: %v", err)
	}
	// The constant value still contains the license text.
	if !strings.Contains(src, `const N = "`) || !strings.Contains(src, "UNIQUE_MIT_TEXT") {
		t.Fatalf("expected UNIQUE_MIT_TEXT in generated constant")
	}
	constIdx := strings.Index(src, "const N = ")
	docPart := src[:constIdx]
	if strings.Contains(docPart, "UNIQUE_MIT_TEXT") {
		t.Errorf("did not expect UNIQUE_MIT_TEXT in doc comment when LibraryURL is empty")
	}
}
