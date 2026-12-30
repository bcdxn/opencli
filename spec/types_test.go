package spec_test

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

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
				{Code: 3, Status: "OK"},
				{Code: 10, Status: "INTERNAL_CLI_ERROR"},
				{Code: 64, Status: "BAD_USER_INPUT_ERROR"},
			},
			want: spec.ResolvedExitCodes{OK: 3, Internal: 10, BadUserInput: 64},
		},
		{
			name:  "only OK declared keeps the other defaults",
			codes: []spec.ExitCode{{Code: 5, Status: "OK"}},
			want:  spec.ResolvedExitCodes{OK: 5, Internal: 1, BadUserInput: 2},
		},
		{
			name:  "only INTERNAL_CLI_ERROR declared keeps the other defaults",
			codes: []spec.ExitCode{{Code: 10, Status: "INTERNAL_CLI_ERROR"}},
			want:  spec.ResolvedExitCodes{OK: 0, Internal: 10, BadUserInput: 2},
		},
		{
			name:  "only BAD_USER_INPUT_ERROR declared keeps the other defaults",
			codes: []spec.ExitCode{{Code: 64, Status: "BAD_USER_INPUT_ERROR"}},
			want:  spec.ResolvedExitCodes{OK: 0, Internal: 1, BadUserInput: 64},
		},
		{
			name: "statuses generated code never raises are accepted when their codes are free",
			codes: []spec.ExitCode{
				{Code: 77, Status: "UNAUTHORIZED_ERROR"},
				{Code: 130, Status: "CANCELED_ERROR"},
			},
			want: spec.ResolvedExitCodes{OK: 0, Internal: 1, BadUserInput: 2},
		},
		{
			name: "swapping the default codes is allowed",
			codes: []spec.ExitCode{
				{Code: 2, Status: "INTERNAL_CLI_ERROR"},
				{Code: 1, Status: "BAD_USER_INPUT_ERROR"},
			},
			want: spec.ResolvedExitCodes{OK: 0, Internal: 2, BadUserInput: 1},
		},
		{
			name:    "declared code collides with the default of OK",
			codes:   []spec.ExitCode{{Code: 0, Status: "INTERNAL_CLI_ERROR"}},
			wantErr: []string{"exit code 0", "INTERNAL_CLI_ERROR", "OK (default)"},
		},
		{
			name:    "declared code collides with the default of INTERNAL_CLI_ERROR",
			codes:   []spec.ExitCode{{Code: 1, Status: "UNAUTHENTICATED_ERROR"}},
			wantErr: []string{"exit code 1", "UNAUTHENTICATED_ERROR", "INTERNAL_CLI_ERROR (default)"},
		},
		{
			name:    "declared code collides with the default of BAD_USER_INPUT_ERROR",
			codes:   []spec.ExitCode{{Code: 2, Status: "INTERNAL_CLI_ERROR"}},
			wantErr: []string{"exit code 2", "INTERNAL_CLI_ERROR", "BAD_USER_INPUT_ERROR (default)"},
		},
		{
			name: "two declared statuses share a code",
			codes: []spec.ExitCode{
				{Code: 0, Status: "OK"},
				{Code: 1, Status: "INTERNAL_CLI_ERROR"},
				{Code: 2, Status: "BAD_USER_INPUT_ERROR"},
				{Code: 77, Status: "UNAUTHENTICATED_ERROR"},
				{Code: 77, Status: "UNAUTHORIZED_ERROR"},
			},
			wantErr: []string{"exit code 77", "UNAUTHENTICATED_ERROR", "UNAUTHORIZED_ERROR"},
		},
		{
			name: "all three declared and colliding with each other",
			codes: []spec.ExitCode{
				{Code: 4, Status: "OK"},
				{Code: 4, Status: "BAD_USER_INPUT_ERROR"},
				{Code: 9, Status: "INTERNAL_CLI_ERROR"},
			},
			wantErr: []string{"exit code 4", "OK", "BAD_USER_INPUT_ERROR"},
		},
		{
			name:    "an undeclared default does not collide with itself",
			codes:   []spec.ExitCode{{Code: 0, Status: "OK"}},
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
				if got != tt.want {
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
	_, err := spec.ResolveExitCodes([]spec.ExitCode{{Code: 2, Status: "INTERNAL_CLI_ERROR"}})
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

func TestResolveExitCodes_DoesNotMutateInput(t *testing.T) {
	codes := []spec.ExitCode{{Code: 3, Status: "OK", Summary: "fine"}, {Code: 10, Status: "INTERNAL_CLI_ERROR"}}
	if _, err := spec.ResolveExitCodes(codes); err != nil {
		t.Fatal(err)
	}
	if len(codes) != 2 || codes[0].Code != 3 || codes[0].Summary != "fine" || codes[1].Code != 10 {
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
