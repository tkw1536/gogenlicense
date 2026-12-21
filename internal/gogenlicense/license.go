//spellchecker:words gogenlicense
package gogenlicense

//spellchecker:words context format token
import (
	"context"
	"fmt"
	"go/format"
	"go/token"
)

// Options are options for the Format function.
type Options struct {
	// When set to true, ignore libraries with no license
	SkipNoLicense bool

	// When set to true, fail if a LICENSE file cannot be classified.
	// By default, unrecognized license files are included without a license name.
	RequireKnownLicense bool

	// When set to true, use the highest-confidence license name when multiple
	// licenses match a single LICENSE file. By default, the license name is
	// omitted when multiple licenses match.
	UseFirstLicense bool

	// When set to true, do not include notice files in output
	SkipNotices bool

	// ModulePaths are go import paths to generate license information for.
	ModulePaths []string

	// By default the root modules are not used.
	// When set to true, include them.
	IncludeRoots bool

	// Should test sources be included?
	IncludeTests bool

	// Name of the package to output
	OutPackage string

	// Name of the declaration
	DeclarationName string
}

// Format formats licenses according to options
func Format(ctx context.Context, options Options) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if !token.IsIdentifier(options.OutPackage) || token.IsKeyword(options.OutPackage) {
		return "", fmt.Errorf("invalid package name %q", options.OutPackage)
	}
	if !token.IsIdentifier(options.DeclarationName) || token.IsKeyword(options.DeclarationName) {
		return "", fmt.Errorf("invalid declaration name %q", options.DeclarationName)
	}
	libs, err := find(ctx, options)
	if err != nil {
		return "", err
	}
	src, err := generate(libs, options)
	if err != nil {
		return "", err
	}
	return gofmt(src)
}

// gofmt formats code in the standard go fmt style.
func gofmt(code string) (string, error) {
	bytes, err := format.Source([]byte(code))
	if err != nil {
		return "", fmt.Errorf("error running gofmt: %w", err)
	}
	return string(bytes), nil
}
