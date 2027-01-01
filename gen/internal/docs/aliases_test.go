package docs_test

import (
	"strings"
	"testing"

	"github.com/bcdxn/opencli/spec"

	"github.com/bcdxn/opencli/codec"
	"github.com/bcdxn/opencli/gen"
)

func docsFor(t *testing.T, format gen.DocFormat) string {
	t.Helper()
	doc, err := codec.UnmarshalYAML([]byte(docsAliasesYAML))
	if err != nil {
		t.Fatalf("unexpected error unmarshaling doc: %v", err)
	}
	out, err := gen.Docs(doc, gen.DocsWithFormat(format))
	if err != nil {
		t.Fatalf("unexpected error generating %v docs: %v", format, err)
	}
	return string(out)
}

// Short aliases are documented as -x and long aliases as --name, in every docs format.
func TestDocs_AliasDashes(t *testing.T) {
	md := docsFor(t, gen.Markdown)
	for _, want := range []string{"##### `--verbose`, `-v`, `--loud`", "##### `--format`, `-f`, `--form`, `-k`", "`count`"} {
		if !strings.Contains(md, want) {
			t.Errorf("markdown: expected %q in:\n%s", want, md)
		}
	}

	man := docsFor(t, gen.MAN)
	for _, want := range []string{`\fB\-v\fR`, `\fB\-\-loud\fR`, `\fB\-\-form\fR`, `\fB\-k\fR`, `\fIcount\fP`} {
		if !strings.Contains(man, want) {
			t.Errorf("man: expected %q in:\n%s", want, man)
		}
	}
	if strings.Contains(man, `\fB\-loud\fR`) || strings.Contains(man, `\fB\-form\fR`) {
		t.Error("man: long aliases must be rendered with two dashes")
	}

	html := docsFor(t, gen.HTML_PAGE)
	for _, want := range []string{
		// global flag
		`id="global-flag-verbose"`, `>--verbose</code>`, `>-v</code>`, `>--loud</code>`, `href="#global-flags"`,
		// command flags
		`>-f</code>`, `>--form</code>`, `>-k</code>`, `>-e</code>`, `>--exclaim</code>`, `>count</span>`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("html: expected %q", want)
		}
	}
	if strings.Contains(html, `>-loud</code>`) || strings.Contains(html, `>-exclaim</code>`) || strings.Contains(html, `>-form</code>`) {
		t.Error("html: long aliases must be rendered with two dashes")
	}
}

const docsAliasesYAML = `opencliVersion: ` + spec.SchemaVersion + `
info:
  title: Test
  version: 1.0.0
  binary: test
global:
  flags:
    - name: verbose
      type: count
      summary: Increase verbosity
      aliases: [v, loud]
commands:
  test run [flags]:
    flags:
      - name: format
        type: string
        aliases: [f, form, k]
      - name: excl
        type: count
        aliases: [e, exclaim]
`
