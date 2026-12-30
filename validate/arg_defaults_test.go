package validate_test

import (
	"strings"
	"testing"

	"github.com/bcdxn/opencli/spec"
	"github.com/bcdxn/opencli/validate"
)

func argsDoc(args string, flags string) []byte {
	doc := `opencliVersion: ` + spec.SchemaVersion + `
info:
  title: Test CLI
  version: "1.0.0"
  binary: test
commands:
  test run [flags]:
`
	if args != "" {
		doc += "    args:\n" + args
	}
	if flags != "" {
		doc += "    flags:\n" + flags
	}
	return []byte(doc)
}

// An optional, non-variadic, non-passthrough argument may declare a default; `type` is optional for
// both arguments and flags.
func TestValidateYAML_ArgumentDefaults(t *testing.T) {
	valid := map[string]string{
		"string default":                  "      - name: path\n        default: ./pet.json\n",
		"integer default":                 "      - name: count\n        type: integer\n        default: 5\n",
		"number default":                  "      - name: ratio\n        type: number\n        default: 1.5\n",
		"boolean default":                 "      - name: force\n        type: boolean\n        default: true\n",
		"default one of the choices":      "      - name: mode\n        default: fast\n        choices:\n          - value: fast\n          - value: slow\n",
		"optional required: false":        "      - name: path\n        required: false\n        default: x\n",
		"type omitted":                    "      - name: path\n",
		"default after a required arg":    "      - name: src\n        required: true\n      - name: dst\n        default: out\n",
		"passthrough without default":     "      - name: rest\n        passthrough: true\n",
		"variadic without default":        "      - name: files\n        variadic: true\n",
		"required without default":        "      - name: src\n        required: true\n",
		"default false for a boolean arg": "      - name: force\n        type: boolean\n        default: false\n",
	}
	for name, args := range valid {
		if err := validate.ValidateYAML(argsDoc(args, "")); err != nil {
			t.Errorf("%s: should validate, got: %v", name, err)
		}
	}

	invalid := map[string]struct{ args, wantErr string }{
		"required with default":    {"      - name: src\n        required: true\n        default: x\n", "default"},
		"variadic with default":    {"      - name: files\n        variadic: true\n        default: x\n", "default"},
		"passthrough with default": {"      - name: rest\n        passthrough: true\n        default: x\n", "default"},
		"list default":             {"      - name: files\n        default: [a, b]\n", "default"},
		"alternativeSources":       {"      - name: path\n        alternativeSources:\n          - $TEST_PATH\n", "alternativeSources"},
		"hint":                     {"      - name: path\n        hint: a path\n", "hint"},
		"hidden":                   {"      - name: path\n        hidden: true\n", "hidden"},
		"default not in choices":   {"      - name: mode\n        default: medium\n        choices:\n          - value: fast\n          - value: slow\n", "not one of its choices"},
	}
	for name, tt := range invalid {
		err := validate.ValidateYAML(argsDoc(tt.args, ""))
		if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
			t.Errorf("%s: expected an error mentioning %q, got: %v", name, tt.wantErr, err)
		}
	}
}

// A flag's `type` is optional and defaults to string; its default must be one of its choices.
func TestValidateYAML_FlagTypeOptionalAndDefaultInChoices(t *testing.T) {
	if err := validate.ValidateYAML(argsDoc("", "      - name: output\n        default: out.txt\n")); err != nil {
		t.Errorf("a flag without a type should validate, got: %v", err)
	}
	if err := validate.ValidateYAML(argsDoc("", "      - name: verbose\n        type: count\n")); err != nil {
		t.Errorf("a count flag should still validate, got: %v", err)
	}
	notInChoices := "      - name: mode\n        default: medium\n        choices:\n          - value: fast\n          - value: slow\n"
	err := validate.ValidateYAML(argsDoc("", notInChoices))
	if err == nil || !strings.Contains(err.Error(), "not one of its choices") {
		t.Errorf("expected a default-not-in-choices error, got: %v", err)
	}
	inChoices := "      - name: mode\n        default: fast\n        choices:\n          - value: fast\n          - value: slow\n"
	if err := validate.ValidateYAML(argsDoc("", inChoices)); err != nil {
		t.Errorf("a default that is a choice should validate, got: %v", err)
	}
}
