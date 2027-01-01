package validate_test

import (
	_ "embed"
	"strings"
	"testing"

	"github.com/bcdxn/opencli/spec"
	"github.com/bcdxn/opencli/validate"
)

//go:generate mkdir -p out
//go:generate cp -r ../examples/petstore-cli.ocs.json ./out/petstore-cli.ocs.json
//go:generate cp -r ../examples/petstore-cli.ocs.yaml ./out/petstore-cli.ocs.yaml
//go:generate cp -r ../examples/pleasantries-cli.ocs.yaml ./out/pleasantries-cli.ocs.yaml

//go:embed out/petstore-cli.ocs.yaml
var petstoreYAML []byte

//go:embed out/petstore-cli.ocs.json
var petstoreJSON []byte

//go:embed out/pleasantries-cli.ocs.yaml
var pleasantriesYAML []byte

func TestValidateJSON(t *testing.T) {
	err := validate.ValidateJSON(petstoreJSON)
	if err != nil {
		t.Fatalf("should have validated successfully but found err: %v", err)
	}
}

func TestValidateYAML(t *testing.T) {
	err := validate.ValidateYAML(petstoreYAML)
	if err != nil {
		t.Fatalf("should have validated successfully but found err: %v", err)
	}

	err = validate.ValidateYAML(pleasantriesYAML)
	if err != nil {
		t.Fatalf("should have validated successfully but found err: %v", err)
	}
}

func TestValidateJSON_InvalidJSON(t *testing.T) {
	err := validate.ValidateJSON([]byte("{"))
	if err == nil {
		t.Fatal("expected error for invalid json")
	}
	if !strings.Contains(err.Error(), "error unmarshalling document") {
		t.Fatalf("expected unmarshal error, got: %v", err)
	}
}

func TestValidateYAML_LogicalValidationErrors(t *testing.T) {
	tests := []struct {
		name    string
		input   []byte
		wantErr string
	}{
		{
			name: "group command with flags",
			input: replaceOnce(t, petstoreYAML,
				"  petstore {command} <arguments> [flags]:\n    kind: group",
				"  petstore {command} <arguments> [flags]:\n    kind: group\n    flags:\n    - name: quiet\n      type: boolean"),
			wantErr: "group command cannot have flags",
		},
		{
			name: "required positional arg after optional",
			input: replaceOnce(t, petstoreYAML,
				"    - name: path-to-user-body\n      type: string\n      summary: The path to a JSON file containing the user payload\n      required: false\n    flags:",
				"    - name: path-to-user-body\n      type: string\n      summary: The path to a JSON file containing the user payload\n      required: false\n    - name: user-id\n      type: string\n      summary: A required user id\n      required: true\n    flags:"),
			wantErr: "required positional argument 'user-id' cannot come after optional arguments",
		},
		{
			name: "arg minItems without variadic",
			input: replaceOnce(t, pleasantriesYAML,
				"      - name: \"name\"\n        summary: \"A name to include in the greeting\"\n        required: true\n        type: \"string\"",
				"      - name: \"name\"\n        summary: \"A name to include in the greeting\"\n        required: true\n        type: \"string\"\n        minItems: 1"),
			// the JSON Schema rejects minItems/maxItems without variadic before the logical pass runs
			wantErr: "args/0/minItems",
		},
		{
			name: "duplicate flag alias",
			input: replaceOnce(t, pleasantriesYAML,
				"    examples:",
				"      - name: \"lang\"\n        aliases:\n          - \"language\"\n        summary: \"Duplicate alias\"\n        type: \"string\"\n    examples:"),
			wantErr: "duplicate flag alias 'language'",
		},
		{
			name: "file source without global config",
			input: replaceOnce(t, pleasantriesYAML,
				"        default: \"english\"",
				"        default: \"english\"\n        alternativeSources:\n          - \"$.greet.language\""),
			wantErr: "references a config path source but no config files are defined in global.config",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validate.ValidateYAML(tt.input)
			if err == nil {
				t.Fatal("expected validation error but got nil")
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected error containing %q, got: %v", tt.wantErr, err)
			}
		})
	}
}

func replaceOnce(t *testing.T, input []byte, old, new string) []byte {
	t.Helper()
	original := string(input)
	updated := strings.Replace(original, old, new, 1)
	if updated == original {
		t.Fatalf("failed to apply test mutation; snippet not found: %q", old)
	}
	return []byte(updated)
}

func TestValidateYAML_InvalidYAML(t *testing.T) {
	err := validate.ValidateYAML([]byte(":\n  -\n    "))
	if err == nil {
		t.Fatal("expected error for invalid yaml")
	}
}

