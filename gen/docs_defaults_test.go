package gen

import (
	"strings"
	"testing"

	"github.com/bcdxn/opencli/codec"
	"github.com/bcdxn/opencli/spec"
)

func TestDocDefault(t *testing.T) {
	tests := []struct {
		in   any
		want string
	}{
		{"rex", "rex"},
		{int64(5), "5"},
		{float64(1000000), "1000000"}, // never 1e+06
		{2.5, "2.5"},
		{true, "true"},
		{[]string{"a", "b"}, "[a b]"},
		{[]float64{1000000, 2.5}, "[1000000 2.5]"},
		{[]int64{}, "[]"},
	}
	for _, tt := range tests {
		if got := docDefault(tt.in); got != tt.want {
			t.Errorf("docDefault(%#v) = %q, want %q", tt.in, got, tt.want)
		}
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

// Defaults are shown in plain decimal notation in every docs format, whatever Go type the decoder
// gave the number, and never as 1e+06.
func TestDocs_NumericDefaultsAreNotInExponentNotation(t *testing.T) {
	doc, err := codec.UnmarshalYAML([]byte(docsDefaultsYAML))
	if err != nil {
		t.Fatalf("unexpected error unmarshaling doc: %v", err)
	}
	for _, format := range []DocFormat{Markdown, MAN, HTML_PAGE, HTML_EMBED} {
		out, err := Docs(doc, DocsWithFormat(format))
		if err != nil {
			t.Fatalf("%s: unexpected error: %v", format, err)
		}
		got := string(out)
		if strings.Contains(got, "e+0") {
			t.Errorf("%s: a default is shown in exponent notation", format)
		}
		requireContains(t, string(format), got, "1000000", "2000000", "3000000", "4000000 5000000")
	}
}
