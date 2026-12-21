# gogenlicense

![CI Status](https://github.com/tkw1536/gogenlicense/workflows/CI/badge.svg)

gogenlicense finds and formats package licenses for use in go programs.
It is intended to comply with license requirements, but has not been vetted by a lawyer.

Concretely this package generates go code that contains a single string constant which includes all legal notices.
It also generates appropriate comments for godoc.

## Quickstart

Install the command as a `go tool`:

```bash
go get -tool go.tkw01536.de/gogenlicense/v2@latest
```

gogenlicense is most commonly invoked using a 'go:generate' comment like so:

```go
//go:generate go tool gogenlicense -m
```

After adding such a comment, run the [`go generate` command](https://golang.org/pkg/cmd/go/internal/generate/).

Once a source file has been generated, your go code can make use of the generated notices.
For example to add a legal flag that prints notices:

```go
var legalFlag bool
flag.BoolVar(&legalFlag, "legal", legalFlag, "print legal notices and exit")
defer func() {
	if legalFlag {
		fmt.Println("This executable contains code from several different go packages. ")
		fmt.Println("Some of these packages require licensing information to be made available to the end user. ")
		fmt.Println(legal.Notices) // this references the generated constant!
		os.Exit(0)
	}
}()
```

For a more complete example, see the source code of [the gogenlicense command](./main.go).
The notices constant is implemented in the [go.tkw01536.de/gogenlicense/v2/legal](./legal/docs.go) subpackage.
The legal flag is implemented in the main package.

## Usage

```
gogenlicense [-legal] [-help] [-o FILE] [-p PACKAGE] [-n NAME] [-include-tests] [-skip-no-license] [-require-known-license] [-use-first-license] [-skip-notices] [-m] [MODULE [MODULE...]]
-legal
  Print legal notices and exit.
-help
  Print a usage message and exit.
-p PACKAGE
  Package name of go source code file to generate.
  Defaults to the 'GOPACKAGE' environment variable, or to 'legal' if unset.
-n string
  Name of declaration to generate (default 'Notices')
-include-tests
  Include test dependencies.
-skip-no-license
  Ignore modules with no license.
-require-known-license
  Fail if a module's LICENSE file cannot be classified.
-use-first-license
  Use the highest-confidence match when multiple licenses match a LICENSE file.
-skip-notices
  Do not include notice files in output.
-o filename
  Path to write output to.
  Defaults to appending a suffix '_notices' to the source file pointed to by the 'GOFILE' environment variable.
  If 'GOFILE' is not provided, uses the filename 'legal.go'.
MODULE
  Import path of module to scan for module dependencies.
-m
  automatically find the current 'go module' containing the working directory and include it in MODULE list.
```

## License Detection

Licenses are classified using [licenseclassifier (v2)](https://github.com/google/licenseclassifier).
When a `LICENSE` file cannot be classified or matches multiple licenses, `gogenlicense` logs a warning and includes the full license text without a license name.
Use `-require-known-license` to fail on unrecognized `LICENSE` files, or `-use-first-license` to use the highest-confidence match when multiple licenses match.
Modules with no `LICENSE` file fail unless `-skip-no-license` is passed.

## Acknowledgements

This package was inspired by the https://classic.yarnpkg.com/lang/en/docs/cli/licenses/#toc-yarn-licenses-generate-disclaimer command.
Internally the command relies on https://github.com/google/licenseclassifier (v2) for license classification.
See also the [legal subpackage](./legal/docs_notices.go) for full licenses of used packages.

## Changelog

### Version 2.2.0 (Released [Dec 21 2026](https://github.com/tkw1536/gogenlicense/releases/tag/v2.2.0))

- accept unrecognized and multi-match `LICENSE` files by default, omitting the license name (`under the following terms`)
- add `-require-known-license` and `-use-first-license` flags
- separate missing `LICENSE` file errors from unrecognized `LICENSE` files

### Version 2.1.0 (Released [Dec 20 2026](https://github.com/tkw1536/gogenlicense/releases/tag/v2.1.0))

- parse `go-import` and `go-source` meta tags with `encoding/xml` instead of regexes
- extract source URL resolution into `internal/source` with a declarative host table
- fix Codeberg pseudo-version commit URLs and subpackage major-version handling

### Version 2.0.0 (Release [Dec 20 2026](https://github.com/tkw1536/gogenlicense/releases/tag/v2.0.0))

- move CLI to module root (`go.tkw01536.de/gogenlicense/v2`) and library code to `internal/`
- replace `go-licenses/v2` with `licenseclassifier/v2` and add tests/stability fixes
- internal improvements and bugfixes

### Version 1.9.0 (Release [Aug 23 2026](https://github.com/tkw1536/gogenlicense/releases/tag/v1.9.0))

- update to go1.27
- minor internal improvements

### Version 1.8.0 (Released [Jan 26 2026](https://github.com/tkw1536/gogenlicense/releases/tag/v1.8.0))

- add support for NOTICE files

### Version 1.7.0 (Released [Jan 26 2026](https://github.com/tkw1536/gogenlicense/releases/tag/v1.7.0))

- remove date from generated code (for reproducibility)

### Version 1.6.0 (Released [Aug 14 2025](https://github.com/tkw1536/gogenlicense/releases/tag/v1.6.0))
- update to go1.25

### Version 1.5.0 (Released [Jul 9 2025](https://github.com/tkw1536/gogenlicense/releases/tag/v1.5.0))

- update import path
- make use of `go tool`

### Version 1.4.0 (Released [Apr 21 2025](https://github.com/tkw1536/gogenlicense/releases/tag/v1.4.0))

- add 'skip-no-license' argument

### Version 1.3.0 (Released [Mar 31 2025](https://github.com/tkw1536/gogenlicense/releases/tag/v1.3.0))

- switch to go-licenses v2 alpha
- update dependencies
- update to go 1.24

### Version 1.2.7 (Released [Apr 22 2024](https://github.com/tkw1536/gogenlicense/releases/tag/v1.2.7))

- use a constant declaration instead of a variable one
- update dependencies

### Version 1.2.6 (Released [Aug 19 2023](https://github.com/tkw1536/gogenlicense/releases/tag/v1.2.6))

- add 'DO NOT EDIT' comment to template
- update spellchecker template
- update to go 1.20


### Version 1.2.5 (Released [Aug 8 2023](https://github.com/tkw1536/gogenlicense/releases/tag/v1.2.5))

- add 'spellchecker:disable' comment to template
- fix typos in documentation
- update dependencies

### Version 1.2.4 (Released [Aug 15 2022](https://github.com/tkw1536/gogenlicense/releases/tag/v1.2.4))

- properly handle repositories in or under $GOROOT

### Version 1.2.3 (Released [Aug 15 2022](https://github.com/tkw1536/gogenlicense/releases/tag/v1.2.3))

- fix typo in error message

### Version 1.2.2 (Released [Apr 28 2022](https://github.com/tkw1536/gogenlicense/releases/tag/v1.2.2))

- minor dependency updates

### Version 1.2.1 (Released [Nov 18 2021](https://github.com/tkw1536/gogenlicense/releases/tag/v1.2.1))

- Bugfix: Fix using correct templates for godoc and value string

### Version 1.2.0 (Released [Nov 18 2021](https://github.com/tkw1536/gogenlicense/releases/tag/v1.2.0))

- Add lots of documentation.
- Add an '-m' flag to automatically use the current go.module
- Use '$GOPACKAGE' and '$GOFILE' as default parameters
- Update go to `1.17`
- various internal improvements

### Version 1.1.0 (Released [Feb 21 2021](https://github.com/tkw1536/gogenlicense/releases/tag/v1.1.0))

- Bugfix: Do not include modules with '.go' in the license file name

### Version 1.0.0 (Released [Dec 8 2020](https://github.com/tkw1536/gogenlicense/releases/tag/v1.0.0))

- Initial release

