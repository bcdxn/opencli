package validate_test

import (
	"strings"
	"testing"

	"github.com/bcdxn/opencli/spec"
	"github.com/bcdxn/opencli/validate"
)

func passthroughDoc(command string) []byte {
	return []byte(`opencliVersion: ` + spec.SchemaVersion + `
info:
  title: Test CLI
  version: "1.0.0"
  binary: test
commands:
` + command)
}

// A command declares at most one passthrough, documented by a name, a summary and a description. It
// can follow positional arguments, including a variadic one.
func TestValidateYAML_CommandPassthrough(t *testing.T) {
	valid := map[string]string{
		"name only": `  test run -- <arguments>:
    passthrough:
      name: extra
`,
		"fully documented": `  test run -- <arguments>:
    passthrough:
      name: http-arguments
      summary: additional arguments for the HTTP client
      description: |
        Everything after the double dash is forwarded untouched.
`,
		"after a variadic argument": `  test run <files> -- <arguments>:
    args:
      - name: files
        variadic: true
    passthrough:
      name: extra
`,
		"extension property": `  test run -- <arguments>:
    passthrough:
      name: extra
      x-owner: platform
`,
	}
	for name, command := range valid {
		if err := validate.ValidateYAML(passthroughDoc(command)); err != nil {
			t.Errorf("%s: should validate, got: %v", name, err)
		}
	}

	invalid := map[string]struct{ command, wantErr string }{
		"no name": {`  test run -- <arguments>:
    passthrough:
      summary: forwarded
`, "name"},
		"empty name": {`  test run -- <arguments>:
    passthrough:
      name: ""
`, "minLength"},
		"unknown property": {`  test run -- <arguments>:
    passthrough:
      name: extra
      type: string
`, "type"},
		"not an object": {`  test run -- <arguments>:
    passthrough: true
`, "passthrough"},
		"on an argument (the old form)": {`  test run -- <arguments>:
    args:
      - name: extra
        passthrough: true
`, "passthrough"},
		"on a group command": {`  test {command}:
    kind: group
    passthrough:
      name: extra
`, "group command cannot have arguments or a passthrough"},
		"same name as an argument": {`  test run <extra> -- <arguments>:
    args:
      - name: extra
    passthrough:
      name: extra
`, "passthrough name 'extra' is already the name of an argument"},
	}
	for name, tt := range invalid {
		err := validate.ValidateYAML(passthroughDoc(tt.command))
		if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
			t.Errorf("%s: expected an error mentioning %q, got: %v", name, tt.wantErr, err)
		}
	}
}

func TestValidateYAML_DuplicateArgumentNames(t *testing.T) {
	err := validate.ValidateYAML(passthroughDoc(`  test run <a> <b>:
    args:
      - name: a
      - name: a
`))
	if err == nil || !strings.Contains(err.Error(), "duplicate argument name 'a'") {
		t.Fatalf("expected a duplicate argument name error, got: %v", err)
	}
}

// An empty name would become an empty field name in the generated code, so the schema rejects it for
// an argument as well as for a passthrough.
func TestValidateYAML_EmptyArgumentName(t *testing.T) {
	err := validate.ValidateYAML(passthroughDoc(`  test run <a>:
    args:
      - name: ""
`))
	if err == nil || !strings.Contains(err.Error(), "minLength") {
		t.Fatalf("expected the schema to reject an empty argument name, got: %v", err)
	}
}
