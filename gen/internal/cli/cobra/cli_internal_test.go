package cobra

import (
	_ "embed"
	"testing"

	"github.com/bcdxn/opencli/spec"
)

func TestCobraDefaultVal(t *testing.T) {
	tests := []struct {
		name     string
		val      any
		t        string
		variadic bool
		want     string
	}{
		// Provided values
		{"string_val", "hello", "", false, `"hello"`},
		{"int_val", int(42), "", false, `42`},
		{"int32_val", int32(42), "", false, `42`},
		{"int64_val", int64(42), "", false, `42`},
		{"float_val", float64(3.14), "", false, `3.140000`},
		{"bool_true", true, "", false, `true`},
		{"bool_false", false, "", false, `false`},

		// Variadic defaults (canonical shapes produced by the codec)
		{"variadic_string_list", []string{"a", "b"}, "string", true, `[]string{"a", "b"}`},
		{"variadic_integer_list", []int64{1, 2, 3}, "integer", true, `[]int64{1, 2, 3}`},
		{"variadic_number_list", []float64{1.5, 2.5}, "number", true, `[]float64{1.5, 2.5}`},
		{"variadic_boolean_list", []bool{true, false}, "boolean", true, `[]bool{true, false}`},

		// Variadic zero values
		{"variadic_string", nil, "string", true, `[]string{}`},
		{"variadic_integer", nil, "integer", true, `[]int64{}`},
		{"variadic_boolean", nil, "boolean", true, `[]bool{}`},
		{"variadic_number", nil, "number", true, `[]float64{}`},

		// Non-variadic zero values
		{"zero_string", nil, "string", false, `""`},
		{"zero_integer", nil, "integer", false, `0`},
		{"zero_boolean", nil, "boolean", false, `false`},
		{"zero_number", nil, "number", false, `0`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := cobraDefaultVal(tt.val, tt.t, tt.variadic)
			if got != tt.want {
				t.Errorf("cobraDefaultVal(%v, %q, %v) = %q, want %q", tt.val, tt.t, tt.variadic, got, tt.want)
			}
		})
	}
}

func TestCobraPlainFlagExpr(t *testing.T) {
	tests := []struct {
		name string
		f    cobraFlagEntry
		want string
	}{
		{"bare_var", cobraFlagEntry{VarName: "flagUsername"}, "flagUsername"},
		{"cast_to_type", cobraFlagEntry{VarName: "flagStatus", TypeName: "PetstoreStatus"}, "PetstoreStatus(flagStatus)"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := plainCobraFlagExpr(tt.f); got != tt.want {
				t.Errorf("plainCobraFlagExpr(%+v) = %q, want %q", tt.f, got, tt.want)
			}
		})
	}
}