func TestValidationError_PathFormatting(t *testing.T) {
	err := validate.ValidateYAML(replaceOnce(t, petstoreYAML,
		"  petstore {command} <arguments> [flags]:\n    kind: group",
		"  petstore {command} <arguments> [flags]:\n    kind: group\n    flags:\n    - name: quiet\n      type: boolean"))
	if err == nil {
		t.Fatal("expected validation error")
	}
	// Error should include path info
	if !strings.Contains(err.Error(), "petstore") {
		t.Fatalf("expected error to contain command path, got: %v", err)
	}
}

func TestValidateYAML_DuplicateFlagNames(t *testing.T) {
	yaml := `opencliVersion: ` + spec.SchemaVersion + `
info:
  title: Test CLI
  version: "1.0.0"
  binary: test
commands:
  test [flags]:
    flags:
      - name: foo
        type: string
      - name: foo
        type: string`
	err := validate.ValidateYAML([]byte(yaml))
	if err == nil {
		t.Fatal("expected validation error")
	}
	if !strings.Contains(err.Error(), "duplicate flag name 'foo'") {
		t.Fatalf("expected duplicate flag name error, got: %v", err)
	}
}

func TestValidateYAML_GroupCommandWithArgs(t *testing.T) {
	err := validate.ValidateYAML(replaceOnce(t, petstoreYAML,
		"  petstore {command} <arguments> [flags]:\n    kind: group",
		"  petstore {command} <arguments> [flags]:\n    kind: group\n    args:\n    - name: foo\n      type: string"))
	if err == nil {
		t.Fatal("expected validation error")
	}
	if !strings.Contains(err.Error(), "group command cannot have arguments") {
		t.Fatalf("expected group command with args error, got: %v", err)
	}
}

func TestValidateYAML_ArgMaxItemsWithoutVariadic(t *testing.T) {
	err := validate.ValidateYAML(replaceOnce(t, pleasantriesYAML,
		"      - name: \"name\"\n        summary: \"A name to include in the greeting\"\n        required: true\n        type: \"string\"",
		"      - name: \"name\"\n        summary: \"A name to include in the greeting\"\n        required: true\n        type: \"string\"\n        maxItems: 5"))
	if err == nil {
		t.Fatal("expected validation error")
	}
	if !strings.Contains(err.Error(), "args/0/maxItems") {
		t.Fatalf("expected the schema to reject maxItems without variadic, got: %v", err)
	}
}

func TestValidateYAML_MinItemsGreaterThanMaxItems(t *testing.T) {
	err := validate.ValidateYAML(replaceOnce(t, petstoreYAML,
		"      summary: The tags to filter pets by\n      description: |",
		"      summary: The tags to filter pets by\n      minItems: 10\n      maxItems: 5\n      description: |"))
	if err == nil {
		t.Fatal("expected validation error")
	}
	if !strings.Contains(err.Error(), "minItems (10) greater than maxItems (5)") {
		t.Fatalf("expected minItems > maxItems error, got: %v", err)
	}
}

func TestValidateYAML_DuplicateFlagAliasAcrossFlags(t *testing.T) {
	err := validate.ValidateYAML(replaceOnce(t, pleasantriesYAML,
		"    examples:",
		"      - name: \"other\"\n        aliases:\n          - \"language\"\n        type: \"string\"\n    examples:"))
	if err == nil {
		t.Fatal("expected validation error")
	}
	if !strings.Contains(err.Error(), "duplicate flag alias 'language'") {
		t.Fatalf("expected duplicate alias across flags error, got: %v", err)
	}
}

func TestValidateYAML_FlagMinMaxItemsWithoutVariadic(t *testing.T) {
	for _, field := range []string{"minItems: 1", "maxItems: 3"} {
		t.Run(field, func(t *testing.T) {
			// the JSON Schema rejects minItems/maxItems without variadic before the logical pass runs
			err := validate.ValidateYAML(countFlagYAMLWith("string", "        "+field))
			if err == nil {
				t.Fatalf("expected %q on a non-variadic flag to be rejected", field)
			}
			if !strings.Contains(err.Error(), "flags/0/"+strings.Split(field, ":")[0]) {
				t.Fatalf("expected error to point at the flag's %s, got: %v", field, err)
			}
		})
	}

	// the same properties are fine on a variadic flag
	if err := validate.ValidateYAML(countFlagYAMLWith("string", "        variadic: true\n        minItems: 1\n        maxItems: 3")); err != nil {
		t.Fatalf("variadic flag with minItems/maxItems should validate, got: %v", err)
	}
}

