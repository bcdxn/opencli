package validate

import (
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/bcdxn/opencli/spec"
	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/santhosh-tekuri/jsonschema/v6/kind"
)

func TestFalseSchemaMessage(t *testing.T) {
	for _, tt := range []struct {
		location []string
		want     string
	}{
		{nil, "not allowed here"},
		{[]string{"x", "unknown"}, "'unknown' is not allowed here"},
		{[]string{"minItems"}, "'minItems' is only allowed when 'variadic' is true"},
		{[]string{"default"}, "'default' is not allowed on a 'count' flag"},
	} {
		if got := falseSchemaMessage(tt.location); !strings.Contains(got, tt.want) {
			t.Errorf("falseSchemaMessage(%v) = %q, want it to contain %q", tt.location, got, tt.want)
		}
	}
}

func TestWrapSchemaError_OtherErrorsPassThrough(t *testing.T) {
	other := errors.New("not a schema error")
	if got := wrapSchemaError(other); got != other {
		t.Errorf("expected the error to be returned unchanged, got %v", got)
	}
	verr := &jsonschema.ValidationError{ErrorKind: &kind.Group{}}
	if _, ok := wrapSchemaError(verr).(*schemaValidationError); !ok {
		t.Error("expected a *jsonschema.ValidationError to be wrapped")
	}
}

// Group wrappers are skipped, causes are separated by newlines and nested causes are indented.
func TestSchemaValidationError_Formatting(t *testing.T) {
	leaf := func(msg string, loc ...string) *jsonschema.ValidationError {
		return &jsonschema.ValidationError{
			InstanceLocation: loc,
			ErrorKind:        &kind.FalseSchema{},
		}
	}
	nested := &jsonschema.ValidationError{
		InstanceLocation: []string{"a"},
		ErrorKind:        &kind.Required{Missing: []string{"b"}},
		Causes:           []*jsonschema.ValidationError{leaf("", "a", "minItems")},
	}
	group := &jsonschema.ValidationError{
		ErrorKind: &kind.Group{},
		Causes:    []*jsonschema.ValidationError{nested, leaf("", "c")},
	}
	err := &schemaValidationError{causes: []*jsonschema.ValidationError{group, leaf("")}}

	got := err.Error()
	for _, want := range []string{
		"- at '/a': ",
		"  - at '/a/minItems': 'minItems' is only allowed when 'variadic' is true",
		"- at '/c': 'c' is not allowed here",
		"- not allowed here",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("expected %q in:\n%s", want, got)
		}
	}
	if strings.Count(got, "\n") < 3 {
		t.Errorf("expected causes on separate lines, got:\n%s", got)
	}

	// a group nested below the top level also starts on a fresh line
	deep := &jsonschema.ValidationError{
		ErrorKind: &kind.Required{Missing: []string{"x"}},
		Causes: []*jsonschema.ValidationError{
			{ErrorKind: &kind.Group{}, Causes: []*jsonschema.ValidationError{leaf("", "p"), leaf("", "q")}},
		},
	}
	got = (&schemaValidationError{causes: []*jsonschema.ValidationError{deep}}).Error()
	if !strings.Contains(got, "\n  - at '/p'") || !strings.Contains(got, "\n  - at '/q'") {
		t.Errorf("unexpected nested group formatting:\n%s", got)
	}
}

// withSchema swaps the embedded schema for the duration of a test and resets the compiler.
func withSchema(t *testing.T, contents string) {
	t.Helper()
	oldBytes := schemaBytes
	schemaBytes = []byte(contents)
	compilerOnce, schema, compilerErr = sync.Once{}, nil, nil
	t.Cleanup(func() {
		// a fresh Once recompiles the real schema lazily on next use
		schemaBytes, schema, compilerErr = oldBytes, nil, nil
		compilerOnce = sync.Once{}
	})
}

func TestEnsureCompiler_Failures(t *testing.T) {
	for name, contents := range map[string]string{
		"invalid json":         `{not json`,
		"duplicate anchor":     `{"$anchor": "a", "$defs": {"a": {"$anchor": "a"}}}`,
		"unresolvable pointer": `{"$ref": "#/$defs/missing"}`,
	} {
		t.Run(name, func(t *testing.T) {
			withSchema(t, contents)
			if err := ensureCompiler(); err == nil {
				t.Fatal("expected a compile error")
			}
			// every entry point reports the same compile error
			if err := ValidateJSON([]byte(`{}`)); err == nil {
				t.Error("ValidateJSON should return the compile error")
			}
			if err := ValidateYAML([]byte(`{}`)); err == nil {
				t.Error("ValidateYAML should return the compile error")
			}
		})
	}
}

// Flags and aliases that are empty strings are skipped by the logical pass (the schema rejects them
// separately), so documents built in Go can carry them without tripping the duplicate checks.
func TestValidateFlagList_SkipsEmptyNamesAndAliases(t *testing.T) {
	flags := []spec.FlagItem{
		{Name: "", Type: spec.TypeString},
		{Name: "", Type: spec.TypeString},
		{Name: "a", Aliases: []string{"", "", "b"}, Type: spec.TypeString},
	}
	if err := validateFlagList(flags, func(i int) string { return "flags" }, nil, nil); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

// The schema accepts anything here so the typed document can fail to unmarshal after the schema
// check has passed.
func TestValidate_DocumentsThatCannotBeParsed(t *testing.T) {
	withSchema(t, `true`)
	if err := ValidateJSON([]byte(`[]`)); err == nil || !strings.Contains(err.Error(), "error parsing document") {
		t.Errorf("ValidateJSON: expected a parse error, got %v", err)
	}
	if err := ValidateYAML([]byte(`[]`)); err == nil || !strings.Contains(err.Error(), "error parsing document") {
		t.Errorf("ValidateYAML: expected a parse error, got %v", err)
	}
}

// Registering the schema under the name of a built-in meta-schema is rejected.
func TestCompileSchema_ResourceNameClash(t *testing.T) {
	_, err := compileSchema([]byte(`true`), "https://json-schema.org/draft/2020-12/schema")
	if err == nil {
		t.Fatal("expected a resource error")
	}
}

// The schema already rejects a repeated alternative source, so the logical pass is a second line of
// defence for documents built in Go; it must still name the flag and the source.
func TestValidateAltSourceUniqueness_SameSourceTwiceOnOneFlag(t *testing.T) {
	flag := spec.FlagItem{Name: "aa", AltSources: []spec.AlternativeSource{
		{Type: "$ENV", Property: "X"},
		{Type: "$ENV", Property: "X"},
	}}
	err := validateAltSourceUniqueness(flag, map[string]string{}, map[string]string{})
	if err == nil || !strings.Contains(err.Error(), "flag 'aa' lists the alternative source") || !strings.Contains(err.Error(), "more than once") {
		t.Errorf("expected a duplicate-source error naming the flag, got: %v", err)
	}
}
