package docs_test

import (
	"strings"
	"testing"

	"github.com/bcdxn/opencli/codec"
	"github.com/bcdxn/opencli/gen"
	"github.com/bcdxn/opencli/gen/internal/testutil"
	"github.com/bcdxn/opencli/spec"
)

// Global and command flags are documented with the same facts in every format: that the flag is
// required and which alternative sources can supply it.
func TestDocs_RequiredAndAltSourcesForGlobalAndCommandFlags(t *testing.T) {
	doc, err := codec.UnmarshalYAML([]byte(docsRequiredYAML))
	if err != nil {
		t.Fatalf("unexpected error unmarshaling doc: %v", err)
	}

	cases := map[gen.DocFormat][]string{
		gen.Markdown: {
			"`string` `required`", "`integer` `required`",
			"env:$TEST_TOKEN", "env:$TEST_PORT",
		},
		gen.MAN: {
			"Type: \\fIstring\\fP, required", "Type: \\fIinteger\\fP, required",
			"env:\\fI$TEST_TOKEN\\fR", "env:\\fI$TEST_PORT\\fR",
		},
		gen.HTML_EMBED: {"TEST_TOKEN", "TEST_PORT", "global-flag-token", "required"},
	}
	for format, wants := range cases {
		out, err := gen.Docs(doc, gen.DocsWithFormat(format))
		if err != nil {
			t.Fatalf("%s: unexpected error: %v", format, err)
		}
		testutil.RequireContains(t, string(format), string(out), wants...)
	}
}

// A man page entry never starts a line with a dot (roff would read it as a macro and drop it) and
// never uses the broken `.TP` + unterminated italics form for alternative sources.
func TestDocs_ManGlobalFlagsAreNotRoffMacros(t *testing.T) {
	doc, err := codec.UnmarshalYAML([]byte(docsRequiredYAML))
	if err != nil {
		t.Fatalf("unexpected error unmarshaling doc: %v", err)
	}
	out, err := gen.Docs(doc, gen.DocsWithFormat(gen.MAN))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, bad := range []string{"\n.Type:", "\n.Default:", "\n.Required:", ".TP\\fI"} {
		if strings.Contains(string(out), bad) {
			t.Errorf("man page contains %q", bad)
		}
	}
}

// Flag names and aliases are escaped for roff in both the global and the command flag entries, so a
// literal backslash is not read as an escape sequence.
func TestDocs_ManEscapesFlagNamesAndAliases(t *testing.T) {
	doc, err := codec.UnmarshalYAML([]byte(`opencliVersion: ` + spec.SchemaVersion + `
info:
  title: Test
  version: 1.0.0
  binary: test
global:
  flags:
    - name: 'path\name'
      type: string
      aliases: ['alias\one']
commands:
  test run [flags]:
    flags:
      - name: 'cmd\flag'
        type: string
        aliases: ['cmd\alias']
`))
	if err != nil {
		t.Fatalf("unexpected error unmarshaling doc: %v", err)
	}
	out, err := gen.Docs(doc, gen.DocsWithFormat(gen.MAN))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, raw := range []string{`path\name`, `alias\one`, `cmd\flag`, `cmd\alias`} {
		if strings.Contains(string(out), raw) {
			t.Errorf("man page contains the unescaped %q", raw)
		}
	}
}

const docsRequiredYAML = `opencliVersion: ` + spec.SchemaVersion + `
info:
  title: Test
  version: 1.0.0
  binary: test
global:
  flags:
    - name: token
      type: string
      required: true
      summary: API token
      alternativeSources:
        - "$TEST_TOKEN"
commands:
  test run [flags]:
    flags:
      - name: port
        type: integer
        required: true
        alternativeSources:
          - "$TEST_PORT"
`
