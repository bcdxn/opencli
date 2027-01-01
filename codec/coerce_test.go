package codec_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/bcdxn/opencli/codec"
	"github.com/bcdxn/opencli/spec"
)

// The decoders hand the codec the same value in different shapes: YAML gives a positive whole number
// as a uint64 and a negative one as an int64, while JSON gives every number as a float64. A default is
// converted to the Go type its flag or argument declares, so generators never see the difference. These
// tests spell out what each declared type accepts and what it refuses.

// yamlFlag decodes a one-flag spec (see defaultTestSpecYAML) and returns the decoded flag.
func yamlFlag(t *testing.T, fragment string) (spec.FlagItem, error) {
	t.Helper()
	doc, err := codec.UnmarshalYAML(defaultTestSpecYAML(t, fragment))
	if err != nil {
		return spec.FlagItem{}, err
	}
	return doc.Commands.Flags[0], nil
}

// jsonFlag is yamlFlag for a JSON flag object.
func jsonFlag(t *testing.T, object string) (spec.FlagItem, error) {
	t.Helper()
	doc, err := codec.UnmarshalJSON(defaultTestSpecJSON(t, object))
	if err != nil {
		return spec.FlagItem{}, err
	}
	return doc.Commands.Flags[0], nil
}

func TestDefaultCoercion_ScalarsBecomeTheDeclaredType(t *testing.T) {
	tests := []struct {
		name     string
		format   string // "yaml" or "json"
		flag     string
		wantType string
		want     any
	}{
		// string: loosely-typed scalars are written out as text
		{"a string stays a string", "yaml", "{name: f, type: string, default: eu}", "string", "eu"},
		{"a YAML number becomes text", "yaml", "{name: f, type: string, default: 5}", "string", "5"},
		{"a negative YAML number becomes text", "yaml", "{name: f, type: string, default: -5}", "string", "-5"},
		{"a YAML boolean becomes text", "yaml", "{name: f, type: string, default: true}", "string", "true"},
		{"a whole JSON number becomes text without a fraction", "json", `{"name":"f","type":"string","default":5}`, "string", "5"},
		{"a fractional JSON number becomes text", "json", `{"name":"f","type":"string","default":1.5}`, "string", "1.5"},
		{"a JSON boolean becomes text", "json", `{"name":"f","type":"string","default":false}`, "string", "false"},

		// integer
		{"a positive YAML integer", "yaml", "{name: f, type: integer, default: 7}", "integer", int64(7)},
		{"a negative YAML integer", "yaml", "{name: f, type: integer, default: -7}", "integer", int64(-7)},
		{"a JSON integer", "json", `{"name":"f","type":"integer","default":7}`, "integer", int64(7)},
		{"a JSON integer written with a fraction of zero", "json", `{"name":"f","type":"integer","default":7.0}`, "integer", int64(7)},

		// number
		{"a YAML integer for a number", "yaml", "{name: f, type: number, default: 2}", "number", float64(2)},
		{"a negative YAML integer for a number", "yaml", "{name: f, type: number, default: -2}", "number", float64(-2)},
		{"a YAML fraction", "yaml", "{name: f, type: number, default: 2.5}", "number", 2.5},
		{"a JSON number", "json", `{"name":"f","type":"number","default":2.5}`, "number", 2.5},

		// boolean
		{"a YAML boolean", "yaml", "{name: f, type: boolean, default: true}", "boolean", true},
		{"a JSON boolean", "json", `{"name":"f","type":"boolean","default":false}`, "boolean", false},

		// no default stays no default, whatever the type
		{"no string default", "yaml", "{name: f, type: string}", "string", nil},
		{"no integer default", "yaml", "{name: f, type: integer}", "integer", nil},
		{"no number default", "yaml", "{name: f, type: number}", "number", nil},
		{"no boolean default", "yaml", "{name: f, type: boolean}", "boolean", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var (
				flag spec.FlagItem
				err  error
			)
			if tt.format == "yaml" {
				flag, err = yamlFlag(t, tt.flag)
			} else {
				flag, err = jsonFlag(t, tt.flag)
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if flag.Type != tt.wantType || !reflect.DeepEqual(flag.Default, tt.want) {
				t.Fatalf("got type %q default %#v, want type %q default %#v", flag.Type, flag.Default, tt.wantType, tt.want)
			}
		})
	}
}

