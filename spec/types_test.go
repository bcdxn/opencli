package spec_test

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	yaml "github.com/goccy/go-yaml"

	"github.com/bcdxn/opencli/spec"
)

func TestFlagItem_IsCount(t *testing.T) {
	if !(spec.FlagItem{Type: spec.TypeCount}).IsCount() {
		t.Error("expected count flag to report IsCount")
	}
	for _, typ := range []string{spec.TypeString, spec.TypeNumber, spec.TypeInteger, spec.TypeBoolean, ""} {
		if (spec.FlagItem{Type: typ}).IsCount() {
			t.Errorf("type %q should not report IsCount", typ)
		}
	}
}

func TestFlagItem_Validate(t *testing.T) {
	tests := []struct {
		name    string
		flag    spec.FlagItem
		wantErr string
	}{
		{"plain count flag", spec.FlagItem{Name: "verbose", Type: spec.TypeCount}, ""},
		{"count flag with aliases", spec.FlagItem{Name: "verbose", Type: spec.TypeCount, Aliases: []string{"v", "loud"}}, ""},
		{"count flag variadic", spec.FlagItem{Name: "verbose", Type: spec.TypeCount, Variadic: true}, "cannot be variadic"},
		{"count flag choices", spec.FlagItem{Name: "verbose", Type: spec.TypeCount, Choices: []spec.Choice{{Value: 1}}}, "cannot define choices"},
		{"count flag minItems", spec.FlagItem{Name: "verbose", Type: spec.TypeCount, MinItems: 1}, "minItems or maxItems"},
		{"count flag maxItems", spec.FlagItem{Name: "verbose", Type: spec.TypeCount, MaxItems: 3}, "minItems or maxItems"},
		{"count flag default", spec.FlagItem{Name: "verbose", Type: spec.TypeCount, Default: 2}, "cannot define a default"},
		{"count flag alternative sources", spec.FlagItem{Name: "verbose", Type: spec.TypeCount, AltSources: []spec.AlternativeSource{{Type: "$ENV", Property: "VERBOSE"}}}, "cannot define alternativeSources"},
		{"string flag default and sources are fine", spec.FlagItem{Name: "lang", Type: spec.TypeString, Default: "en", AltSources: []spec.AlternativeSource{{Type: "$ENV", Property: "LANG"}}}, ""},
		{"variadic string flag is fine", spec.FlagItem{Name: "tag", Type: spec.TypeString, Variadic: true, MinItems: 1, MaxItems: 3}, ""},
		{"string flag with choices is fine", spec.FlagItem{Name: "lang", Type: spec.TypeString, Choices: []spec.Choice{{Value: "en"}}}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.flag.Validate()
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("expected no error, got: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected error containing %q, got: %v", tt.wantErr, err)
			}
			if !strings.Contains(err.Error(), `"verbose"`) {
				t.Fatalf("expected error to name the flag, got: %v", err)
			}
		})
	}
}

