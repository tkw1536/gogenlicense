// Command gogenlicense finds and formats package licenses for use in go programs.
// It is intended to comply with license requirements, but has not been vetted by a lawyer.
//
// Concretely this package generates go code that contains a single string constant which includes all legal notices.
// It also generates appropriate comments for godoc.
//
// # Quickstart
//
// gogenlicense is most commonly invoked using a 'go:generate' comment like so:
//
//	//go:generate gogenlicense -m
//
// After adding such a comment, run the 'go generate' command.
// Once a source file has been generated, your go code can make use of the generated notices.
// For example to add a legal flag that prints notices:
//
//	var legalFlag bool
//	flag.BoolVar(&legalFlag, "legal", legalFlag, "print legal notices and exit")
//	defer func() {
//		if legalFlag {
//			fmt.Println("This executable contains code from several different go packages. ")
//			fmt.Println("Some of these packages require licensing information to be made available to the end user. ")
//			fmt.Println(legal.Notices) // this references the generated constant!
//			os.Exit(0)
//		}
//	}()
//
// For a more complete example, see the source code of this command.
// The notices constant is implemented in the go.tkw01536.de/gogenlicense/v2/legal subpackage.
// The legal flag is implemented in the main package.
//
// For usage of the go generate command, see https://golang.org/pkg/cmd/go/internal/generate/.
//
// # Usage
//
// The full invocation of the command is as follows:
//
//		gogenlicense [-legal] [-help] [-o FILE] [-p PACKAGE] [-n NAME] [-include-tests] [-skip-no-license] [-require-known-license] [-use-first-license] [-skip-notices] [-m] [MODULE [MODULE...]]
//		-legal
//		  Print legal notices and exit.
//		-help
//		  Print a usage message and exit.
//		-p PACKAGE
//		  Package name of go source code file to generate.
//		  Defaults to the 'GOPACKAGE' environment variable, or to 'legal' if unset.
//		-n string
//		  Name of declaration to generate (default 'Notices')
//		-include-tests
//	 	  Include test dependencies.
//		-skip-no-license
//		  Ignore modules with no license.
//		-require-known-license
//		  Fail if a module's LICENSE file cannot be classified.
//		-use-first-license
//		  Use the highest-confidence match when multiple licenses match a LICENSE file.
//		-skip-notices
//		  Do not include notice files in output.
//		-o filename
//		  Path to write output to.
//		  Defaults to appending a suffix '_notices' to the source file pointed to by the 'GOFILE' environment variable.
//		  If 'GOFILE' is not provided, uses the filename 'legal.go'.
//		MODULE
//		  Import path of module to scan for module dependencies.
//		-m
//		  automatically find the current 'go module' containing the working directory and include it in MODULE list.
//
// # Acknowledgements
//
// This command was inspired by the https://classic.yarnpkg.com/lang/en/docs/cli/licenses/#toc-yarn-licenses-generate-disclaimer command.
// Internally this command relies on https://github.com/google/licenseclassifier (v2) for license classification.
// See also the legal subpackage for full licenses of used packages.
//
//spellchecker:words main
package main

//spellchecker:words context errors flag signal path filepath strings gogenlicense internal legal
import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"strings"

	"go.tkw01536.de/gogenlicense/v2/internal/gogenlicense"
	"go.tkw01536.de/gogenlicense/v2/legal"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	if err := run(ctx, os.Args[1:], os.Getenv, os.Getwd, os.Stdout, os.Stderr); err != nil {
		log.Fatal(err)
	}
}

type config struct {
	showLegal           bool
	outFile             string
	outPackage          string
	declarationName     string
	includeTests        bool
	skipNoLicense       bool
	requireKnownLicense bool
	useFirstLicense     bool
	skipNotices         bool
	modulePaths         []string
}

