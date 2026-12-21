//spellchecker:words source
package source

//spellchecker:words strings golang module
import (
	"strings"

	"golang.org/x/mod/module"
)

// hostRule declaratively describes how to synthesize a go-source SourceMeta
// for a known hosting provider.
type hostRule struct {
	// pattern is a slash-separated module path pattern using {name} placeholders,
	// e.g. "github.com/{org}/{repo}" or "golang.org/x/{repo}".
	pattern string

	// fileTmpl is a go-source FileTemplate. Placeholders captured by pattern and
	// {ref} are expanded immediately; go-source path placeholders ({/dir}, {dir/},
	// {dir}, {file}) are left for SourceMeta.FileURL to expand.
	fileTmpl string

	// transformRef optionally rewrites {ref} for providers whose URL paths differ
	// by ref kind (such as Codeberg/Forgejo/Gitea).
	transformRef func(ref, version string, isPseudo bool) string
}

var hostRules = []hostRule{
	{
		pattern:  "github.com/{org}/{repo}",
		fileTmpl: "https://github.com/{org}/{repo}/blob/{ref}{/dir}/{file}",
	},
	{
		pattern:  "gitlab.com/{org}/{repo}",
		fileTmpl: "https://gitlab.com/{org}/{repo}/-/blob/{ref}{/dir}/{file}",
	},
	{
		pattern:  "bitbucket.org/{org}/{repo}",
		fileTmpl: "https://bitbucket.org/{org}/{repo}/src/{ref}{/dir}/{file}",
	},
	{
		pattern:      "codeberg.org/{org}/{repo}",
		fileTmpl:     "https://codeberg.org/{org}/{repo}/src/{ref}{/dir}/{file}",
		transformRef: giteaTransformRef,
	},
	{
		pattern:  "golang.org/x/{repo}",
		fileTmpl: "https://cs.opensource.google/go/x/{repo}/+/{ref}:{dir/}{file}",
	},
}

func giteaTransformRef(ref, version string, isPseudo bool) string {
	switch {
	case version == "":
		return "branch/HEAD"
	case isPseudo:
		return "commit/" + ref
	default:
		return "tag/" + ref
	}
}

// providerSourceMeta synthesizes a SourceMeta for well-known hosting providers
// so all file/directory URL assembly goes through SourceMeta.FileURL.
func providerSourceMeta(modPath, version string) *SourceMeta {
	ref, isPseudo := resolveRef(version)

	if rest, ok := strings.CutPrefix(modPath, "gopkg.in/"); ok {
		return gopkgInSourceMeta(modPath, strings.Split(rest, "/"), ref)
	}

	for _, rule := range hostRules {
		prefix, pairs, ok := matchPattern(rule.pattern, modPath)
		if !ok {
			continue
		}

		ruleRef := ref
		if rule.transformRef != nil {
			ruleRef = rule.transformRef(ref, version, isPseudo)
		}
		pairs = append(pairs, "{ref}", ruleRef)

		return &SourceMeta{
			Prefix:       prefix,
			FileTemplate: strings.NewReplacer(pairs...).Replace(rule.fileTmpl),
		}
	}

	return nil
}

// matchPattern matches modPath against a slash-separated pattern containing
// {name} segment placeholders. On a match it returns the matched path prefix
// and alternating placeholder/value pairs suitable for strings.NewReplacer.
func matchPattern(pattern, modPath string) (prefix string, pairs []string, ok bool) {
	patParts := strings.Split(pattern, "/")
	pathParts := strings.Split(modPath, "/")
	if len(pathParts) < len(patParts) {
		return "", nil, false
	}

	for i, pat := range patParts {
		seg := pathParts[i]
		if seg == "" {
			return "", nil, false
		}
		if strings.HasPrefix(pat, "{") && strings.HasSuffix(pat, "}") && len(pat) > 2 {
			pairs = append(pairs, pat, seg)
			continue
		}
		if pat != seg {
			return "", nil, false
		}
	}

	return strings.Join(pathParts[:len(patParts)], "/"), pairs, true
}

func resolveRef(version string) (ref string, isPseudo bool) {
	if version == "" {
		return "HEAD", false
	}
	if module.IsPseudoVersion(version) {
		if rev, err := module.PseudoVersionRev(version); err == nil {
			return rev, true
		}
	}
	return version, false
}

func gopkgInSourceMeta(modPath string, rest []string, ref string) *SourceMeta {
	var repo string
	switch len(rest) {
	case 1:
		name, _, ok := strings.Cut(rest[0], ".v")
		if !ok || name == "" {
			return nil
		}
		repo = "github.com/go-" + name + "/" + name
	case 2:
		name, _, ok := strings.Cut(rest[1], ".v")
		if !ok || name == "" {
			return nil
		}
		repo = "github.com/" + rest[0] + "/" + name
	default:
		return nil
	}
	return &SourceMeta{
		Prefix:       modPath,
		FileTemplate: "https://" + repo + "/blob/" + ref + "{/dir}/{file}",
	}
}

func stripMajorVersion(sub string) string {
	if sub == "" {
		return ""
	}
	// Prepend a dummy segment so module.SplitPathVersion treats "/v2" as a suffix.
	if prefix, _, ok := module.SplitPathVersion("x/" + sub); ok {
		return strings.TrimPrefix(strings.TrimPrefix(prefix, "x"), "/")
	}
	return sub
}
