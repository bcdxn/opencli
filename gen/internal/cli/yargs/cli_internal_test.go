package yargs

import (
	_ "embed"
	"slices"
	"strings"
	"testing"

	"github.com/bcdxn/opencli/spec"
)

func TestYargsDefaultVal(t *testing.T) {
	tests := []struct {
		name string
		val  any
		want string
	}{
		{"string", "hello", `"hello"`},
		{"int", int(42), `42`},
		{"int32", int32(42), `42`},
		{"int64", int64(42), `42`},
		{"float", float64(3.14), `3.140000`},
		{"bool_true", true, `true`},
		{"bool_false", false, `false`},

		// Variadic defaults (canonical shapes produced by the codec)
		{"string_list", []string{"a", "b"}, `["a", "b"]`},
		{"int64_list", []int64{1, 2, 3}, `[1, 2, 3]`},
		{"float_list", []float64{1.5, 2.5}, `[1.5, 2.5]`},
		{"bool_list", []bool{true, false}, `[true, false]`},

		{"nil", nil, ``},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := yargsDefaultVal(tt.val)
			if got != tt.want {
				t.Errorf("yargsDefaultVal(%v) = %q, want %q", tt.val, got, tt.want)
			}
		})
	}
}

// TestYargsScanAltSources verifies the has-alt / has-file scan that gates emission of
// gencli/config.gen.ts and its JSONPath import for the yargs framework.
func TestYargsScanAltSources(t *testing.T) {
	tests := []struct {
		name     string
		flags    []yargsFlagEntry
		wantHas  bool
		wantFile bool
	}{
		{"none", nil, false, false},
		{
			"env_only",
			[]yargsFlagEntry{{AltSources: []spec.AlternativeSource{{Type: "$ENV", Property: "X"}}}},
			true, false,
		},
		{
			"file_only",
			[]yargsFlagEntry{{AltSources: []spec.AlternativeSource{{Type: "$FILE", Property: "$.x"}}}},
			true, true,
		},
		{
			"mixed_across_flags",
			[]yargsFlagEntry{
				{}, // no alt sources
				{AltSources: []spec.AlternativeSource{{Type: "$ENV", Property: "X"}, {Type: "$FILE", Property: "$.y"}}},
			},
			true, true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hasAlt, hasFile := scanYargsAltSources(tt.flags)
			if hasAlt != tt.wantHas || hasFile != tt.wantFile {
				t.Errorf("scanYargsAltSources(%+v) = (%v, %v), want (%v, %v)", tt.flags, hasAlt, hasFile, tt.wantHas, tt.wantFile)
			}
		})
	}
}

// TestYargsAltSourceNames verifies the accepted-option-name list passed to the generated
// wasSetOnCli scanner: raw name first (used to read argv), then field name and shorthand
// when present, then extra aliases — with duplicates collapsed. The shorthand must be
// included so that a flag set via its single-character form is still detected as CLI-set.
func TestYargsAltSourceNames(t *testing.T) {
	tests := []struct {
		name string
		flag yargsFlagEntry
		want []string
	}{
		{"field_only", yargsFlagEntry{FieldName: "verbose"}, []string{"verbose"}},
		{"kebab_raw_name", yargsFlagEntry{FieldName: "dryRun", RawName: "dry-run"}, []string{"dry-run", "dryRun"}},
		{"raw_name_first_when_yargs_sets_no_camel_alias", yargsFlagEntry{FieldName: "dryRun", RawName: "DRY_RUN"}, []string{"DRY_RUN", "dryRun"}},
		{"shorthand_included", yargsFlagEntry{FieldName: "verbose", RawName: "verbose", Shorthand: "v"}, []string{"verbose", "v"}},
		{"all_names_deduped", yargsFlagEntry{FieldName: "output", RawName: "out-file", Shorthand: "o", ExtraAliases: []string{"dest"}}, []string{"out-file", "output", "o", "dest"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := yargsAltSourceNames(tt.flag)
			if !slices.Equal(got, tt.want) {
				t.Errorf("yargsAltSourceNames(%+v) = %v, want %v", tt.flag, got, tt.want)
			}
		})
	}
}