func TestValidateYAML_FlagMinItemsGreaterThanMaxItems(t *testing.T) {
	err := validate.ValidateYAML(replaceOnce(t, pleasantriesYAML,
		"      - name: \"name\"\n        summary: \"A name to include in the greeting\"\n        required: true\n        type: \"string\"",
		"      - name: \"name\"\n        summary: \"A name to include in the greeting\"\n        required: true\n        type: \"string\"\n        variadic: true\n        minItems: 5\n        maxItems: 2"))
	if err == nil {
		t.Fatal("expected validation error")
	}
	if !strings.Contains(err.Error(), "minItems (5) greater than maxItems (2)") {
		t.Fatalf("expected flag minItems > maxItems error, got: %v", err)
	}
}

func TestValidateJSON_InvalidSchema(t *testing.T) {
	err := validate.ValidateJSON([]byte(`{"opencliVersion":"1.0.0"}`))
	if err == nil {
		t.Fatal("expected schema validation error")
	}
}

func TestValidateYAML_SchemaValidationErrorFormatting(t *testing.T) {
	// Invalid schema produces a schemaValidationError which uses writeSchemaError
	err := validate.ValidateYAML([]byte("opencliVersion: " + spec.SchemaVersion))
	if err == nil {
		t.Fatal("expected schema validation error")
	}
	// The Error() method should produce formatted output with "-" prefix from writeSchemaError
	if !strings.Contains(err.Error(), "-") {
		t.Fatalf("expected formatted schema error with '-' prefix, got: %v", err)
	}
}

func TestValidateJSON_UnmarshalError(t *testing.T) {
	err := validate.ValidateJSON([]byte(`{invalid json`))
	if err == nil {
		t.Fatal("expected error for invalid JSON")
	}
	if !strings.Contains(err.Error(), "error unmarshalling document") {
		t.Fatalf("expected unmarshal error message, got: %v", err)
	}
}

// TestValidateYAML_RequiredVariadicFlag ensures a flag may be both required and
// variadic (must be supplied at least once, accepts multiple values). See
// https://github.com/bcdxn/opencli/issues/20.
func TestValidateYAML_RequiredVariadicFlag(t *testing.T) {
	input := replaceOnce(t, petstoreYAML,
		"      variadic: true",
		"      variadic: true\n      required: true")
	if err := validate.ValidateYAML(input); err != nil {
		t.Fatalf("required variadic flag should validate, got: %v", err)
	}
}

const countFlagDoc = `opencliVersion: ` + "%VERSION%" + `
info:
  title: Test CLI
  version: "1.0.0"
  binary: test
commands:
  test [flags]:
    flags:
      - name: verbose
        type: count
%EXTRA%`

func countFlagYAML(extra string) []byte {
	out := strings.Replace(countFlagDoc, "%VERSION%", spec.SchemaVersion, 1)
	return []byte(strings.Replace(out, "%EXTRA%", extra, 1))
}

// countFlagYAMLWith renders a document whose `verbose` flag has the given type and extra properties.
func countFlagYAMLWith(typ, extra string) []byte {
	return []byte(strings.Replace(string(countFlagYAML(extra)), "type: count", "type: "+typ, 1))
}

func TestValidateYAML_CountFlag(t *testing.T) {
	if err := validate.ValidateYAML(countFlagYAML("        aliases:\n          - v\n        variadic: false")); err != nil {
		t.Fatalf("count flag should validate, got: %v", err)
	}
}

func TestValidateJSON_CountFlag(t *testing.T) {
	doc := `{"opencliVersion":"` + spec.SchemaVersion + `","info":{"title":"t","binary":"test","version":"1"},` +
		`"commands":{"test [flags]":{"flags":[{"name":"verbose","type":"count"}]}}}`
	if err := validate.ValidateJSON([]byte(doc)); err != nil {
		t.Fatalf("count flag should validate, got: %v", err)
	}
}

func TestValidateYAML_CountFlagInvalidCombinations(t *testing.T) {
	tests := []struct {
		name  string
		extra string
	}{
		{"variadic", "        variadic: true"},
		{"choices", "        choices:\n          - value: 1"},
		{"minItems", "        minItems: 1"},
		{"maxItems", "        maxItems: 3"},
		{"default", "        default: 2"},
		{"alternativeSources", "        alternativeSources:\n          - $VERBOSE"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := validate.ValidateYAML(countFlagYAML(tt.extra)); err == nil {
				t.Fatalf("expected count flag with %s to be rejected", tt.name)
			}
		})
	}
}

