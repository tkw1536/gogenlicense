package main_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// spellchecker: words gogenlicense gopackage gofile testonly nolicense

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

func buildCLI(t *testing.T) string {
	t.Helper()
	binName := "gogenlicense"
	if runtime.GOOS == "windows" {
		binName += ".exe"
	}
	binPath := filepath.Join(t.TempDir(), binName)
	cmd := exec.Command("go", "build", "-o", binPath, ".")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("failed to build CLI binary: %v\n%s", err, out)
	}
	return binPath
}

func writeFixtureFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func createCLIFixture(t *testing.T, includeNoLicense bool) string {
	t.Helper()
	root := t.TempDir()

	alphaDir := filepath.Join(root, "alpha")
	writeFixtureFile(t, filepath.Join(alphaDir, "go.mod"), "module example.com/alpha\n\ngo 1.25\n")
	writeFixtureFile(t, filepath.Join(alphaDir, "alpha.go"), "package alpha\n\nconst Name = \"alpha\"\n")
	writeFixtureFile(t, filepath.Join(alphaDir, "LICENSE"), mitLicenseText)
	writeFixtureFile(t, filepath.Join(alphaDir, "NOTICE"), "CLI_NOTICE_MARKER\n")

	testOnlyDir := filepath.Join(root, "testonly")
	writeFixtureFile(t, filepath.Join(testOnlyDir, "go.mod"), "module example.com/testonly\n\ngo 1.25\n")
	writeFixtureFile(t, filepath.Join(testOnlyDir, "testonly.go"), "package testonly\n\nconst Name = \"testonly\"\n")
	writeFixtureFile(t, filepath.Join(testOnlyDir, "LICENSE"), mitLicenseText)

	appDir := filepath.Join(root, "app")
	var goMod strings.Builder
	goMod.WriteString("module example.com/app\n\ngo 1.25\n\nrequire (\n")
	goMod.WriteString("\texample.com/alpha v0.0.0\n")
	goMod.WriteString("\texample.com/testonly v0.0.0\n")
	if includeNoLicense {
		goMod.WriteString("\texample.com/nolicense v0.0.0\n")
	}
	goMod.WriteString(")\n\nreplace (\n")
	goMod.WriteString("\texample.com/alpha => " + alphaDir + "\n")
	goMod.WriteString("\texample.com/testonly => " + testOnlyDir + "\n")

	var appGo strings.Builder
	appGo.WriteString("package app\n\nimport (\n\t\"example.com/alpha\"\n")
	if includeNoLicense {
		noLicDir := filepath.Join(root, "nolicense")
		writeFixtureFile(t, filepath.Join(noLicDir, "go.mod"), "module example.com/nolicense\n\ngo 1.25\n")
		writeFixtureFile(t, filepath.Join(noLicDir, "nolicense.go"), "package nolicense\n\nconst Name = \"nolicense\"\n")
		goMod.WriteString("\texample.com/nolicense => " + noLicDir + "\n")
		appGo.WriteString("\t\"example.com/nolicense\"\n")
	}
	goMod.WriteString(")\n")
	appGo.WriteString(")\n\nvar Used = alpha.Name")
	if includeNoLicense {
		appGo.WriteString(" + nolicense.Name")
	}
	appGo.WriteString("\n")

	writeFixtureFile(t, filepath.Join(appDir, "go.mod"), goMod.String())
	writeFixtureFile(t, filepath.Join(appDir, "app.go"), appGo.String())
	writeFixtureFile(t, filepath.Join(appDir, "app_test.go"), "package app\n\nimport (\n\t\"testing\"\n\t\"example.com/testonly\"\n)\n\nfunc TestX(t *testing.T) { _ = testonly.Name }\n")
	writeFixtureFile(t, filepath.Join(appDir, "LICENSE"), mitLicenseText)

	return appDir
}

