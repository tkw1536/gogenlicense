package gogenlicense

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// spellchecker: words gogenlicense testonly nolicense

const mitLicenseText = `MIT License

Copyright (c) 2026 Test Author

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
`

type fixtureOpts struct {
	includeNoLicenseDep bool
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// createFixtureWorkspace creates a self-contained local Go module tree with
// replace directives so licenses.Libraries runs completely offline.
func createFixtureWorkspace(t *testing.T, fopts fixtureOpts) (appDir string) {
	t.Helper()
	root := t.TempDir()

	// alpha: MIT LICENSE + NOTICE
	alphaDir := filepath.Join(root, "alpha")
	writeFile(t, filepath.Join(alphaDir, "go.mod"), "module example.com/alpha\n\ngo 1.25\n")
	writeFile(t, filepath.Join(alphaDir, "alpha.go"), "package alpha\n\nconst Name = \"alpha\"\n")
	writeFile(t, filepath.Join(alphaDir, "LICENSE"), mitLicenseText)
	writeFile(t, filepath.Join(alphaDir, "NOTICE"), "Alpha custom NOTICE text.\n")

	// beta: MIT LICENSE, no NOTICE
	betaDir := filepath.Join(root, "beta")
	writeFile(t, filepath.Join(betaDir, "go.mod"), "module example.com/beta\n\ngo 1.25\n")
	writeFile(t, filepath.Join(betaDir, "beta.go"), "package beta\n\nconst Name = \"beta\"\n")
	writeFile(t, filepath.Join(betaDir, "LICENSE"), mitLicenseText)

	// testonly: MIT LICENSE, imported only from app_test.go
	testOnlyDir := filepath.Join(root, "testonly")
	writeFile(t, filepath.Join(testOnlyDir, "go.mod"), "module example.com/testonly\n\ngo 1.25\n")
	writeFile(t, filepath.Join(testOnlyDir, "testonly.go"), "package testonly\n\nconst Name = \"testonly\"\n")
	writeFile(t, filepath.Join(testOnlyDir, "LICENSE"), mitLicenseText)

	// app: root module importing alpha, beta, and (in tests) testonly
	appDir = filepath.Join(root, "app")
	var goMod strings.Builder
	goMod.WriteString("module example.com/app\n\ngo 1.25\n\nrequire (\n")
	goMod.WriteString("\texample.com/alpha v0.0.0\n")
	goMod.WriteString("\texample.com/beta v0.0.0\n")
	goMod.WriteString("\texample.com/testonly v0.0.0\n")
	if fopts.includeNoLicenseDep {
		goMod.WriteString("\texample.com/nolicense v0.0.0\n")
	}
	goMod.WriteString(")\n\nreplace (\n")
	goMod.WriteString("\texample.com/alpha => " + alphaDir + "\n")
	goMod.WriteString("\texample.com/beta => " + betaDir + "\n")
	goMod.WriteString("\texample.com/testonly => " + testOnlyDir + "\n")

	var appGo strings.Builder
	appGo.WriteString("package app\n\nimport (\n")
	appGo.WriteString("\t\"example.com/alpha\"\n")
	appGo.WriteString("\t\"example.com/beta\"\n")
	if fopts.includeNoLicenseDep {
		noLicDir := filepath.Join(root, "nolicense")
		writeFile(t, filepath.Join(noLicDir, "go.mod"), "module example.com/nolicense\n\ngo 1.25\n")
		writeFile(t, filepath.Join(noLicDir, "nolicense.go"), "package nolicense\n\nconst Name = \"nolicense\"\n")
		goMod.WriteString("\texample.com/nolicense => " + noLicDir + "\n")
		appGo.WriteString("\t\"example.com/nolicense\"\n")
	}
	goMod.WriteString(")\n")
	appGo.WriteString(")\n\nvar Used = alpha.Name + beta.Name")
	if fopts.includeNoLicenseDep {
		appGo.WriteString(" + nolicense.Name")
	}
	appGo.WriteString("\n")

	writeFile(t, filepath.Join(appDir, "go.mod"), goMod.String())
	writeFile(t, filepath.Join(appDir, "app.go"), appGo.String())
	writeFile(t, filepath.Join(appDir, "app_test.go"), "package app\n\nimport (\n\t\"testing\"\n\t\"example.com/testonly\"\n)\n\nfunc TestX(t *testing.T) { _ = testonly.Name }\n")
	writeFile(t, filepath.Join(appDir, "LICENSE"), mitLicenseText)

	return appDir
}

func libPaths(libs []Library) []string {
	out := make([]string, len(libs))
	for i, lib := range libs {
		out[i] = lib.Path
	}
	return out
}

func TestFindOptionsAndOrdering(t *testing.T) {
	appDir := createFixtureWorkspace(t, fixtureOpts{})
	t.Chdir(appDir)

	t.Run("default excludes root and test deps and includes notice", func(t *testing.T) {
		libs, err := find(t.Context(), Options{
			ModulePaths: []string{"example.com/app"},
		})
		if err != nil {
			t.Fatalf("find() unexpected error: %v", err)
		}

		wantPaths := []string{"", "example.com/beta", "example.com/alpha"}
		if got := libPaths(libs); !slices.Equal(got, wantPaths) {
			t.Fatalf("paths = %v, want %v", got, wantPaths)
		}

		if libs[0].Title != "Go Standard Library" {
			t.Errorf("first library title = %q, want %q", libs[0].Title, "Go Standard Library")
		}
		alpha := libs[2]
		if !strings.Contains(alpha.NoticeText, "Alpha custom NOTICE text.") {
			t.Errorf("expected alpha NoticeText to be populated, got %q", alpha.NoticeText)
		}
		beta := libs[1]
		if beta.NoticeText != "" {
			t.Errorf("expected beta NoticeText to be empty, got %q", beta.NoticeText)
		}
	})

	t.Run("IncludeRoots includes scanned module", func(t *testing.T) {
		libs, err := find(t.Context(), Options{
			ModulePaths:  []string{"example.com/app"},
			IncludeRoots: true,
		})
		if err != nil {
			t.Fatalf("find() unexpected error: %v", err)
		}

		wantPaths := []string{"", "example.com/beta", "example.com/app", "example.com/alpha"}
		if got := libPaths(libs); !slices.Equal(got, wantPaths) {
			t.Fatalf("paths = %v, want %v", got, wantPaths)
		}
	})

	t.Run("IncludeTests includes test-only dependencies", func(t *testing.T) {
		libs, err := find(t.Context(), Options{
			ModulePaths:  []string{"example.com/app"},
			IncludeTests: true,
		})
		if err != nil {
			t.Fatalf("find() unexpected error: %v", err)
		}

		wantPaths := []string{"", "example.com/testonly", "example.com/beta", "example.com/alpha"}
		if got := libPaths(libs); !slices.Equal(got, wantPaths) {
			t.Fatalf("paths = %v, want %v", got, wantPaths)
		}
	})

	t.Run("SkipNotices omits notice text", func(t *testing.T) {
		libs, err := find(t.Context(), Options{
			ModulePaths: []string{"example.com/app"},
			SkipNotices: true,
		})
		if err != nil {
			t.Fatalf("find() unexpected error: %v", err)
		}

		for _, lib := range libs {
			if lib.NoticeText != "" {
				t.Errorf("library %q has NoticeText %q despite SkipNotices=true", lib.Path, lib.NoticeText)
			}
			if lib.NoticeURL != "" {
				t.Errorf("library %q has NoticeURL %q despite SkipNotices=true", lib.Path, lib.NoticeURL)
			}
		}
	})
}

func TestFindSkipNoLicense(t *testing.T) {
	appDir := createFixtureWorkspace(t, fixtureOpts{includeNoLicenseDep: true})
	t.Chdir(appDir)

	t.Run("errors when SkipNoLicense is false", func(t *testing.T) {
		_, err := find(t.Context(), Options{
			ModulePaths:   []string{"example.com/app"},
			SkipNoLicense: false,
		})
		if err == nil {
			t.Fatal("expected error for dependency without license, got nil")
		}
		if !strings.Contains(err.Error(), "example.com/nolicense") {
			t.Errorf("error %q should mention example.com/nolicense", err.Error())
		}
	})

	t.Run("skips module when SkipNoLicense is true", func(t *testing.T) {
		libs, err := find(t.Context(), Options{
			ModulePaths:   []string{"example.com/app"},
			SkipNoLicense: true,
		})
		if err != nil {
			t.Fatalf("find() unexpected error: %v", err)
		}

		wantPaths := []string{"", "example.com/beta", "example.com/alpha"}
		if got := libPaths(libs); !slices.Equal(got, wantPaths) {
			t.Fatalf("paths = %v, want %v", got, wantPaths)
		}
	})
}

func TestNormalizeNewlines(t *testing.T) {
	if got := normalizeNewlines("a\r\nb\nc\r\n"); got != "a\nb\nc\n" {
		t.Errorf("normalizeNewlines() = %q, want %q", got, "a\nb\nc\n")
	}
}

func TestFindNoticeFile(t *testing.T) {
	t.Run("prefers NOTICE over NOTICE.txt", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "NOTICE"), "n")
		writeFile(t, filepath.Join(dir, "NOTICE.txt"), "nt")
		want := filepath.Join(dir, "NOTICE")
		if got := findNoticeFile(dir); got != want {
			t.Errorf("findNoticeFile() = %q, want %q", got, want)
		}
	})

	t.Run("finds notice.md case-insensitively", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "notice.md"), "nm")
		want := filepath.Join(dir, "notice.md")
		if got := findNoticeFile(dir); got != want {
			t.Errorf("findNoticeFile() = %q, want %q", got, want)
		}
	})

	t.Run("ignores directories named NOTICE", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.Mkdir(filepath.Join(dir, "NOTICE"), 0o755); err != nil {
			t.Fatal(err)
		}
		if got := findNoticeFile(dir); got != "" {
			t.Errorf("findNoticeFile() = %q, want empty string", got)
		}
	})
}
