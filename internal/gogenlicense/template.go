//spellchecker:words gogenlicense
package gogenlicense

//spellchecker:words bytes embed strings text template unicode
import (
	"bytes"
	"embed"
	"fmt"
	"strings"
	"text/template"
	"unicode"
)

// generate generates gocode with the provided library and options.
func generate(libraries []library, opts Options) (string, error) {
	fmtContext := struct {
		Options

		Libraries []library

		NoticeString string
		DocString    string
	}{
		Libraries: libraries,
		Options:   opts,
	}

	var buffer bytes.Buffer
	if err := templates.ExecuteTemplate(&buffer, "notices.txt.tpl", fmtContext); err != nil {
		return "", fmt.Errorf("failed to execute 'notices.txt.tpl': %w", err)
	}
	fmtContext.NoticeString = normalizeNewlines(buffer.String())

	buffer.Reset()
	if err := templates.ExecuteTemplate(&buffer, "doc.txt.tpl", fmtContext); err != nil {
		return "", fmt.Errorf("failed to execute 'doc.txt.tpl': %w", err)
	}
	fmtContext.DocString = normalizeNewlines(buffer.String())

	buffer.Reset()
	if err := templates.ExecuteTemplate(&buffer, "notices.go.tpl", fmtContext); err != nil {
		return "", fmt.Errorf("failed to execute 'notices.go.tpl': %w", err)
	}

	return normalizeNewlines(buffer.String()), nil
}

//go:embed resources/*.tpl
var templateFS embed.FS
var templates = template.Must(template.New("").Funcs(template.FuncMap{
	// prefix adds a prefix to every line of a string.
	// prefix removes trailing newlines.
	"prefix": func(s, prefix string) (string, error) {
		buffer := &bytes.Buffer{}
		for l := range strings.SplitSeq(normalizeNewlines(s), "\n") {
			buffer.WriteString(prefix)
			buffer.WriteString(l)
			buffer.WriteString("\n")
		}
		return strings.TrimRight(buffer.String(), "\n"), nil
	},

	// asheading turns a string into a heading for godoc
	"asheading": func(s string) (string, error) {
		buffer := &bytes.Buffer{}

		lastValid := true
		for _, r := range s {
			if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
				if !lastValid {
					continue
				}
				lastValid = false
				buffer.WriteRune(' ')
				continue
			}
			lastValid = true
			buffer.WriteRune(r)
		}

		return buffer.String(), nil
	},
}).ParseFS(templateFS, "resources/*.tpl"))

var newlineReplacer = strings.NewReplacer("\r\n", "\n", "\r", "\n")

// normalizeNewlines converts CRLF and bare CR line endings to LF.
func normalizeNewlines(s string) string {
	return newlineReplacer.Replace(s)
}
