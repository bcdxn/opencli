package docs_test

import (
	"strings"
	"testing"

	"github.com/bcdxn/opencli/spec"

	"github.com/bcdxn/opencli/codec"
	"github.com/bcdxn/opencli/gen"
	"github.com/bcdxn/opencli/gen/internal/testutil"
)

// Defaults are shown in plain decimal notation in every docs format, whatever Go type the decoder
// gave the number, and never as 1e+06.
func TestDocs_NumericDefaultsAreNotInExponentNotation(t *testing.T) {
	doc, err := codec.UnmarshalYAML([]byte(docsDefaultsYAML))
	if err != nil {
		t.Fatalf("unexpected error unmarshaling doc: %v", err)
	}
	for _, format := range []gen.DocFormat{gen.Markdown, gen.MAN, gen.HTML_PAGE, gen.HTML_EMBED} {
		out, err := gen.Docs(doc, gen.DocsWithFormat(format))
		if err != nil {
			t.Fatalf("%s: unexpected error: %v", format, err)
		}
		got := string(out)
		if strings.Contains(got, "e+0") {
			t.Errorf("%s: a default is shown in exponent notation", format)
		}
		testutil.RequireContains(t, string(format), got, "1000000", "2000000", "3000000", "4000000 5000000")
	}
}

const docsDefaultsYAML = `opencliVersion: ` + spec.SchemaVersion + `
info:
  title: Test
  version: 1.0.0
  binary: test
global:
  flags:
    - name: limit
      type: number
      default: 1000000
commands:
  test run [size] [flags]:
    args:
      - name: size
        type: number
        default: 2000000
    flags:
      - name: budget
        type: number
        default: 3000000
      - name: caps
        type: number
        variadic: true
        default: [4000000, 5000000]
`
