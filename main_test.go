//spellchecker:words main
package main

//spellchecker:words bytes path filepath slices strings testing
import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestParseFlags(t *testing.T) {
	t.Run("defaults without env vars", func(t *testing.T) {
		var stderr bytes.Buffer
		cfg, err := parseFlags([]string{"example.com/mod"}, mapEnv(nil), os.Getwd, &stderr)
		if err != nil {
			t.Fatalf("parseFlags() unexpected error: %v", err)
		}
		if cfg.outPackage != "legal" {
			t.Errorf("outPackage = %q, want %q", cfg.outPackage, "legal")
		}
		if cfg.declarationName != "Notices" {
			t.Errorf("declarationName = %q, want %q", cfg.declarationName, "Notices")
		}
		if cfg.outFile != "legal.go" {
			t.Errorf("outFile = %q, want %q", cfg.outFile, "legal.go")
		}
		if !slices.Equal(cfg.modulePaths, []string{"example.com/mod"}) {
			t.Errorf("modulePaths = %v, want [example.com/mod]", cfg.modulePaths)
		}
	})

	t.Run("GOPACKAGE and GOFILE fallbacks", func(t *testing.T) {
		env := mapEnv(map[string]string{
			"GOPACKAGE": "envpkg",
			"GOFILE":    "docs.go",
		})
		var stderr bytes.Buffer
		cfg, err := parseFlags([]string{"example.com/mod"}, env, os.Getwd, &stderr)
		if err != nil {
			t.Fatalf("parseFlags() unexpected error: %v", err)
		}
		if cfg.outPackage != "envpkg" {
			t.Errorf("outPackage = %q, want %q", cfg.outPackage, "envpkg")
		}
		if cfg.outFile != "docs_notices.go" {
			t.Errorf("outFile = %q, want %q", cfg.outFile, "docs_notices.go")
		}
	})

	t.Run("explicit flags override defaults and env", func(t *testing.T) {
		env := mapEnv(map[string]string{
			"GOPACKAGE": "envpkg",
			"GOFILE":    "docs.go",
		})
		var stderr bytes.Buffer
		cfg, err := parseFlags([]string{
			"-o", "custom.go",
			"-p", "custompkg",
			"-n", "CustomVar",
			"-include-tests",
			"-skip-no-license",
			"-require-known-license",
			"-use-first-license",
			"-skip-notices",
			"example.com/a",
			"example.com/b",
		}, env, os.Getwd, &stderr)
		if err != nil {
			t.Fatalf("parseFlags() unexpected error: %v", err)
		}
		if cfg.outFile != "custom.go" || cfg.outPackage != "custompkg" || cfg.declarationName != "CustomVar" {
			t.Errorf("unexpected output settings: %+v", cfg)
		}
		if !cfg.includeTests || !cfg.skipNoLicense || !cfg.requireKnownLicense || !cfg.useFirstLicense || !cfg.skipNotices {
			t.Errorf("expected boolean flags to be true: %+v", cfg)
		}
		if !slices.Equal(cfg.modulePaths, []string{"example.com/a", "example.com/b"}) {
			t.Errorf("modulePaths = %v, want [example.com/a example.com/b]", cfg.modulePaths)
		}
	})

	t.Run("legacy -d alias sets outFile when -o is unset", func(t *testing.T) {
		var stderr bytes.Buffer
		cfg, err := parseFlags([]string{"-d", "legacy.go", "example.com/mod"}, mapEnv(nil), os.Getwd, &stderr)
		if err != nil {
			t.Fatalf("parseFlags() unexpected error: %v", err)
		}
		if cfg.outFile != "legacy.go" {
			t.Errorf("outFile = %q, want %q", cfg.outFile, "legacy.go")
		}
	})

	t.Run("-m resolves module path from getwd", func(t *testing.T) {
		modDir := t.TempDir()
		if err := os.WriteFile(filepath.Join(modDir, "go.mod"), []byte("module example.com/current\n\ngo 1.25\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		var stderr bytes.Buffer
		cfg, err := parseFlags([]string{"-m"}, mapEnv(nil), func() (string, error) { return modDir, nil }, &stderr)
		if err != nil {
			t.Fatalf("parseFlags() unexpected error: %v", err)
		}
		if !slices.Equal(cfg.modulePaths, []string{"example.com/current"}) {
			t.Errorf("modulePaths = %v, want [example.com/current]", cfg.modulePaths)
		}
	})

	t.Run("invalid flag returns error", func(t *testing.T) {
		var stderr bytes.Buffer
		if _, err := parseFlags([]string{"-no-such-flag"}, mapEnv(nil), os.Getwd, &stderr); err == nil {
			t.Fatal("expected error for unknown flag, got nil")
		}
	})
}

func TestRunLegalFlag(t *testing.T) {
	var stdout, stderr bytes.Buffer
	err := run(t.Context(), []string{"-legal"}, mapEnv(nil), os.Getwd, &stdout, &stderr)
	if err != nil {
		t.Fatalf("run(-legal) unexpected error: %v", err)
	}
	out := stdout.String()
	if !strings.Contains(out, "This executable contains code from several different go packages.") {
		t.Errorf("unexpected -legal output:\n%s", out)
	}
	if !strings.Contains(out, "Go Standard Library") {
		t.Errorf("expected Go Standard Library in -legal output")
	}
}

func TestRunMissingModulesErrors(t *testing.T) {
	var stdout, stderr bytes.Buffer
	err := run(t.Context(), nil, mapEnv(nil), os.Getwd, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected error when no module paths are specified")
	}
	if !strings.Contains(err.Error(), "no module paths specified") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestWriteFileAtomic(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "out.go")

	if err := writeFileAtomic(target, []byte("package p\n"), 0o644); err != nil {
		t.Fatalf("writeFileAtomic() unexpected error: %v", err)
	}
	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "package p\n" {
		t.Errorf("file content = %q, want %q", got, "package p\n")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Errorf("expected no leftover temp files, got %d entries", len(entries))
	}
}

func mapEnv(values map[string]string) func(string) string {
	return func(k string) string { return values[k] }
}
