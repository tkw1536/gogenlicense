package fileurl_test

import (
	"io"
	"net/http"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/google/go-licenses/v2/licenses"
	"go.tkw01536.de/gogenlicense/internal/fileurl"
)

// spellchecker: words gogenlicense

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestFileURLNilLibrary(t *testing.T) {
	_, err := fileurl.FileURL(nil, t.Context(), &http.Client{}, "")
	if err == nil {
		t.Fatal("expected error for nil *licenses.Library, got nil")
	}
	if !strings.Contains(err.Error(), "library is nil") {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestFileURLNilClient(t *testing.T) {
	_, err := fileurl.FileURL(nil, t.Context(), nil, "")
	if err == nil {
		t.Fatal("expected error for nil *licenses.Library, got nil")
	}
	if !strings.Contains(err.Error(), "library is nil") {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestFileURLUsesInjectedClient(t *testing.T) {
	var called bool
	var requestedURL string

	client := &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			called = true
			requestedURL = req.URL.String()
			body := `<!DOCTYPE html><html><head>
				<meta name="go-import" content="vanity.invalid/custom git https://github.com/org/custom.git">
			</head></html>`
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     make(http.Header),
				Body:       io.NopCloser(strings.NewReader(body)),
				Request:    req,
			}, nil
		}),
	}

	modDir := t.TempDir()
	lib := &licenses.Library{
		LicenseFile: filepath.Join(modDir, "LICENSE"),
	}

	// Set the unexported module field so we can exercise (*licenses.Library).FileURL
	// without invoking the Go toolchain or hitting the network.
	modField := reflect.ValueOf(lib).Elem().FieldByName("module")
	if !modField.IsValid() {
		t.Fatal("licenses.Library no longer has a module field")
	}
	modPtr := &licenses.Module{
		Path:    "vanity.invalid/custom",
		Version: "v1.2.3",
		Dir:     modDir,
	}
	reflect.NewAt(modField.Type(), modField.Addr().UnsafePointer()).Elem().Set(reflect.ValueOf(modPtr))

	got, err := fileurl.FileURL(lib, t.Context(), client, lib.LicenseFile)
	if !called {
		t.Fatal("expected injected http.Client transport to be called, but it was not")
	}
	if err != nil {
		t.Fatalf("FileURL() unexpected error (requested %s): %v", requestedURL, err)
	}
	if got == "" {
		t.Fatal("FileURL() returned empty URL")
	}
	if !strings.Contains(got, "LICENSE") {
		t.Errorf("FileURL() = %q, expected it to contain LICENSE", got)
	}
}
