package validate

import (
	"strings"
	"testing"

	"github.com/bcdxn/opencli/spec"
)

func TestValidateFlag(t *testing.T) {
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
			err := ValidateFlag(tt.flag)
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

func TestValidateArgumentRules(t *testing.T) {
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
			err := validateArgumentRules(tt.arg)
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
		if got := defaultMatchesChoices(tt.def, choices); got != tt.want {
			t.Errorf("%s: DefaultMatchesChoices(%v) = %v, want %v", tt.name, tt.def, got, tt.want)
		}
	}
	if !defaultMatchesChoices("anything", nil) {
		t.Error("a default always matches when there are no choices")
	}
}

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
		if got := defaultMatchesChoices(tt.def, tt.choices); got != tt.want {
			t.Errorf("%s: DefaultMatchesChoices(%#v) = %v, want %v", tt.name, tt.def, got, tt.want)
		}
	}
}

func TestValidateChoiceTypes(t *testing.T) {
	str := []spec.Choice{{Value: "a"}}
	tests := []struct {
		name    string
		typ     string
		choices []spec.Choice
		wantErr string
	}{
		{"strings for a string", "string", str, ""},
		{"strings for an untyped one", "", str, ""},
		{"a number for a string", "string", []spec.Choice{{Value: 1}}, "is not a string"},
		{"a bool for an untyped one", "", []spec.Choice{{Value: true}}, "is not a string"},
		{"whole numbers for an integer", "integer", []spec.Choice{{Value: 1}, {Value: int64(2)}, {Value: uint64(3)}, {Value: float64(4)}}, ""},
		{"a fraction for an integer", "integer", []spec.Choice{{Value: 1.5}}, "is not a whole number"},
		{"a string for an integer", "integer", str, "is not a whole number"},
		{"a bool for an integer", "integer", []spec.Choice{{Value: true}}, "is not a whole number"},
		{"numbers for a number", "number", []spec.Choice{{Value: 1}, {Value: 1.5}, {Value: uint8(2)}}, ""},
		{"a string for a number", "number", str, "is not a number"},
		{"booleans for a boolean", "boolean", []spec.Choice{{Value: true}, {Value: false}}, ""},
		{"a number for a boolean", "boolean", []spec.Choice{{Value: 1}}, "is not true or false"},
		{"no choices", "integer", nil, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for name, err := range map[string]error{
				"flag":     ValidateFlag(spec.FlagItem{Name: "x", Type: tt.typ, Choices: tt.choices}),
				"argument": validateArgumentRules(spec.ArgumentItem{Name: "x", Type: tt.typ, Choices: tt.choices}),
			} {
				if tt.wantErr == "" {
					if err != nil {
						t.Fatalf("%s: unexpected error: %v", name, err)
					}
					continue
				}
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) || !strings.Contains(err.Error(), name) {
					t.Fatalf("%s: got %v, want an error containing %q", name, err, tt.wantErr)
				}
			}
		})
	}
}
