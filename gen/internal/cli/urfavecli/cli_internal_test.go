package urfavecli

import (
	_ "embed"
	"strings"
	"testing"

	"github.com/bcdxn/opencli/spec"
)

func TestUrfaveCliFlagStruct(t *testing.T) {
	tests := []struct {
		name     string
		t        string
		variadic bool
		want     string
	}{
		{"string", "string", false, "cli.StringFlag"},
		{"integer", "integer", false, "cli.Int64Flag"},
		{"boolean", "boolean", false, "cli.BoolFlag"},
		{"number", "number", false, "cli.Float64Flag"},
		{"variadic_string", "string", true, "cli.StringSliceFlag"},
		{"variadic_integer", "integer", true, "cli.Int64SliceFlag"},
		{"variadic_boolean", "boolean", true, "cli.BoolSliceFlag"},
		{"variadic_number", "number", true, "cli.Float64SliceFlag"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := urfaveCliFlagStruct(tt.t, tt.variadic)
			if got != tt.want {
				t.Errorf("urfaveCliFlagStruct(%q, %v) = %q, want %q", tt.t, tt.variadic, got, tt.want)
			}
		})
	}
}

func TestUrfaveCliAccessor(t *testing.T) {
	tests := []struct {
		name     string
		t        string
		variadic bool
		want     string
	}{
		{"string", "string", false, "String"},
		{"integer", "integer", false, "Int64"},
		{"boolean", "boolean", false, "Bool"},
		{"number", "number", false, "Float64"},
		{"variadic_string", "string", true, "StringSlice"},
		{"variadic_integer", "integer", true, "Int64Slice"},
		{"variadic_boolean", "boolean", true, "BoolSlice"},
		{"variadic_number", "number", true, "Float64Slice"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := urfaveCliAccessor(tt.t, tt.variadic)
			if got != tt.want {
				t.Errorf("urfaveCliAccessor(%q, %v) = %q, want %q", tt.t, tt.variadic, got, tt.want)
			}
		})
	}
}

func TestUrfaveCliZeroValue(t *testing.T) {
	tests := []struct {
		name     string
		t        string
		variadic bool
		want     string
	}{
		{"string", "string", false, `""`},
		{"integer", "integer", false, "0"},
		{"boolean", "boolean", false, "false"},
		{"number", "number", false, "0.0"},
		{"variadic_string", "string", true, "[]string{}"},
		{"variadic_integer", "integer", true, "[]int64{}"},
		{"variadic_boolean", "boolean", true, "[]bool{}"},
		{"variadic_number", "number", true, "[]float64{}"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := urfaveCliZeroValue(tt.t, tt.variadic)
			if got != tt.want {
				t.Errorf("urfaveCliZeroValue(%q, %v) = %q, want %q", tt.t, tt.variadic, got, tt.want)
			}
		})
	}
}

func TestUrfaveCliDefaultVal(t *testing.T) {
	tests := []struct {
		name     string
		val      any
		t        string
		variadic bool
		want     string
	}{
		// Provided scalars (canonical shapes produced by the codec)
		{"string_val", "hello", "", false, `"hello"`},
		{"int64_val", int64(42), "", false, `42`},
		{"uint64_val", uint64(42), "", false, `42`},
		{"float_val", float64(3.5), "", false, `3.500000`},
		{"bool_true", true, "", false, `true`},

		// Variadic defaults (canonical shapes produced by the codec)
		{"variadic_string_list", []string{"a", "b"}, "string", true, `[]string{"a", "b"}`},
		{"variadic_integer_list", []int64{1, 2, 3}, "integer", true, `[]int64{1, 2, 3}`},
		{"variadic_number_list", []float64{1.5, 2.5}, "number", true, `[]float64{1.5, 2.5}`},
		{"variadic_boolean_list", []bool{true, false}, "boolean", true, `[]bool{true, false}`},

		// No default -> zero value
		{"zero_string", nil, "string", false, `""`},
		{"zero_integer", nil, "integer", false, `0`},
		{"zero_boolean", nil, "boolean", false, `false`},
		{"zero_number", nil, "number", false, `0.0`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := urfaveCliDefaultVal(tt.val, tt.t, tt.variadic)
			if got != tt.want {
				t.Errorf("urfaveCliDefaultVal(%v, %q, %v) = %q, want %q", tt.val, tt.t, tt.variadic, got, tt.want)
			}
		})
	}
}

// TestUrfaveCliScanAltSources verifies the has-alt / has-file scan that gates emission of
// gencli/config.gen.go and its JSONPath import for the urfave/cli framework.
func TestUrfaveCliScanAltSources(t *testing.T) {
	tests := []struct {
		name     string
		flags    []urfaveCliFlagEntry
		wantHas  bool
		wantFile bool
	}{
		{"none", nil, false, false},
		{
			"env_only",
			[]urfaveCliFlagEntry{{AltSources: []spec.AlternativeSource{{Type: "$ENV", Property: "X"}}}},
			true, false,
		},
		{
			"file_only",
			[]urfaveCliFlagEntry{{AltSources: []spec.AlternativeSource{{Type: "$FILE", Property: "$.x"}}}},
			true, true,
		},
		{
			"mixed_across_flags",
			[]urfaveCliFlagEntry{
				{}, // no alt sources
				{AltSources: []spec.AlternativeSource{{Type: "$ENV", Property: "X"}, {Type: "$FILE", Property: "$.y"}}},
			},
			true, true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hasAlt, hasFile := scanUrfaveCliAltSources(tt.flags)
			if hasAlt != tt.wantHas || hasFile != tt.wantFile {
				t.Errorf("scanUrfaveCliAltSources(%+v) = (%v, %v), want (%v, %v)", tt.flags, hasAlt, hasFile, tt.wantHas, tt.wantFile)
			}
		})
	}
}

// A default the codec would never produce is a bug in the caller, and is reported loudly rather than
// generating code with a wrong default.
func TestUrfaveCliDefaultVal_PanicsOnUnsupportedType(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("expected a panic for an unsupported default type")
		}
	}()
	urfaveCliDefaultVal(struct{}{}, "string", false)
}

func TestUrfaveCliDefaultVal_Float32AndBool(t *testing.T) {
	if got := urfaveCliDefaultVal(float32(1.5), "number", false); got != "1.500000" {
		t.Errorf("float32 default = %q", got)
	}
	if got := urfaveCliDefaultVal(false, "boolean", false); got != "false" {
		t.Errorf("bool default = %q", got)
	}
}

// With no resolver for a flag's Go type, the value is read straight from the CLI rather than emitting a
// call to a resolver that does not exist.
func TestUrfaveResolveFlagValue_NoResolverForType(t *testing.T) {
	resolve := urfaveCliTemplateFuncMap()["resolveFlagValue"].(func(urfaveCliFlagEntry) string)
	f := urfaveCliFlagEntry{
		FlagName: "x", Accessor: "String", GoType: "time.Duration",
		AltSources: []spec.AlternativeSource{{Type: "$ENV", Property: "X"}},
	}
	if got, want := resolve(f), `c.String("x")`; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	f.GoType = "string"
	if got := resolve(f); !strings.Contains(got, "resolveStringFlag(") {
		t.Errorf("a known type should use its resolver, got %q", got)
	}
}