func runCLI(t *testing.T, bin, dir string, envOverrides []string, args ...string) (string, error) {
	t.Helper()
	cmd := exec.Command(bin, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), envOverrides...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func TestCLILegalFlag(t *testing.T) {
	bin := buildCLI(t)
	out, err := runCLI(t, bin, t.TempDir(), nil, "-legal")
	if err != nil {
		t.Fatalf("-legal failed: %v\n%s", err, out)
	}
	if !strings.Contains(out, "This executable contains code from several different go packages.") {
		t.Errorf("unexpected -legal output:\n%s", out)
	}
	if !strings.Contains(out, "Go Standard Library") {
		t.Errorf("expected Go Standard Library in -legal output")
	}
}

func TestCLIDefaultsAndEnvFallbacks(t *testing.T) {
	bin := buildCLI(t)

	t.Run("defaults write legal.go with package legal and const Notices", func(t *testing.T) {
		appDir := createCLIFixture(t, false)
		out, err := runCLI(t, bin, appDir, []string{"GOPACKAGE=", "GOFILE="}, "-m")
		if err != nil {
			t.Fatalf("CLI failed: %v\n%s", err, out)
		}

		data, err := os.ReadFile(filepath.Join(appDir, "legal.go"))
		if err != nil {
			t.Fatalf("expected legal.go to be created: %v", err)
		}
		got := string(data)
		if !strings.Contains(got, "package legal") {
			t.Errorf("expected package legal in legal.go")
		}
		if !strings.Contains(got, "const Notices = ") {
			t.Errorf("expected const Notices in legal.go")
		}
		if !strings.Contains(got, "CLI_NOTICE_MARKER") {
			t.Errorf("expected NOTICE content to be included by default")
		}
	})

	t.Run("respects GOPACKAGE and GOFILE environment variables", func(t *testing.T) {
		appDir := createCLIFixture(t, false)
		out, err := runCLI(t, bin, appDir, []string{"GOPACKAGE=envpkg", "GOFILE=docs.go"}, "-m")
		if err != nil {
			t.Fatalf("CLI failed: %v\n%s", err, out)
		}

		data, err := os.ReadFile(filepath.Join(appDir, "docs_notices.go"))
		if err != nil {
			t.Fatalf("expected docs_notices.go to be created: %v", err)
		}
		got := string(data)
		if !strings.Contains(got, "package envpkg") {
			t.Errorf("expected package envpkg in docs_notices.go")
		}
	})
}

func TestCLIFlags(t *testing.T) {
	bin := buildCLI(t)

	t.Run("custom -o -p -n -include-tests -skip-notices", func(t *testing.T) {
		appDir := createCLIFixture(t, false)
		outFile := filepath.Join(appDir, "custom.go")
		out, err := runCLI(t, bin, appDir, nil,
			"-o", outFile,
			"-p", "custompkg",
			"-n", "CustomVar",
			"-include-tests",
			"-skip-notices",
			"-m",
		)
		if err != nil {
			t.Fatalf("CLI failed: %v\n%s", err, out)
		}

		data, err := os.ReadFile(outFile)
		if err != nil {
			t.Fatalf("expected %s to be created: %v", outFile, err)
		}
		got := string(data)
		if !strings.Contains(got, "package custompkg") {
			t.Errorf("expected package custompkg")
		}
		if !strings.Contains(got, "const CustomVar = ") {
			t.Errorf("expected const CustomVar")
		}
		if !strings.Contains(got, "example.com/testonly") {
			t.Errorf("expected test-only dependency when -include-tests is set")
		}
		if strings.Contains(got, "CLI_NOTICE_MARKER") {
			t.Errorf("did not expect NOTICE text when -skip-notices is set")
		}
	})

	t.Run("legacy -d alias sets output file", func(t *testing.T) {
		appDir := createCLIFixture(t, false)
		outFile := filepath.Join(appDir, "legacy.go")
		out, err := runCLI(t, bin, appDir, nil, "-d", outFile, "-m")
		if err != nil {
			t.Fatalf("CLI failed: %v\n%s", err, out)
		}
		if _, err := os.Stat(outFile); err != nil {
			t.Fatalf("expected %s to be created via -d: %v", outFile, err)
		}
	})

	t.Run("-skip-no-license controls missing license error", func(t *testing.T) {
		appDir := createCLIFixture(t, true)

		if _, err := runCLI(t, bin, appDir, nil, "-o", filepath.Join(appDir, "fail.go"), "-m"); err == nil {
			t.Fatal("expected non-zero exit when dependency has no license")
		}

		outFile := filepath.Join(appDir, "ok.go")
		out, err := runCLI(t, bin, appDir, nil, "-o", outFile, "-skip-no-license", "-m")
		if err != nil {
			t.Fatalf("CLI failed with -skip-no-license: %v\n%s", err, out)
		}
		data, err := os.ReadFile(outFile)
		if err != nil {
			t.Fatalf("expected %s to be created: %v", outFile, err)
		}
		if strings.Contains(string(data), "example.com/nolicense") {
			t.Errorf("did not expect example.com/nolicense in output")
		}
	})
}
