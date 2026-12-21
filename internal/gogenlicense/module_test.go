//spellchecker:words gogenlicense
package gogenlicense_test

//spellchecker:words path filepath strings testing gogenlicense internal
import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.tkw01536.de/gogenlicense/v2/internal/gogenlicense"
)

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
	// Output: go.tkw01536.de/gogenlicense/v2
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
		if _, err := gogenlicense.FindModulePath(filepath.Dir(dir)); err == nil {
			t.Skip("ancestor of temp dir already contains a go.mod")
		}

		_, err := gogenlicense.FindModulePath(dir)
		if err == nil || !strings.Contains(err.Error(), "no 'go.mod' file found") {
			t.Errorf("FindModulePath() error = %v, want error containing \"no 'go.mod' file found\"", err)
		}
	})
}
