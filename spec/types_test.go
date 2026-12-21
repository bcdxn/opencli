package spec_test

import (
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
