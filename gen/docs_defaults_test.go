package gen

import (
	"strings"
	"testing"

	"github.com/bcdxn/opencli/codec"
	"github.com/bcdxn/opencli/spec"
)

const docsDefaultsYAML = `opencliVersion: ` + spec.SchemaVersion + `
info:
  title: Test
  version: 1.0.0
  binary: test
global:
  flags:
    - name: quiet
      type: boolean
      default: false
commands:
  test run [flags]:
    flags:
      - name: retries
        type: integer
        default: 0
      - name: prefix
        type: string
        default: ""
      - name: name
        type: string
        default: rex
      - name: nodefault
        type: string
`

// Declared zero-valued defaults (false, 0, "") are still defaults and must be documented, while a
// flag without a default must not get one.
func TestDocs_ZeroValuedDefaultsAreDocumented(t *testing.T) {
	doc, err := codec.UnmarshalYAML([]byte(docsDefaultsYAML))
	if err != nil {
		t.Fatalf("unexpected error unmarshaling doc: %v", err)
	}

	docsOf := func(format DocFormat) string {
		out, err := Docs(doc, DocsWithFormat(format))
		if err != nil {
			t.Fatalf("unexpected error generating %v docs: %v", format, err)
		}
		return string(out)
	}

	cases := map[DocFormat]struct {
		wants []string
		count int // how many default markers the document should contain
		mark  string
	}{
		Markdown: {
			wants: []string{"`default:false`", "`default:0`", "`default:`", "`default:rex`"},
			mark:  "`default:",
			count: 4,
		},
		MAN: {
			wants: []string{`Default: \fBfalse\fR`, `Default: \fB0\fR`, `Default: \fB\fR`, `Default: \fBrex\fR`},
			mark:  `Default: \fB`,
			count: 4,
		},
		HTML_PAGE: {
			wants: []string{"default: false<", "default: 0<", "default: <", "default: rex<"},
			mark:  "default: ",
			count: 4,
		},
	}
	for format, c := range cases {
		t.Run(string(format), func(t *testing.T) {
			out := docsOf(format)
			for _, want := range c.wants {
				if !strings.Contains(out, want) {
					t.Errorf("expected %q in:\n%s", want, out)
				}
			}
			if got := strings.Count(out, c.mark); got != c.count {
				t.Errorf("expected %d default markers (one per flag with a default), got %d", c.count, got)
			}
		})
	}
}