func TestResolveExitCodes(t *testing.T) {
	tests := []struct {
		name    string
		codes   []spec.ExitCode
		want    spec.ResolvedExitCodes
		wantErr []string // substrings the error must contain; nil means no error
	}{
		{
			name:  "no codes declared uses the defaults",
			codes: nil,
			want:  spec.ResolvedExitCodes{OK: 0, Internal: 1, BadUserInput: 2},
		},
		{
			name: "all three declared",
			codes: []spec.ExitCode{
				{Code: 0, Category: "OK"},
				{Code: 10, Category: "INTERNAL_CLI_ERROR"},
				{Code: 64, Category: "BAD_USER_INPUT_ERROR"},
			},
			want: spec.ResolvedExitCodes{OK: 0, Internal: 10, BadUserInput: 64},
		},
		{
			name: "several codes sharing a category: the first declared wins",
			codes: []spec.ExitCode{
				{Code: 64, Category: "BAD_USER_INPUT_ERROR"},
				{Code: 78, Category: "BAD_USER_INPUT_ERROR", Name: "INVALID_CONFIG"},
			},
			want: spec.ResolvedExitCodes{OK: 0, Internal: 1, BadUserInput: 64, Named: []spec.NamedExitCode{{Name: "INVALID_CONFIG", Const: "InvalidConfig", Code: 78}}},
		},
		{
			name: "named codes are returned in declaration order",
			codes: []spec.ExitCode{
				{Code: 4, Category: "NOT_FOUND_ERROR", Name: "PET_NOT_FOUND"},
				{Code: 5, Category: "NOT_FOUND_ERROR"},
				{Code: 6, Category: "RESOURCE_EXHAUSTED_ERROR", Name: "RATE_LIMITED"},
			},
			want: spec.ResolvedExitCodes{OK: 0, Internal: 1, BadUserInput: 2, Named: []spec.NamedExitCode{
				{Name: "PET_NOT_FOUND", Const: "PetNotFound", Code: 4},
				{Name: "RATE_LIMITED", Const: "RateLimited", Code: 6},
			}},
		},
		{
			name:    "a name may not reuse a built-in constant",
			codes:   []spec.ExitCode{{Code: 4, Category: "UNAVAILABLE_ERROR", Name: "BAD_USER_INPUT_ERR"}},
			wantErr: []string{"BAD_USER_INPUT_ERR", "BadUserInputErr", "already uses"},
		},
		{
			name:    "two names may not generate the same constant",
			codes:   []spec.ExitCode{{Code: 4, Category: "NOT_FOUND_ERROR", Name: "NO_PET"}, {Code: 5, Category: "NOT_FOUND_ERROR", Name: "NO__PET"}},
			wantErr: []string{"NO_PET", "NO__PET", "NoPet"},
		},
		{
			name:  "only OK declared keeps the other defaults",
			codes: []spec.ExitCode{{Code: 0, Category: "OK"}},
			want:  spec.ResolvedExitCodes{OK: 0, Internal: 1, BadUserInput: 2},
		},
		{
			name:  "only INTERNAL_CLI_ERROR declared keeps the other defaults",
			codes: []spec.ExitCode{{Code: 10, Category: "INTERNAL_CLI_ERROR"}},
			want:  spec.ResolvedExitCodes{OK: 0, Internal: 10, BadUserInput: 2},
		},
		{
			name:  "only BAD_USER_INPUT_ERROR declared keeps the other defaults",
			codes: []spec.ExitCode{{Code: 64, Category: "BAD_USER_INPUT_ERROR"}},
			want:  spec.ResolvedExitCodes{OK: 0, Internal: 1, BadUserInput: 64},
		},
		{
			name: "statuses generated code never raises are accepted when their codes are free",
			codes: []spec.ExitCode{
				{Code: 77, Category: "UNAUTHORIZED_ERROR"},
				{Code: 130, Category: "CANCELED_ERROR"},
			},
			want: spec.ResolvedExitCodes{OK: 0, Internal: 1, BadUserInput: 2},
		},
		{
			name: "swapping the default codes is allowed",
			codes: []spec.ExitCode{
				{Code: 2, Category: "INTERNAL_CLI_ERROR"},
				{Code: 1, Category: "BAD_USER_INPUT_ERROR"},
			},
			want: spec.ResolvedExitCodes{OK: 0, Internal: 2, BadUserInput: 1},
		},
		{
			name:    "success is always exit code 0: OK with another code",
			codes:   []spec.ExitCode{{Code: 3, Category: "OK"}},
			wantErr: []string{"exit code 3", "category OK", "always exit code 0"},
		},
		{
			name:    "success is always exit code 0: code 0 in another category",
			codes:   []spec.ExitCode{{Code: 0, Category: "INTERNAL_CLI_ERROR"}},
			wantErr: []string{"exit code 0", "INTERNAL_CLI_ERROR", "always the category OK"},
		},
		{
			name:    "success is always exit code 0, even for a code the first-declared-wins rule skips",
			codes:   []spec.ExitCode{{Code: 0, Category: "OK"}, {Code: 7, Category: "OK", Name: "ALSO_FINE"}},
			wantErr: []string{"exit code 7", "category OK", "always exit code 0"},
		},
		{
			name:    "code 0 in another category is rejected even when OK is declared as well",
			codes:   []spec.ExitCode{{Code: 0, Category: "OK"}, {Code: 0, Category: "NOT_FOUND_ERROR"}},
			wantErr: []string{"exit code 0", "NOT_FOUND_ERROR", "always the category OK"},
		},
		{
			name:    "declared code collides with the default of INTERNAL_CLI_ERROR",
			codes:   []spec.ExitCode{{Code: 1, Category: "UNAUTHENTICATED_ERROR"}},
			wantErr: []string{"exit code 1", "UNAUTHENTICATED_ERROR", "INTERNAL_CLI_ERROR (default)"},
		},
		{
			name:    "declared code collides with the default of BAD_USER_INPUT_ERROR",
			codes:   []spec.ExitCode{{Code: 2, Category: "INTERNAL_CLI_ERROR"}},
			wantErr: []string{"exit code 2", "INTERNAL_CLI_ERROR", "BAD_USER_INPUT_ERROR (default)"},
		},
		{
			name: "two declared statuses share a code",
			codes: []spec.ExitCode{
				{Code: 0, Category: "OK"},
				{Code: 1, Category: "INTERNAL_CLI_ERROR"},
				{Code: 2, Category: "BAD_USER_INPUT_ERROR"},
				{Code: 77, Category: "UNAUTHENTICATED_ERROR"},
				{Code: 77, Category: "UNAUTHORIZED_ERROR"},
			},
			wantErr: []string{"exit code 77", "UNAUTHENTICATED_ERROR", "UNAUTHORIZED_ERROR"},
		},
		{
			name: "declared categories colliding with each other",
			codes: []spec.ExitCode{
				{Code: 0, Category: "OK"},
				{Code: 4, Category: "BAD_USER_INPUT_ERROR"},
				{Code: 4, Category: "INTERNAL_CLI_ERROR"},
			},
			wantErr: []string{"exit code 4", "BAD_USER_INPUT_ERROR", "INTERNAL_CLI_ERROR"},
		},
		{
			name:    "an undeclared default does not collide with itself",
			codes:   []spec.ExitCode{{Code: 0, Category: "OK"}},
			want:    spec.ResolvedExitCodes{OK: 0, Internal: 1, BadUserInput: 2},
			wantErr: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := spec.ResolveExitCodes(tt.codes)
			if tt.wantErr == nil {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if !reflect.DeepEqual(got, tt.want) {
					t.Fatalf("got %+v, want %+v", got, tt.want)
				}
				return
			}
			if err == nil {
				t.Fatalf("expected an error, got values %+v", got)
			}
			for _, s := range tt.wantErr {
				if !strings.Contains(err.Error(), s) {
					t.Errorf("error %q does not contain %q", err.Error(), s)
				}
			}
		})
	}
}