func run(ctx context.Context, args []string, getenv func(string) string, getwd func() (string, error), stdout, stderr io.Writer) error {
	cfg, err := parseFlags(args, getenv, getwd, stderr)
	if err != nil {
		return err
	}

	if cfg.showLegal {
		fmt.Fprintln(stdout, "This executable contains code from several different go packages. ")
		fmt.Fprintln(stdout, "Some of these packages require licensing information to be made available to the end user. ")
		fmt.Fprint(stdout, legal.Notices)
		return nil
	}

	if len(cfg.modulePaths) == 0 {
		return errors.New("no module paths specified; pass -m or one or more MODULE arguments")
	}

	result, err := gogenlicense.Format(ctx, gogenlicense.Options{
		ModulePaths: cfg.modulePaths,

		IncludeTests: cfg.includeTests,

		OutPackage:          cfg.outPackage,
		DeclarationName:     cfg.declarationName,
		SkipNoLicense:       cfg.skipNoLicense,
		RequireKnownLicense: cfg.requireKnownLicense,
		UseFirstLicense:     cfg.useFirstLicense,
		SkipNotices:         cfg.skipNotices,
	})
	if err != nil {
		return err
	}

	return writeFileAtomic(cfg.outFile, []byte(result), 0o644)
}

func parseFlags(args []string, getenv func(string) string, getwd func() (string, error), stderr io.Writer) (config, error) {
	fs := flag.NewFlagSet("gogenlicense", flag.ContinueOnError)
	fs.SetOutput(stderr)

	var cfg config
	var legacyOutFile string
	var flagModule bool

	fs.BoolVar(&cfg.showLegal, "legal", false, "print legal notices and exit")
	fs.StringVar(&cfg.outPackage, "p", "", "name of package to generate go file for (default '$GOPACKAGE' environment variable or 'legal')")
	fs.StringVar(&cfg.declarationName, "n", "", "Name of declaration to generate (default 'Notices')")
	fs.StringVar(&cfg.outFile, "o", "", "file to write output to (default '${basename($GOFILE)}_notices.go' or 'legal.go')")
	fs.StringVar(&legacyOutFile, "d", "", "legacy alias for -o")
	fs.BoolVar(&cfg.includeTests, "include-tests", false, "include test dependencies")
	fs.BoolVar(&cfg.skipNoLicense, "skip-no-license", false, "ignore modules with no license")
	fs.BoolVar(&cfg.requireKnownLicense, "require-known-license", false, "fail if a module's LICENSE file cannot be classified")
	fs.BoolVar(&cfg.useFirstLicense, "use-first-license", false, "use the highest-confidence match when multiple licenses match a LICENSE file")
	fs.BoolVar(&cfg.skipNotices, "skip-notices", false, "do not include notice files in output")
	fs.BoolVar(&flagModule, "m", false, "automatically use current 'go module' path as an import path")

	if err := fs.Parse(args); err != nil {
		return config{}, err
	}

	if cfg.showLegal {
		return cfg, nil
	}

	if cfg.outPackage == "" {
		cfg.outPackage = getenv("GOPACKAGE")
		if cfg.outPackage == "" {
			cfg.outPackage = "legal"
		}
	}

	if cfg.declarationName == "" {
		cfg.declarationName = "Notices"
	}

	if legacyOutFile != "" && cfg.outFile == "" {
		cfg.outFile = legacyOutFile
	}
	if cfg.outFile == "" {
		if envInFile := getenv("GOFILE"); envInFile != "" {
			cfg.outFile = strings.TrimSuffix(envInFile, filepath.Ext(envInFile)) + "_notices.go"
		} else {
			cfg.outFile = "legal.go"
		}
	}

	if flagModule {
		workdir, err := getwd()
		if err != nil {
			return config{}, err
		}
		name, err := gogenlicense.FindModulePath(workdir)
		if err != nil {
			return config{}, err
		}
		cfg.modulePaths = append(cfg.modulePaths, name)
	}

	cfg.modulePaths = append(cfg.modulePaths, fs.Args()...)
	return cfg, nil
}

// writeFileAtomic writes data to a temporary file in the same directory as path
// and renames it into place so partial writes cannot corrupt existing output.
func writeFileAtomic(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".gogenlicense-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Chmod(perm); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		return err
	}
	cleanup = false
	return nil
}