func TestValidateYAML_CountArgumentRejected(t *testing.T) {
	doc := `opencliVersion: ` + spec.SchemaVersion + `
info:
  title: Test CLI
  version: "1.0.0"
  binary: test
commands:
  test <name>:
    args:
      - name: name
        type: count`
	if err := validate.ValidateYAML([]byte(doc)); err == nil {
		t.Fatal("expected count argument type to be rejected")
	}
}

func flagAliasYAML(aliases string) []byte {
	return []byte(`opencliVersion: ` + spec.SchemaVersion + `
info:
  title: Test CLI
  version: "1.0.0"
  binary: test
commands:
  test [flags]:
    flags:
      - name: verbose
        type: boolean
        aliases: ` + aliases)
}

func TestValidateYAML_FlagAliasPattern(t *testing.T) {
	valid := []string{`["v"]`, `["v", "V"]`, `["v", "verb", "loud-mode", "loud_mode"]`, `["1"]`, `["v2"]`, `["_v"]`}
	for _, aliases := range valid {
		if err := validate.ValidateYAML(flagAliasYAML(aliases)); err != nil {
			t.Errorf("aliases %s should validate, got: %v", aliases, err)
		}
	}

	invalid := []string{
		`["-v"]`,        // leading dash (short form)
		`["--verbose"]`, // leading dashes (long form)
		`[""]`,          // empty
		`["v v"]`,       // whitespace
		`["-"]`,         // dash only
		`["é"]`,         // non-ASCII
		`["v=1"]`,       // illegal character
		`["v", "v"]`,    // duplicate
	}
	for _, aliases := range invalid {
		if err := validate.ValidateYAML(flagAliasYAML(aliases)); err == nil {
			t.Errorf("aliases %s should be rejected", aliases)
		}
	}
}

func globalFlagClashYAML(commandFlags string) []byte {
	return []byte(`opencliVersion: ` + spec.SchemaVersion + `
info:
  title: Test CLI
  version: "1.0.0"
  binary: test
global:
  flags:
    - name: verbose
      type: count
      aliases: [v, loud]
commands:
  test [flags]:
    flags:
` + commandFlags)
}

// Global flags are available on every command, so a command may not reuse their names or aliases.
func TestValidateYAML_GlobalFlagClashes(t *testing.T) {
	tests := []struct {
		name    string
		flags   string
		wantErr string
	}{
		{"same name", "      - name: verbose\n        type: boolean", "flag name 'verbose' conflicts with global flag 'verbose'"},
		{"name equals global alias", "      - name: loud\n        type: boolean", "flag name 'loud' conflicts with global flag 'verbose'"},
		{"short alias equals global short alias", "      - name: output\n        type: string\n        aliases: [v]", "flag alias 'v' conflicts with global flag 'verbose'"},
		{"long alias equals global long alias", "      - name: output\n        type: string\n        aliases: [o, loud]", "flag alias 'loud' conflicts with global flag 'verbose'"},
		{"alias equals global name", "      - name: output\n        type: string\n        aliases: [verbose]", "flag alias 'verbose' conflicts with global flag 'verbose'"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validate.ValidateYAML(globalFlagClashYAML(tt.flags))
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected error containing %q, got: %v", tt.wantErr, err)
			}
		})
	}

	// Distinct names and aliases are fine.
	ok := "      - name: output\n        type: string\n        aliases: [o, out]"
	if err := validate.ValidateYAML(globalFlagClashYAML(ok)); err != nil {
		t.Fatalf("non-clashing flags should validate, got: %v", err)
	}
}

func TestValidateYAML_DuplicateGlobalFlags(t *testing.T) {
	doc := `opencliVersion: ` + spec.SchemaVersion + `
info:
  title: Test CLI
  version: "1.0.0"
  binary: test
global:
  flags:
    - name: verbose
      type: count
      aliases: [v]
    - name: version-info
      type: boolean
      aliases: [v]
commands:
  test:
    summary: x`
	err := validate.ValidateYAML([]byte(doc))
	if err == nil || !strings.Contains(err.Error(), "duplicate flag alias 'v'") {
		t.Fatalf("expected duplicate global alias error, got: %v", err)
	}
}

func argsYAML(args string) []byte {
	return []byte(`opencliVersion: ` + spec.SchemaVersion + `
info:
  title: Test CLI
  version: "1.0.0"
  binary: test
commands:
  test <args>:
    args:
` + args)
}

