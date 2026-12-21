//spellchecker:words licenses
package licenses

//spellchecker:words path filepath testing
import (
	"os"
	"path/filepath"
	"testing"
)

func TestFindLicenseFile(t *testing.T) {
	t.Run("prefers exact LICENSE over LICENSE.txt", func(t *testing.T) {
		dir := t.TempDir()
		writeTestFile(t, filepath.Join(dir, "LICENSE"), "mit")
		writeTestFile(t, filepath.Join(dir, "LICENSE.txt"), "txt")
		want := filepath.Join(dir, "LICENSE")
		if got := findLicenseFile(dir); got != want {
			t.Errorf("findLicenseFile() = %q, want %q", got, want)
		}
	})

	t.Run("finds prefixed LICENSE-MIT", func(t *testing.T) {
		dir := t.TempDir()
		writeTestFile(t, filepath.Join(dir, "LICENSE-MIT"), "mit")
		want := filepath.Join(dir, "LICENSE-MIT")
		if got := findLicenseFile(dir); got != want {
			t.Errorf("findLicenseFile() = %q, want %q", got, want)
		}
	})

	t.Run("ignores go files and directories", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.Mkdir(filepath.Join(dir, "LICENSE"), 0o755); err != nil {
			t.Fatal(err)
		}
		writeTestFile(t, filepath.Join(dir, "license.go"), "package p\n")
		if got := findLicenseFile(dir); got != "" {
			t.Errorf("findLicenseFile() = %q, want empty string", got)
		}
	})
}

func TestFindNoticeFile(t *testing.T) {
	t.Run("prefers NOTICE over NOTICE.txt", func(t *testing.T) {
		dir := t.TempDir()
		writeTestFile(t, filepath.Join(dir, "NOTICE"), "n")
		writeTestFile(t, filepath.Join(dir, "NOTICE.txt"), "nt")
		want := filepath.Join(dir, "NOTICE")
		if got := findNoticeFile(dir); got != want {
			t.Errorf("findNoticeFile() = %q, want %q", got, want)
		}
	})

	t.Run("finds notice.md case-insensitively", func(t *testing.T) {
		dir := t.TempDir()
		writeTestFile(t, filepath.Join(dir, "notice.md"), "nm")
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

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
