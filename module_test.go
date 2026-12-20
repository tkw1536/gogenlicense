package gogenlicense_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.tkw01536.de/gogenlicense"
)

// spellchecker: words gogenlicense

func ExampleFindModulePath() {
	// get the current directory - module containing this example
	dir, err := os.Getwd()
	if err != nil {
		panic(err)
	}

	// find the import path to the module
	module, err := gogenlicense.FindModulePath(dir)
	if err != nil {
		panic(err)
	}
	fmt.Println(module)
	// Output: go.tkw01536.de/gogenlicense
}

func TestFindModuleRoot(t *testing.T) {
	t.Run("directory with go.mod", func(t *testing.T) {
		root := t.TempDir()
		if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/test\n"), 0o644); err != nil {
			t.Fatal(err)
		}

		got, err := gogenlicense.FindModuleRoot(root)
		if err != nil {
			t.Fatalf("FindModuleRoot() unexpected error: %v", err)
		}
		if got != root {
			t.Errorf("FindModuleRoot() = %q, want %q", got, root)
		}
	})

	t.Run("nested subdirectory walks upward", func(t *testing.T) {
		root := t.TempDir()
		if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/test\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		nested := filepath.Join(root, "a", "b", "c")
		if err := os.MkdirAll(nested, 0o755); err != nil {
			t.Fatal(err)
		}

		got, err := gogenlicense.FindModuleRoot(nested)
		if err != nil {
			t.Fatalf("FindModuleRoot() unexpected error: %v", err)
		}
		if got != root {
			t.Errorf("FindModuleRoot() = %q, want %q", got, root)
		}
	})

	t.Run("ignores go.mod directory", func(t *testing.T) {
		root := t.TempDir()
		if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/parent\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		child := filepath.Join(root, "child")
		if err := os.MkdirAll(filepath.Join(child, "go.mod"), 0o755); err != nil {
			t.Fatal(err)
		}

		got, err := gogenlicense.FindModuleRoot(child)
		if err != nil {
			t.Fatalf("FindModuleRoot() unexpected error: %v", err)
		}
		if got != root {
			t.Errorf("FindModuleRoot() = %q, want %q", got, root)
		}
	})

	t.Run("no go.mod found", func(t *testing.T) {
		dir := t.TempDir()
		// Walk from a temp directory that has no go.mod in its ancestors.
		// Skip if the environment happens to place a go.mod above t.TempDir().
		if _, err := gogenlicense.FindModuleRoot(filepath.Dir(dir)); err == nil {
			t.Skip("ancestor of temp dir already contains a go.mod")
		}

		_, err := gogenlicense.FindModuleRoot(dir)
		if err == nil || !strings.Contains(err.Error(), "no 'go.mod' file found") {
			t.Errorf("FindModuleRoot() error = %v, want error containing \"no 'go.mod' file found\"", err)
		}
	})
}

func TestFindModulePath(t *testing.T) {
	t.Run("valid module from nested dir", func(t *testing.T) {
		root := t.TempDir()
		content := "module example.com/my/module\n\ngo 1.25\n"
		if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		sub := filepath.Join(root, "internal", "pkg")
		if err := os.MkdirAll(sub, 0o755); err != nil {
			t.Fatal(err)
		}

		got, err := gogenlicense.FindModulePath(sub)
		if err != nil {
			t.Fatalf("FindModulePath() unexpected error: %v", err)
		}
		if got != "example.com/my/module" {
			t.Errorf("FindModulePath() = %q, want %q", got, "example.com/my/module")
		}
	})

	t.Run("malformed go.mod returns error", func(t *testing.T) {
		root := t.TempDir()
		if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module (\n"), 0o644); err != nil {
			t.Fatal(err)
		}

		if _, err := gogenlicense.FindModulePath(root); err == nil {
			t.Error("FindModulePath() expected error for malformed go.mod, got nil")
		}
	})

	t.Run("no module directive returns error", func(t *testing.T) {
		root := t.TempDir()
		if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("go 1.25\n"), 0o644); err != nil {
			t.Fatal(err)
		}

		_, err := gogenlicense.FindModulePath(root)
		if err == nil || !strings.Contains(err.Error(), "no module directive") {
			t.Errorf("FindModulePath() error = %v, want error containing \"no module directive\"", err)
		}
	})

	t.Run("no go.mod returns error", func(t *testing.T) {
		dir := t.TempDir()
		if _, err := gogenlicense.FindModuleRoot(filepath.Dir(dir)); err == nil {
			t.Skip("ancestor of temp dir already contains a go.mod")
		}

		_, err := gogenlicense.FindModulePath(dir)
		if err == nil || !strings.Contains(err.Error(), "no 'go.mod' file found") {
			t.Errorf("FindModulePath() error = %v, want error containing \"no 'go.mod' file found\"", err)
		}
	})
}