func TestResolveExitCodes_ErrorExplainsDefaults(t *testing.T) {
	_, err := spec.ResolveExitCodes([]spec.ExitCode{{Code: 2, Category: "INTERNAL_CLI_ERROR"}})
	if err == nil {
		t.Fatal("expected a collision error")
	}
	// The hint matters: the user never declared BAD_USER_INPUT_ERROR, so they need to be told about
	// the default that caused the collision.
	for _, s := range []string{"OK=0", "INTERNAL_CLI_ERROR=1", "BAD_USER_INPUT_ERROR=2"} {
		if !strings.Contains(err.Error(), s) {
			t.Errorf("error should explain the defaults, missing %q: %v", s, err)
		}
	}
}

func TestExitCodeConstName(t *testing.T) {
	for in, want := range map[string]string{
		"INVALID_CONFIG": "InvalidConfig", "OK": "Ok", "A": "A", "RATE_LIMITED_V2": "RateLimitedV2", "X__Y": "XY",
	} {
		if got := spec.ExitCodeConstName(in); got != want {
			t.Errorf("ExitCodeConstName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestResolveExitCodes_DoesNotMutateInput(t *testing.T) {
	codes := []spec.ExitCode{{Code: 0, Category: "OK", Summary: "fine"}, {Code: 10, Category: "INTERNAL_CLI_ERROR"}}
	if _, err := spec.ResolveExitCodes(codes); err != nil {
		t.Fatal(err)
	}
	if len(codes) != 2 || codes[0].Code != 0 || codes[0].Summary != "fine" || codes[1].Code != 10 {
		t.Fatalf("input was modified: %+v", codes)
	}
}

func TestAlternativeSource_Parse(t *testing.T) {
	tests := []struct {
		in      string
		want    spec.AlternativeSource
		wantErr bool
	}{
		{"$OCLI_DOCS_FORMAT", spec.AlternativeSource{Type: spec.AltSourceEnv, Property: "OCLI_DOCS_FORMAT"}, false},
		{"$_x1", spec.AlternativeSource{Type: spec.AltSourceEnv, Property: "_x1"}, false},
		{"$.docs.format", spec.AlternativeSource{Type: spec.AltSourceFile, Property: "$.docs.format"}, false},
		{"$.cli.output-dir", spec.AlternativeSource{Type: spec.AltSourceFile, Property: "$.cli.output-dir"}, false},
		{"", spec.AlternativeSource{}, true},
		{"$", spec.AlternativeSource{}, true},
		{"$.", spec.AlternativeSource{}, true},
		{"$1A", spec.AlternativeSource{}, true},
		{"${A}", spec.AlternativeSource{}, true},
		{"$.a..b", spec.AlternativeSource{}, true},
		{"$.a b", spec.AlternativeSource{}, true},
		{"$.a[0]", spec.AlternativeSource{}, true},
		{"NAME", spec.AlternativeSource{}, true},
	}
	for _, tt := range tests {
		got, err := spec.ParseAlternativeSource(tt.in)
		if (err != nil) != tt.wantErr {
			t.Errorf("ParseAlternativeSource(%q) error = %v, wantErr %v", tt.in, err, tt.wantErr)
			continue
		}
		if err == nil && got != tt.want {
			t.Errorf("ParseAlternativeSource(%q) = %+v, want %+v", tt.in, got, tt.want)
		}
		if err == nil && got.String() != tt.in {
			t.Errorf("String() = %q, want round trip %q", got.String(), tt.in)
		}
	}
}

func TestAlternativeSource_JSONRoundTrip(t *testing.T) {
	in := []spec.AlternativeSource{
		{Type: spec.AltSourceEnv, Property: "A"},
		{Type: spec.AltSourceFile, Property: "$.b.c"},
	}
	data, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != `["$A","$.b.c"]` {
		t.Fatalf("marshal = %s", data)
	}
	var out []spec.AlternativeSource
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(in, out) {
		t.Fatalf("round trip = %+v, want %+v", out, in)
	}
	if err := json.Unmarshal([]byte(`[{"type":"$ENV","property":"A"}]`), &out); err == nil {
		t.Error("expected the old object form to be rejected")
	}
}

func TestArgumentItem_Validate(t *testing.T) {
	tests := []struct {
		name    string
		arg     spec.ArgumentItem
		wantErr string
	}{
		{"no default", spec.ArgumentItem{Name: "a", Required: true}, ""},
		{"optional with default", spec.ArgumentItem{Name: "a", Default: "x"}, ""},
		{"required with default", spec.ArgumentItem{Name: "a", Required: true, Default: "x"}, "required argument cannot define a default"},
		{"variadic with default", spec.ArgumentItem{Name: "a", Variadic: true, Default: "x"}, "variadic argument cannot define a default"},
		{"passthrough with default", spec.ArgumentItem{Name: "a", Passthrough: true, Default: "x"}, "passthrough argument cannot define a default"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.arg.Validate()
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("got %v, want error containing %q", err, tt.wantErr)
			}
		})
	}
}

func TestDefaultMatchesChoices(t *testing.T) {
	choices := []spec.Choice{{Value: "fast"}, {Value: "slow"}, {Value: uint64(5)}, {Value: true}}
	tests := []struct {
		name string
		def  any
		want bool
	}{
		{"no default", nil, true},
		{"a choice", "fast", true},
		{"not a choice", "medium", false},
		{"integer in any decoder representation", int64(5), true},
		{"boolean", true, true},
		{"list of choices", []string{"fast", "slow"}, true},
		{"list with one non-choice", []string{"fast", "medium"}, false},
	}
	for _, tt := range tests {
		if got := spec.DefaultMatchesChoices(tt.def, choices); got != tt.want {
			t.Errorf("%s: DefaultMatchesChoices(%v) = %v, want %v", tt.name, tt.def, got, tt.want)
		}
	}
	if !spec.DefaultMatchesChoices("anything", nil) {
		t.Error("a default always matches when there are no choices")
	}
}

func TestPassthroughItem_PassthroughArgument(t *testing.T) {
	got := spec.PassthroughItem{Name: "extra", Summary: "s", Description: "d"}.PassthroughArgument()
	want := spec.ArgumentItem{Name: "extra", Type: spec.TypeString, Summary: "s", Description: "d", Passthrough: true}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestAlternativeSource_JSONErrors(t *testing.T) {
	for name, in := range map[string]string{
		"not a string":         `5`,
		"the old object form":  `{"type":"$ENV","property":"A"}`,
		"a malformed string":   `"$.a..b"`,
		"a shell-style string": `"${A}"`,
	} {
		var a spec.AlternativeSource
		if err := json.Unmarshal([]byte(in), &a); err == nil {
			t.Errorf("%s: expected an error decoding %s, got %+v", name, in, a)
		}
	}
}

// YAML documents carry alternative sources in the same string form as JSON ones.
func TestAlternativeSource_YAMLRoundTrip(t *testing.T) {
	type holder struct {
		Sources []spec.AlternativeSource `yaml:"sources"`
	}
	var in holder
	if err := yaml.Unmarshal([]byte("sources:\n  - $OCLI_DOCS_FORMAT\n  - $.docs.format\n"), &in); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	want := []spec.AlternativeSource{
		{Type: spec.AltSourceEnv, Property: "OCLI_DOCS_FORMAT"},
		{Type: spec.AltSourceFile, Property: "$.docs.format"},
	}
	if !reflect.DeepEqual(in.Sources, want) {
		t.Fatalf("decoded %+v, want %+v", in.Sources, want)
	}

	out, err := yaml.Marshal(in)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	if !strings.Contains(string(out), "$OCLI_DOCS_FORMAT") || !strings.Contains(string(out), "$.docs.format") {
		t.Fatalf("expected the string forms in %q", out)
	}
	if strings.Contains(string(out), "type") || strings.Contains(string(out), "property") {
		t.Fatalf("the struct fields must not leak into %q", out)
	}
}

func TestAlternativeSource_YAMLErrors(t *testing.T) {
	type holder struct {
		Sources []spec.AlternativeSource `yaml:"sources"`
	}
	for name, in := range map[string]string{
		"the old object form": "sources:\n  - type: $ENV\n    property: A\n",
		"a malformed string":  "sources:\n  - $.a..b\n",
	} {
		var h holder
		if err := yaml.Unmarshal([]byte(in), &h); err == nil {
			t.Errorf("%s: expected an error, got %+v", name, h)
		}
	}
}

func TestScalarString(t *testing.T) {
	tests := []struct {
		name string
		in   any
		want string
	}{
		{"nil", nil, ""},
		{"string", "fast", "fast"},
		{"bool true", true, "true"},
		{"bool false", false, "false"},
		{"int", 5, "5"},
		{"negative int8", int8(-5), "-5"},
		{"int64", int64(1000000), "1000000"},
		{"uint64 beyond int64", uint64(18446744073709551615), "18446744073709551615"},
		// fmt prints these as 1e+06 and 1.23456789e+08
		{"float64 million", float64(1000000), "1000000"},
		{"float64 nine digits", float64(123456789), "123456789"},
		{"float64 fraction", 1.5, "1.5"},
		{"float64 tiny", 0.000001, "0.000001"},
		{"float32", float32(0.1), "0.1"},
		{"a named string type", namedChoice("fast"), "fast"},
		{"anything else", []int{1, 2}, "[1 2]"},
	}
	for _, tt := range tests {
		if got := spec.ScalarString(tt.in); got != tt.want {
			t.Errorf("%s: ScalarString(%#v) = %q, want %q", tt.name, tt.in, got, tt.want)
		}
	}
}

type namedChoice string

// The same number matches whichever Go type a decoder (or the codec's normalization) gave it: a JSON
// document decodes choices as float64 while the codec normalizes an integer default to int64.
func TestDefaultMatchesChoices_NumbersAcrossDecoderTypes(t *testing.T) {
	tests := []struct {
		name    string
		def     any
		choices []spec.Choice
		want    bool
	}{
		{"int64 default, float64 choice", int64(1000000), []spec.Choice{{Value: float64(1000000)}}, true},
		{"float64 default, uint64 choice", float64(123456789), []spec.Choice{{Value: uint64(123456789)}}, true},
		{"int64 default, int choice", int64(5), []spec.Choice{{Value: 5}}, true},
		{"float64 default, float64 choice", 1.5, []spec.Choice{{Value: 1.5}}, true},
		{"a list of mixed representations", []int64{1000000, 2000000}, []spec.Choice{{Value: float64(1000000)}, {Value: uint64(2000000)}}, true},
		{"a different number", int64(1000001), []spec.Choice{{Value: float64(1000000)}}, false},
		{"a list with a different number", []int64{1000000, 3}, []spec.Choice{{Value: float64(1000000)}}, false},
	}
	for _, tt := range tests {
		if got := spec.DefaultMatchesChoices(tt.def, tt.choices); got != tt.want {
			t.Errorf("%s: DefaultMatchesChoices(%#v) = %v, want %v", tt.name, tt.def, got, tt.want)
		}
	}
}