func TestValidateYAML_VariadicArgumentRules(t *testing.T) {
	tests := []struct {
		name    string
		args    string
		wantErr string
	}{
		{"variadic last", "      - name: a\n        type: string\n      - name: rest\n        type: string\n        variadic: true", ""},
		{"variadic only", "      - name: rest\n        type: string\n        variadic: true", ""},
		{"variadic not last", "      - name: rest\n        type: string\n        variadic: true\n      - name: b\n        type: string", "variadic argument 'rest' must be the last positional argument"},
		{"two variadics", "      - name: one\n        type: string\n        variadic: true\n      - name: two\n        type: string\n        variadic: true", "only one variadic argument may be declared"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validate.ValidateYAML(argsYAML(tt.args))
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("expected no error, got: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected error containing %q, got: %v", tt.wantErr, err)
			}
		})
	}
}

// Properties the schema forbids by conditional rules are reported in plain words instead of the
// validator's generic "false schema".
func TestValidateYAML_ConditionalRuleMessages(t *testing.T) {
	tests := []struct {
		name  string
		input []byte
		want  string
	}{
		{"flag minItems", countFlagYAMLWith("string", "        minItems: 1"), "'minItems' is only allowed when 'variadic' is true"},
		{"flag maxItems", countFlagYAMLWith("string", "        maxItems: 2"), "'maxItems' is only allowed when 'variadic' is true"},
		{"count default", countFlagYAML("        default: 2"), "'default' is not allowed on a 'count' flag"},
		{"count choices", countFlagYAML("        choices:\n          - value: 1"), "'choices' is not allowed on a 'count' flag"},
		{"count alternativeSources", countFlagYAML("        alternativeSources:\n          - $V"), "'alternativeSources' is not allowed on a 'count' flag"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validate.ValidateYAML(tt.input)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("expected error containing %q, got: %v", tt.want, err)
			}
			if strings.Contains(err.Error(), "false schema") {
				t.Errorf("error must not expose the validator's 'false schema' wording: %v", err)
			}
		})
	}
}

func TestValidationError_Error(t *testing.T) {
	if got := (&validate.ValidationError{Message: "bad"}).Error(); got != "bad" {
		t.Errorf("without a path got %q", got)
	}
	if got := (&validate.ValidationError{Message: "bad", Path: "a.b"}).Error(); got != "bad (at a.b)" {
		t.Errorf("with a path got %q", got)
	}
}

func TestValidate_MalformedDocuments(t *testing.T) {
	if err := validate.ValidateJSON([]byte(`{not json`)); err == nil || !strings.Contains(err.Error(), "error unmarshalling document") {
		t.Errorf("expected an unmarshalling error, got %v", err)
	}
	if err := validate.ValidateYAML([]byte("a: [unclosed")); err == nil {
		t.Error("expected a YAML syntax error")
	}
	// valid syntax, invalid against the schema
	if err := validate.ValidateJSON([]byte(`{"opencliVersion": 1}`)); err == nil {
		t.Error("expected a schema error from ValidateJSON")
	}
	if err := validate.ValidateYAML([]byte(`opencliVersion: 1`)); err == nil {
		t.Error("expected a schema error from ValidateYAML")
	}
}

// `commands` is optional in the schema: a document with only `info` is valid, and checking it must not
// crash on the missing command tree.
func TestValidate_DocumentWithoutCommands(t *testing.T) {
	yamlDoc := "opencliVersion: " + spec.SchemaVersion + "\ninfo:\n  title: T\n  version: 1.0.0\n  binary: t\n"
	if err := validate.ValidateYAML([]byte(yamlDoc)); err != nil {
		t.Errorf("YAML: expected a valid document, got: %v", err)
	}
	jsonDoc := `{"opencliVersion":"` + spec.SchemaVersion + `","info":{"title":"T","version":"1.0.0","binary":"t"}}`
	if err := validate.ValidateJSON([]byte(jsonDoc)); err != nil {
		t.Errorf("JSON: expected a valid document, got: %v", err)
	}
}

// Every command must start with the binary name; ValidateJSON enforces that on its own, not only the
// YAML entry point.
func TestValidateJSON_CommandMustStartWithBinary(t *testing.T) {
	doc := func(command string) []byte {
		return []byte(`{"opencliVersion": "` + spec.SchemaVersion + `", "info": {"title": "T", "version": "1.0.0", "binary": "test"}, "commands": {"` + command + `": {}}}`)
	}
	if err := validate.ValidateJSON(doc("test")); err != nil {
		t.Errorf("a command that starts with the binary should validate, got: %v", err)
	}
	err := validate.ValidateJSON(doc("other"))
	if err == nil || !strings.Contains(err.Error(), "must start with the CLI binary name 'test'") {
		t.Errorf("a command that does not start with the binary must be rejected, got: %v", err)
	}
}
