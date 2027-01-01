package gocommon

import (
	"slices"
	"testing"

	"github.com/bcdxn/opencli/spec"
)

func TestGoArgParse(t *testing.T) {
	tests := []struct {
		name         string
		arg          spec.ArgumentItem
		fn, expected string
	}{
		{"integer", spec.ArgumentItem{Type: "integer"}, "parseIntegerArg", " (expected an integer)"},
		{"number", spec.ArgumentItem{Type: "number"}, "parseNumberArg", " (expected a number)"},
		{"boolean", spec.ArgumentItem{Type: "boolean"}, "parseBooleanArg", " (expected true or false)"},
		{"string", spec.ArgumentItem{Type: "string"}, "", ""},
		// Everything after `--` is handed over as text, whatever the declared type.
		{"passthrough_integer", spec.ArgumentItem{Type: "integer", Passthrough: true}, "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fn, expected := goArgParse(tt.arg)
			if fn != tt.fn || expected != tt.expected {
				t.Errorf("goArgParse = (%q, %q), want (%q, %q)", fn, expected, tt.fn, tt.expected)
			}
		})
	}
}

func TestGoArgDefaultLit(t *testing.T) {
	tests := []struct {
		name string
		arg  spec.ArgumentItem
		want string
	}{
		{"none", spec.ArgumentItem{Type: "string"}, ""},
		{"string", spec.ArgumentItem{Type: "string", Default: `say "hi"`}, `"say \"hi\""`},
		{"large_integer", spec.ArgumentItem{Type: "integer", Default: 1000000.0}, "1000000"},
		{"false", spec.ArgumentItem{Type: "boolean", Default: false}, "false"},
		// A default can never apply to these, so none is generated.
		{"required", spec.ArgumentItem{Default: "x", Required: true}, ""},
		{"variadic", spec.ArgumentItem{Default: "x", Variadic: true}, ""},
		{"passthrough", spec.ArgumentItem{Default: "x", Passthrough: true}, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := goArgDefaultLit(tt.arg); got != tt.want {
				t.Errorf("goArgDefaultLit = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestGoFlagChoiceLits(t *testing.T) {
	choices := []spec.Choice{{Value: 1}, {Value: 2}}
	tests := []struct {
		name string
		flag spec.FlagItem
		want []string
	}{
		{"integer", spec.FlagItem{Type: "integer", Choices: choices}, []string{"1", "2"}},
		{"number", spec.FlagItem{Type: "number", Choices: []spec.Choice{{Value: 0.5}}}, []string{"0.5"}},
		{"boolean", spec.FlagItem{Type: "boolean", Choices: []spec.Choice{{Value: true}}}, []string{"true"}},
		{"no_choices", spec.FlagItem{Type: "integer"}, nil},
		// String choices become a generated enum instead.
		{"string", spec.FlagItem{Type: "string", Choices: choices}, nil},
		{"untyped_is_a_string", spec.FlagItem{Choices: choices}, nil},
		{"count", spec.FlagItem{Type: spec.TypeCount, Choices: choices}, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GoFlagChoiceLits(tt.flag); !slices.Equal(got, tt.want) {
				t.Errorf("GoFlagChoiceLits = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestAnyChoiceLits(t *testing.T) {
	lits := func(f FlagEntry) []string { return f.ChoiceLits }
	if AnyChoiceLits(nil, lits) || AnyChoiceLits([]FlagEntry{{}}, lits) {
		t.Error("expected false when no entry has choices")
	}
	if !AnyChoiceLits([]FlagEntry{{}, {ChoiceLits: []string{"1"}}}, lits) {
		t.Error("expected true when a later entry has choices")
	}
}
