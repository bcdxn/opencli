package validate_test

import (
	"strings"
	"testing"

	"github.com/bcdxn/opencli/spec"
	"github.com/bcdxn/opencli/validate"
)

const warningsYAML = `opencliVersion: ` + spec.SchemaVersion + `
info:
  title: Test
  binary: test
  version: 1.0.0
global:
  flags:
    - name: region
      type: string
      required: true
      default: us
    - name: token
      type: string
      required: true
commands:
  test:
    kind: group
  test run:
    flags:
      - name: port
        type: integer
        required: true
        default: 8080
      - name: host
        type: string
        default: localhost
      - name: id
        type: integer
        required: true
`

func TestWarnings_RequiredWithDefault(t *testing.T) {
	if err := validate.ValidateYAML([]byte(warningsYAML)); err != nil {
		t.Fatalf("the document must be valid, got: %v", err)
	}
	got := validate.WarningsYAML([]byte(warningsYAML))
	if len(got) != 2 {
		t.Fatalf("expected 2 warnings, got %d: %v", len(got), got)
	}
	for i, want := range []string{"global.flags[0]: flag 'region'", "command 'test run', flags[0]: flag 'port'"} {
		if !strings.Contains(got[i], want) || !strings.Contains(got[i], "required but also has a default") {
			t.Errorf("warning %d = %q, want it to contain %q", i, got[i], want)
		}
	}
}

func TestWarnings_JSON(t *testing.T) {
	data := `{"opencliVersion":"` + spec.SchemaVersion + `","info":{"title":"T","binary":"t","version":"1.0.0"},
"commands":{"t run":{"flags":[{"name":"n","type":"integer","required":true,"default":1}]}}}`
	if got := validate.WarningsJSON([]byte(data)); len(got) != 1 || !strings.Contains(got[0], "flag 'n'") {
		t.Fatalf("got %v", got)
	}
}

func TestWarnings_NoneForCleanOrUnparseableDocuments(t *testing.T) {
	clean := strings.Replace(warningsYAML, "      default: us\n", "", 1)
	clean = strings.Replace(clean, "        required: true\n        default: 8080\n", "        default: 8080\n", 1)
	if got := validate.WarningsYAML([]byte(clean)); len(got) != 0 {
		t.Errorf("expected no warnings, got %v", got)
	}
	if got := validate.WarningsYAML([]byte("not: [valid")); got != nil {
		t.Errorf("an unparseable document has no warnings, got %v", got)
	}
	if got := validate.WarningsJSON([]byte("{")); got != nil {
		t.Errorf("an unparseable document has no warnings, got %v", got)
	}
}