// TestCobraResolveFlagValue exercises the resolveFlagValue template function exactly as the
// command.tmpl uses it (pulled from cobraTemplateFuncMap so there is a single source of truth).
func TestCobraResolveFlagValue(t *testing.T) {
	resolve := func(f cobraFlagEntry) string {
		fn, ok := cobraTemplateFuncMap()["resolveFlagValue"].(func(cobraFlagEntry) string)
		if !ok {
			t.Fatal("resolveFlagValue not found in cobra template func map")
		}
		return fn(f)
	}

	envUser := spec.AlternativeSource{Type: "$ENV", Property: "PETSTORE_USER"}
	fileAuth := spec.AlternativeSource{Type: "$FILE", Property: "$.auth.user"}

	tests := []struct {
		name string
		f    cobraFlagEntry
		want string
	}{
		// No alternative sources -> plain bound variable (optionally cast).
		{"no_alt_bare", cobraFlagEntry{VarName: "flagUsername"}, "flagUsername"},
		{"no_alt_cast", cobraFlagEntry{VarName: "flagStatus", TypeName: "PetstoreStatus"}, "PetstoreStatus(flagStatus)"},

		// Single $ENV source.
		{"env_only",
			cobraFlagEntry{VarName: "flagUsername", FlagName: "username", GoType: "string", AltSources: []spec.AlternativeSource{envUser}},
			`resolveStringFlag(c.Flags(), "username", []AltSource{{Type: "$ENV", Property: "PETSTORE_USER"}})`},

		// Single $FILE source.
		{"file_only",
			cobraFlagEntry{VarName: "flagUsername", FlagName: "username", GoType: "string", AltSources: []spec.AlternativeSource{fileAuth}},
			`resolveStringFlag(c.Flags(), "username", []AltSource{{Type: "$FILE", Property: "$.auth.user"}})`},

		// Mixed sources preserve declared order ($ENV before $FILE).
		{"env_then_file_order",
			cobraFlagEntry{VarName: "flagUsername", FlagName: "username", GoType: "string", AltSources: []spec.AlternativeSource{envUser, fileAuth}},
			`resolveStringFlag(c.Flags(), "username", []AltSource{{Type: "$ENV", Property: "PETSTORE_USER"}, {Type: "$FILE", Property: "$.auth.user"}})`},

		// Resolver is selected by Go type; a generated choices type wraps the call.
		{"int64_env",
			cobraFlagEntry{VarName: "flagLimit", FlagName: "limit", GoType: "int64", AltSources: []spec.AlternativeSource{{Type: "$ENV", Property: "LIMIT"}}},
			`resolveInt64Flag(c.Flags(), "limit", []AltSource{{Type: "$ENV", Property: "LIMIT"}})`},

		{"bool_env_cast",
			cobraFlagEntry{VarName: "flagVerbose", FlagName: "verbose", GoType: "bool", TypeName: "Verbosity", AltSources: []spec.AlternativeSource{{Type: "$ENV", Property: "VERBOSE"}}},
			`Verbosity(resolveBoolFlag(c.Flags(), "verbose", []AltSource{{Type: "$ENV", Property: "VERBOSE"}}))`},

		{"float64_env",
			cobraFlagEntry{VarName: "flagRate", FlagName: "rate", GoType: "float64", AltSources: []spec.AlternativeSource{{Type: "$FILE", Property: "$.rate"}}},
			`resolveFloat64Flag(c.Flags(), "rate", []AltSource{{Type: "$FILE", Property: "$.rate"}})`},

		// Variadic types map to their slice resolvers (GetStringArray-backed for strings).
		{"string_slice_env",
			cobraFlagEntry{VarName: "flagTags", FlagName: "tags", GoType: "[]string", AltSources: []spec.AlternativeSource{{Type: "$ENV", Property: "TAGS"}}},
			`resolveStringSliceFlag(c.Flags(), "tags", []AltSource{{Type: "$ENV", Property: "TAGS"}})`},

		{"int64_slice_env",
			cobraFlagEntry{VarName: "flagIds", FlagName: "ids", GoType: "[]int64", AltSources: []spec.AlternativeSource{{Type: "$FILE", Property: "$.ids"}}},
			`resolveInt64SliceFlag(c.Flags(), "ids", []AltSource{{Type: "$FILE", Property: "$.ids"}})`},

		{"bool_slice_env",
			cobraFlagEntry{VarName: "flagFlags", FlagName: "flags", GoType: "[]bool", AltSources: []spec.AlternativeSource{{Type: "$ENV", Property: "FLAGS"}}},
			`resolveBoolSliceFlag(c.Flags(), "flags", []AltSource{{Type: "$ENV", Property: "FLAGS"}})`},

		{"float64_slice_env",
			cobraFlagEntry{VarName: "flagRates", FlagName: "rates", GoType: "[]float64", AltSources: []spec.AlternativeSource{{Type: "$FILE", Property: "$.rates"}}},
			`resolveFloat64SliceFlag(c.Flags(), "rates", []AltSource{{Type: "$FILE", Property: "$.rates"}})`},

		// Unknown Go type with alt sources falls back to the plain expression (defensive).
		{"unknown_type_falls_back",
			cobraFlagEntry{VarName: "flagWeird", FlagName: "weird", GoType: "int32", AltSources: []spec.AlternativeSource{envUser}},
			"flagWeird"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := resolve(tt.f); got != tt.want {
				t.Errorf("resolveFlagValue(%+v)\n  = %q\nwant %q", tt.f, got, tt.want)
			}
		})
	}
}

// TestCobraScanAltSources verifies the has-alt / has-file scan that gates emission of
// gencli/config.gen.go and its JSONPath import.
func TestCobraScanAltSources(t *testing.T) {
	tests := []struct {
		name     string
		flags    []cobraFlagEntry
		wantHas  bool
		wantFile bool
	}{
		{"none", nil, false, false},
		{
			"env_only",
			[]cobraFlagEntry{{AltSources: []spec.AlternativeSource{{Type: "$ENV", Property: "X"}}}},
			true, false,
		},
		{
			"file_only",
			[]cobraFlagEntry{{AltSources: []spec.AlternativeSource{{Type: "$FILE", Property: "$.x"}}}},
			true, true,
		},
		{
			"mixed_across_flags",
			[]cobraFlagEntry{
				{}, // no alt sources
				{AltSources: []spec.AlternativeSource{{Type: "$ENV", Property: "X"}, {Type: "$FILE", Property: "$.y"}}},
			},
			true, true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hasAlt, hasFile := scanCobraAltSources(tt.flags)
			if hasAlt != tt.wantHas || hasFile != tt.wantFile {
				t.Errorf("scanCobraAltSources(%+v) = (%v, %v), want (%v, %v)", tt.flags, hasAlt, hasFile, tt.wantHas, tt.wantFile)
			}
		})
	}
}