func TestDefaultCoercion_ListsBecomeSlicesOfTheDeclaredType(t *testing.T) {
	tests := []struct {
		name string
		flag string
		want any
	}{
		{"negative integers", "{name: f, type: integer, variadic: true, default: [-1, 2]}", []int64{-1, 2}},
		{"negative numbers", "{name: f, type: number, variadic: true, default: [-1, 2.5]}", []float64{-1, 2.5}},
		{"loosely-typed strings", "{name: f, type: string, variadic: true, default: [1, 2.5, true, -3, x]}", []string{"1", "2.5", "true", "-3", "x"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			flag, err := yamlFlag(t, tt.flag)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(flag.Default, tt.want) {
				t.Fatalf("default = %#v, want %#v", flag.Default, tt.want)
			}
		})
	}
}

func TestDefaultCoercion_RefusesWhatTheTypeCannotHold(t *testing.T) {
	tests := []struct {
		name    string
		format  string
		flag    string
		wantErr string
	}{
		// integer
		{"a fraction for an integer", "json", `{"name":"f","type":"integer","default":1.5}`, "invalid integer default"},
		{"an integer too large for 64 bits (YAML)", "yaml", "{name: f, type: integer, default: 18446744073709551615}", "invalid integer default"},
		{"an integer too large for 64 bits (JSON)", "json", `{"name":"f","type":"integer","default":1e30}`, "invalid integer default"},
		{"a boolean for an integer", "yaml", "{name: f, type: integer, default: true}", "invalid integer default"},
		{"an empty entry in an integer list", "yaml", "{name: f, type: integer, variadic: true, default: [1, null]}", "non-integer element"},

		// number
		{"a boolean for a number", "yaml", "{name: f, type: number, default: true}", "invalid number default"},
		{"an empty entry in a number list", "yaml", "{name: f, type: number, variadic: true, default: [1.5, null]}", "non-numeric element"},

		// boolean: only real booleans, so a number or text never changes a flag's meaning
		{"a number for a boolean", "yaml", "{name: f, type: boolean, default: 1}", "invalid boolean default"},
		{"text for a boolean", "yaml", `{name: f, type: boolean, default: "true"}`, "invalid boolean default"},
		{"an empty entry in a boolean list", "yaml", "{name: f, type: boolean, variadic: true, default: [true, null]}", "non-boolean element"},

		// string
		{"an empty entry in a string list", "yaml", "{name: f, type: string, variadic: true, default: [a, null]}", "non-string element"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var err error
			if tt.format == "yaml" {
				_, err = yamlFlag(t, tt.flag)
			} else {
				_, err = jsonFlag(t, tt.flag)
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) || !strings.Contains(err.Error(), `flag "f"`) {
				t.Fatalf("got %v, want an error naming flag \"f\" and containing %q", err, tt.wantErr)
			}
		})
	}
}

// A positional argument's default is held to the same rules as a flag's, and the error names the argument.
func TestDefaultCoercion_ArgumentDefaults(t *testing.T) {
	argSpec := func(arg string) []byte {
		return []byte(`opencliVersion: ` + spec.SchemaVersion + `
info: {title: T, version: 1.0.0, binary: t}
commands:
  t run [x]:
    args:
      - ` + arg + `
`)
	}

	t.Run("accepted", func(t *testing.T) {
		tests := []struct {
			arg  string
			want any
		}{
			{"{name: x, type: integer, default: -4}", int64(-4)},
			{"{name: x, type: number, default: -4}", float64(-4)},
			{"{name: x, type: number, default: 0.25}", 0.25},
			{"{name: x, type: boolean, default: false}", false},
			{"{name: x, type: string, default: 12}", "12"},
			{"{name: x, type: integer}", nil},
		}
		for _, tt := range tests {
			doc, err := codec.UnmarshalYAML(argSpec(tt.arg))
			if err != nil {
				t.Fatalf("%s: unexpected error: %v", tt.arg, err)
			}
			if got := doc.Commands.Commands[0].Args[0].Default; !reflect.DeepEqual(got, tt.want) {
				t.Errorf("%s: default = %#v, want %#v", tt.arg, got, tt.want)
			}
		}
	})

	t.Run("refused", func(t *testing.T) {
		tests := []struct{ arg, wantErr string }{
			{"{name: x, type: integer, default: 1.5}", "invalid integer default"},
			{"{name: x, type: number, default: many}", "invalid number default"},
			{"{name: x, type: boolean, default: yes}", "invalid boolean default"},
			{"{name: x, type: string, default: {a: b}}", "non-string default"},
		}
		for _, tt := range tests {
			_, err := codec.UnmarshalYAML(argSpec(tt.arg))
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) || !strings.Contains(err.Error(), `argument "x"`) {
				t.Errorf("%s: got %v, want an error naming argument \"x\" and containing %q", tt.arg, err, tt.wantErr)
			}
		}
	})
}
