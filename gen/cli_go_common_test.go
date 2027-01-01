package gen

import (
	"reflect"
	"testing"

	"github.com/bcdxn/opencli/spec"
)

// The pieces both Go generators build a command from are shared, so they are tested once here; the
// generated output of each framework is covered by its own tests and goldens.

func TestNewGoArgEntry(t *testing.T) {
	tests := []struct {
		name     string
		arg      spec.ArgumentItem
		position int
		want     goArgEntry
	}{
		{
			name:     "a plain string argument",
			arg:      spec.ArgumentItem{Name: "path-to-file", Required: true},
			position: 2,
			want:     goArgEntry{Name: "path-to-file", FieldName: "PathToFile", Position: 2, IsRequired: true},
		},
		{
			name:     "a string with choices becomes an enum named after the command",
			arg:      spec.ArgumentItem{Name: "mode", Type: "string", Choices: []spec.Choice{{Value: "fast"}}},
			position: 0,
			want:     goArgEntry{Name: "mode", FieldName: "Mode", TypeName: "PetAddMode"},
		},
		{
			name:     "an integer is parsed, and its choices are checked as numbers rather than an enum",
			arg:      spec.ArgumentItem{Name: "limit", Type: "integer", Choices: []spec.Choice{{Value: 10}, {Value: 25}}, Default: int64(10)},
			position: 1,
			want: goArgEntry{
				Name: "limit", FieldName: "Limit", Position: 1, DefaultLit: "10",
				ParseFn: "parseIntegerArg", Expected: " (expected an integer)", ChoiceLits: []string{"10", "25"},
			},
		},
		{
			name:     "a variadic argument collects the rest",
			arg:      spec.ArgumentItem{Name: "tags", Variadic: true},
			position: 1,
			want:     goArgEntry{Name: "tags", FieldName: "Tags", Position: 1, IsVariadic: true},
		},
		{
			name:     "a passthrough is never variadic positional, parsed or an enum",
			arg:      spec.ArgumentItem{Name: "rest", Passthrough: true, Variadic: true, Type: "integer", Choices: []spec.Choice{{Value: 1}}},
			position: -1,
			want:     goArgEntry{Name: "rest", FieldName: "Rest", Position: -1, IsPassthrough: true},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := newGoArgEntry(tt.arg, tt.position, "PetAdd"); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got  %+v\nwant %+v", got, tt.want)
			}
		})
	}
}

func TestGoFlagEnum(t *testing.T) {
	choices := []spec.Choice{{Value: "tags"}, {Value: "category"}}
	for _, typ := range []string{"string", ""} {
		name, entries := goFlagEnum(spec.FlagItem{Name: "include", Type: typ, Choices: choices}, "Petstore")
		if name != "PetstoreInclude" || len(entries) != 2 || entries[0].ConstName != "PetstoreIncludeTags" || entries[0].Value != "tags" {
			t.Errorf("type %q: got %q %+v", typ, name, entries)
		}
	}
	// only a string flag with choices has an enum
	for _, f := range []spec.FlagItem{
		{Name: "level", Type: "integer", Choices: []spec.Choice{{Value: 1}}},
		{Name: "ratio", Type: "number", Choices: []spec.Choice{{Value: 0.5}}},
		{Name: "on", Type: "boolean", Choices: []spec.Choice{{Value: true}}},
		{Name: "plain", Type: "string"},
	} {
		if name, entries := goFlagEnum(f, "Petstore"); name != "" || entries != nil {
			t.Errorf("flag %q: got %q %+v, want no enum", f.Name, name, entries)
		}
	}
}

func TestNewGoFlagField(t *testing.T) {
	choices := []spec.Choice{{Value: "available"}, {Value: "sold"}}
	tests := []struct {
		name string
		flag spec.FlagItem
		want cliFieldEntry
	}{
		{"a plain flag", spec.FlagItem{Name: "retry-count", Type: "integer"}, cliFieldEntry{FieldName: "RetryCount", GoType: "int64"}},
		{"a repeatable flag is a slice", spec.FlagItem{Name: "tag", Type: "string", Variadic: true}, cliFieldEntry{FieldName: "Tag", GoType: "[]string"}},
		{
			"a string with choices is an enum",
			spec.FlagItem{Name: "status", Type: "string", Choices: choices},
			cliFieldEntry{FieldName: "Status", GoType: "PetAddStatus", TypeName: "PetAddStatus", Choices: goChoiceEntries(choices, "PetAddStatus")},
		},
		{
			"a repeatable string with choices is a slice of its enum",
			spec.FlagItem{Name: "status", Type: "string", Variadic: true, Choices: choices},
			cliFieldEntry{FieldName: "Status", GoType: "[]PetAddStatus", TypeName: "PetAddStatus", IsVariadic: true, Choices: goChoiceEntries(choices, "PetAddStatus")},
		},
		{"an integer with choices stays an int64", spec.FlagItem{Name: "size", Type: "integer", Choices: []spec.Choice{{Value: 10}}}, cliFieldEntry{FieldName: "Size", GoType: "int64"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := newGoFlagField(tt.flag, "PetAdd"); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got  %+v\nwant %+v", got, tt.want)
			}
		})
	}
}

func TestNewGoArgField(t *testing.T) {
	if got, want := newGoArgField(spec.ArgumentItem{Name: "limit", Type: "integer"}, "PetAdd"), (cliFieldEntry{FieldName: "Limit", GoType: "int64"}); !reflect.DeepEqual(got, want) {
		t.Errorf("an integer argument: got %+v, want %+v", got, want)
	}
	got := newGoArgField(spec.ArgumentItem{Name: "mode", Variadic: true, Choices: []spec.Choice{{Value: "fast"}}}, "PetAdd")
	if got.GoType != "[]PetAddMode" || got.TypeName != "PetAddMode" || len(got.Choices) != 1 {
		t.Errorf("a repeatable argument with choices: got %+v", got)
	}
}

func TestAnyBounds(t *testing.T) {
	bounds := func(b [2]int) (int, int) { return b[0], b[1] }
	for name, tt := range map[string]struct {
		flags [][2]int
		want  bool
	}{
		"no flags":                  {nil, false},
		"min of one is the default": {[][2]int{{1, 0}}, false},
		"a min above one":           {[][2]int{{0, 0}, {2, 0}}, true},
		"a max":                     {[][2]int{{0, 0}, {0, 3}}, true},
	} {
		if got := anyBounds(tt.flags, bounds); got != tt.want {
			t.Errorf("%s: anyBounds() = %v, want %v", name, got, tt.want)
		}
	}
}
