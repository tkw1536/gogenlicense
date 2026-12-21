//spellchecker:words gogenlicense
package gogenlicense_test

//spellchecker:words context errors exec path filepath strings testing gogenlicense internal
import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"go.tkw01536.de/gogenlicense/v2/internal/gogenlicense"
)

func TestFormatCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	res, err := gogenlicense.Format(ctx, gogenlicense.Options{
		ModulePaths:     []string{"example.com/does-not-exist"},
		OutPackage:      "legal",
		DeclarationName: "Notices",
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Format() error = %v, want %v", err, context.Canceled)
	}
	if res != "" {
		t.Errorf("Format() result = %q, want empty string", res)
	}
}

func TestFormatInvalidIdentifiers(t *testing.T) {
	tests := []struct {
		name string
		opts gogenlicense.Options
	}{
		{
			name: "empty package",
			opts: gogenlicense.Options{OutPackage: "", DeclarationName: "Notices"},
		},
		{
			name: "keyword package",
			opts: gogenlicense.Options{OutPackage: "func", DeclarationName: "Notices"},
		},
		{
			name: "invalid package",
			opts: gogenlicense.Options{OutPackage: "bad-pkg", DeclarationName: "Notices"},
		},
		{
			name: "empty declaration",
			opts: gogenlicense.Options{OutPackage: "legal", DeclarationName: ""},
		},
		{
			name: "keyword declaration",
			opts: gogenlicense.Options{OutPackage: "legal", DeclarationName: "type"},
		},
		{
			name: "digit prefix declaration",
			opts: gogenlicense.Options{OutPackage: "legal", DeclarationName: "1Notices"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := gogenlicense.Format(t.Context(), tc.opts); err == nil {
				t.Errorf("Format(%+v) expected error, got nil", tc.opts)
			}
		})
	}
}

func TestFormatDeterministicAndCompilable(t *testing.T) {
	root := t.TempDir()
	depDir := filepath.Join(root, "dep")
	writeExternalFile(t, filepath.Join(depDir, "go.mod"), "module example.com/dep\n\ngo 1.25\n")
	writeExternalFile(t, filepath.Join(depDir, "dep.go"), "package dep\n\nconst Name = \"dep\"\n")
	writeExternalFile(t, filepath.Join(depDir, "LICENSE"), "MIT License\n\nCopyright (c) 2026 Test Author\n\nPermission is hereby granted, free of charge, to any person obtaining a copy of this software and associated documentation files (the \"Software\"), to deal in the Software without restriction, including without limitation the rights to use, copy, modify, merge, publish, distribute, sublicense, and/or sell copies of the Software, and to permit persons to whom the Software is furnished to do so, subject to the following conditions:\n\nThe above copyright notice and this permission notice shall be included in all copies or substantial portions of the Software.\n\nTHE SOFTWARE IS PROVIDED \"AS IS\", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.\n")

	appDir := filepath.Join(root, "app")
	writeExternalFile(t, filepath.Join(appDir, "go.mod"), "module example.com/app\n\ngo 1.25\n\nrequire example.com/dep v0.0.0\n\nreplace example.com/dep => "+depDir+"\n")
	writeExternalFile(t, filepath.Join(appDir, "app.go"), "package app\n\nimport \"example.com/dep\"\n\nvar Used = dep.Name\n")

	t.Chdir(appDir)

	opts := gogenlicense.Options{
		ModulePaths:     []string{"example.com/app"},
		OutPackage:      "mylicenses",
		DeclarationName: "AllNotices",
	}

	out1, err := gogenlicense.Format(t.Context(), opts)
	if err != nil {
		t.Fatalf("first Format() error: %v", err)
	}
	out2, err := gogenlicense.Format(t.Context(), opts)
	if err != nil {
		t.Fatalf("second Format() error: %v", err)
	}
	if out1 != out2 {
		t.Fatal("Format() output is not deterministic across repeated runs")
	}

	if !strings.Contains(out1, "package mylicenses") {
		t.Error("expected generated output to declare package mylicenses")
	}
	if !strings.Contains(out1, "const AllNotices = ") {
		t.Error("expected generated output to declare const AllNotices")
	}

	pkgDir := t.TempDir()
	writeExternalFile(t, filepath.Join(pkgDir, "go.mod"), "module example.com/check\n\ngo 1.25\n")
	writeExternalFile(t, filepath.Join(pkgDir, "notices.go"), out1)
	writeExternalFile(t, filepath.Join(pkgDir, "use.go"), "package mylicenses\n\nvar _ string = AllNotices\n")

	cmd := exec.Command("go", "build", ".")
	cmd.Dir = pkgDir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("generated code failed to compile: %v\n%s", err, out)
	}
}

func writeExternalFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
