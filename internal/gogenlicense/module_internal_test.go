//spellchecker:words gogenlicense
package gogenlicense

//spellchecker:words errors path filepath testing
import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestFindModuleRoot(t *testing.T) {
	t.Run("directory with go.mod", func(t *testing.T) {
		root := t.TempDir()
		if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/test\n"), 0o644); err != nil {
			t.Fatal(err)
		}

		got, err := findModuleRoot(root)
		if err != nil {
			t.Fatalf("findModuleRoot() unexpected error: %v", err)
		}
		if got != root {
			t.Errorf("findModuleRoot() = %q, want %q", got, root)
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

		got, err := findModuleRoot(nested)
		if err != nil {
			t.Fatalf("findModuleRoot() unexpected error: %v", err)
		}
		if got != root {
			t.Errorf("findModuleRoot() = %q, want %q", got, root)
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

		got, err := findModuleRoot(child)
		if err != nil {
			t.Fatalf("findModuleRoot() unexpected error: %v", err)
		}
		if got != root {
			t.Errorf("findModuleRoot() = %q, want %q", got, root)
		}
	})

	t.Run("no go.mod found", func(t *testing.T) {
		dir := t.TempDir()
		if _, err := findModuleRoot(filepath.Dir(dir)); err == nil {
			t.Skip("ancestor of temp dir already contains a go.mod")
		}

		_, err := findModuleRoot(dir)
		if !errors.Is(err, errGoModNotFound) {
			t.Errorf("findModuleRoot() error = %v, want %v", err, errGoModNotFound)
		}
	})
}
