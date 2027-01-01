package docs_test

import (
	"testing"

	"github.com/bcdxn/opencli/spec"

	"github.com/bcdxn/opencli/codec"
	"github.com/bcdxn/opencli/gen"
	"github.com/bcdxn/opencli/gen/internal/testutil"
)

// An exit code is documented by its category, or by its name followed by the category when it has one.
func TestDocs_ExitCodesShowNameAndCategory(t *testing.T) {
	doc, err := codec.UnmarshalYAML([]byte(docsExitCodesYAML))
	if err != nil {
		t.Fatalf("unexpected error unmarshaling doc: %v", err)
	}
	cases := map[gen.DocFormat][]string{
		gen.Markdown: {"- `0` `OK` - fine", "- `2` `BAD_USER_INPUT_ERROR` - bad input", "- `78` `INVALID_CONFIG` (`BAD_USER_INPUT_ERROR`) - bad config"},
		gen.MAN:      {"(INVALID_CONFIG, BAD_USER_INPUT_ERROR)", "(OK)"},
		// The embed bundle carries the markup inside a JS string, so only the visible text is checked.
		gen.HTML_EMBED: {"INVALID_CONFIG (BAD_USER_INPUT_ERROR)"},
	}
	for format, wants := range cases {
		out, err := gen.Docs(doc, gen.DocsWithFormat(format))
		if err != nil {
			t.Fatalf("%s: unexpected error: %v", format, err)
		}
		testutil.RequireContains(t, string(format), string(out), wants...)
	}
}

// An argument's default is documented in every format.
func TestDocs_ArgumentDefault(t *testing.T) {
	doc, err := codec.UnmarshalYAML([]byte(docsArgDefaultYAML))
	if err != nil {
		t.Fatalf("unexpected error unmarshaling doc: %v", err)
	}
	cases := map[gen.DocFormat][]string{
		gen.Markdown:   {"`string` `default:./x.json`"},
		gen.MAN:        {"Default: \\fB\\./x.json\\fR"},
		gen.HTML_EMBED: {"default: ./x.json"},
	}
	for format, wants := range cases {
		out, err := gen.Docs(doc, gen.DocsWithFormat(format))
		if err != nil {
			t.Fatalf("%s: unexpected error: %v", format, err)
		}
		testutil.RequireContains(t, string(format), string(out), wants...)
	}
}

const docsExitCodesYAML = `opencliVersion: ` + spec.SchemaVersion + `
info:
  title: Test
  version: 1.0.0
  binary: test
global:
  exitCodes:
    - code: 0
      category: OK
      summary: fine
    - code: 2
      category: BAD_USER_INPUT_ERROR
      summary: bad input
    - code: 78
      category: BAD_USER_INPUT_ERROR
      name: INVALID_CONFIG
      summary: bad config
commands:
  test run:
    summary: run
`

const docsArgDefaultYAML = `opencliVersion: ` + spec.SchemaVersion + `
info:
  title: Test
  version: 1.0.0
  binary: test
commands:
  test run:
    summary: run
    args:
      - name: path
        summary: where
        default: ./x.json
`