// TestYargsResolveFlagValue exercises the resolveFlagValue template function exactly as the
// command.tmpl uses it (pulled from yargsTemplateFuncMap so there is a single source of
// truth). Choice-typed flags with alternative sources must be wrapped in assertChoice:
// yargs only validates values parsed from the command line against .choices(), so a value
// resolved from $ENV or $FILE has to be checked before it reaches the action.
func TestYargsResolveFlagValue(t *testing.T) {
	resolve := func(f yargsFlagEntry) string {
		fn, ok := yargsTemplateFuncMap()["resolveFlagValue"].(func(yargsFlagEntry) string)
		if !ok {
			t.Fatal("resolveFlagValue not found in yargs template func map")
		}
		return fn(f)
	}

	envUser := spec.AlternativeSource{Type: "$ENV", Property: "PETSTORE_USER"}
	fileAuth := spec.AlternativeSource{Type: "$FILE", Property: "$.auth.user"}

	tests := []struct {
		name string
		f    yargsFlagEntry
		want string
	}{
		// No alternative sources -> plain argv lookup by the declared name, cast to the type.
		{"no_alt_bare", yargsFlagEntry{FieldName: "username", RawName: "username", TSType: "string"}, `argv["username"] as string`},
		// The camelCase field name is never used as the argv key.
		{"no_alt_all_caps", yargsFlagEntry{FieldName: "url", RawName: "URL", TSType: "string"}, `argv["URL"] as string`},
		{"no_alt_snake", yargsFlagEntry{FieldName: "dryRun", RawName: "DRY_RUN", TSType: "boolean"}, `argv["DRY_RUN"] as boolean`},
		{"no_alt_hyphen", yargsFlagEntry{FieldName: "urlPath", RawName: "URL-path", TSType: "string"}, `argv["URL-path"] as string`},
		{"alt_source_reads_raw_name",
			yargsFlagEntry{FieldName: "dryRun", RawName: "DRY_RUN", TSType: "string", AltSources: []spec.AlternativeSource{envUser}},
			`resolveStringFlag(argv, ["DRY_RUN", "dryRun"], [{ type: "$ENV", property: "PETSTORE_USER" }])`},
		{"no_alt_cast", yargsFlagEntry{FieldName: "status", RawName: "status", TypeName: "PetstoreStatus"}, `argv["status"] as PetstoreStatus`},

		// Single $ENV source.
		{"env_only",
			yargsFlagEntry{FieldName: "username", RawName: "username", TSType: "string", AltSources: []spec.AlternativeSource{envUser}},
			`resolveStringFlag(argv, ["username"], [{ type: "$ENV", property: "PETSTORE_USER" }])`},

		// Single $FILE source.
		{"file_only",
			yargsFlagEntry{FieldName: "username", RawName: "username", TSType: "string", AltSources: []spec.AlternativeSource{fileAuth}},
			`resolveStringFlag(argv, ["username"], [{ type: "$FILE", property: "$.auth.user" }])`},

		// Mixed sources preserve declared order ($ENV before $FILE).
		{"env_then_file_order",
			yargsFlagEntry{FieldName: "username", RawName: "username", TSType: "string", AltSources: []spec.AlternativeSource{envUser, fileAuth}},
			`resolveStringFlag(argv, ["username"], [{ type: "$ENV", property: "PETSTORE_USER" }, { type: "$FILE", property: "$.auth.user" }])`},

		// Resolver is selected by TS type; non-choice flags are not wrapped in assertChoice.
		{"number_env",
			yargsFlagEntry{FieldName: "limit", RawName: "limit", TSType: "number", AltSources: []spec.AlternativeSource{{Type: "$ENV", Property: "LIMIT"}}},
			`resolveNumberFlag(argv, ["limit"], [{ type: "$ENV", property: "LIMIT" }])`},

		{"bool_env",
			yargsFlagEntry{FieldName: "verbose", RawName: "verbose", TSType: "boolean", AltSources: []spec.AlternativeSource{{Type: "$ENV", Property: "VERBOSE"}}},
			`resolveBoolFlag(argv, ["verbose"], [{ type: "$ENV", property: "VERBOSE" }])`},

		// Choice-typed flag with alt sources is wrapped in assertChoice so $ENV/$FILE-resolved
		// values are validated against the declared choices before reaching the action.
		{"choices_env_wrapped",
			yargsFlagEntry{FieldName: "status", RawName: "status", TSType: "string", TypeName: "PetstoreStatus", Choices: []yargsChoiceEntry{{EnumKey: "AVAILABLE", Value: "available"}, {EnumKey: "SOLD_OUT", Value: "sold-out"}}, AltSources: []spec.AlternativeSource{envUser}},
			`assertChoice("status", (resolveStringFlag(argv, ["status"], [{ type: "$ENV", property: "PETSTORE_USER" }])) as PetstoreStatus | undefined, ["available", "sold-out"])`},

		// Choice-typed flag with both $ENV and $FILE sources.
		{"choices_env_file_wrapped",
			yargsFlagEntry{FieldName: "status", RawName: "status", TSType: "string", TypeName: "PetstoreStatus", Choices: []yargsChoiceEntry{{EnumKey: "AVAILABLE", Value: "available"}}, AltSources: []spec.AlternativeSource{envUser, fileAuth}},
			`assertChoice("status", (resolveStringFlag(argv, ["status"], [{ type: "$ENV", property: "PETSTORE_USER" }, { type: "$FILE", property: "$.auth.user" }])) as PetstoreStatus | undefined, ["available"])`},

		// Unknown TS type with alt sources falls back to the plain expression (defensive).
		{"unknown_type_falls_back",
			yargsFlagEntry{FieldName: "weird", RawName: "weird", TSType: "int32", AltSources: []spec.AlternativeSource{envUser}},
			`argv["weird"] as int32`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := resolve(tt.f); got != tt.want {
				t.Errorf("resolveFlagValue(%+v)\n  = %q\nwant %q", tt.f, got, tt.want)
			}
		})
	}
}

func TestFormatTSAltSources_Empty(t *testing.T) {
	if got := formatTSAltSources(nil); got != "[]" {
		t.Errorf("got %q, want []", got)
	}
	got := formatTSAltSources([]spec.AlternativeSource{{Type: "$ENV", Property: "X"}})
	if !strings.Contains(got, `"X"`) {
		t.Errorf("expected the source in %q", got)
	}
}
