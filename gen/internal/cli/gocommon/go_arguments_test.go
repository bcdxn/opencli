package gocommon

import (
	"testing"

	"github.com/bcdxn/opencli/spec"
)

func TestGoArgTypes(t *testing.T) {
	tests := []struct {
		name     string
		arg      spec.ArgumentItem
		typeName string
		want     string
	}{
		{"plain", spec.ArgumentItem{}, "", "string"},
		{"variadic", spec.ArgumentItem{Variadic: true}, "", "[]string"},
		{"passthrough", spec.ArgumentItem{Passthrough: true}, "", "[]string"},
		{"choices", spec.ArgumentItem{}, "Color", "Color"},
		{"variadic choices", spec.ArgumentItem{Variadic: true}, "Color", "[]Color"},
		{"passthrough ignores choices", spec.ArgumentItem{Passthrough: true}, "Color", "[]string"},
		{"integer", spec.ArgumentItem{Type: "integer"}, "", "int64"},
		{"number", spec.ArgumentItem{Type: "number"}, "", "float64"},
		{"boolean", spec.ArgumentItem{Type: "boolean"}, "", "bool"},
		{"variadic integer", spec.ArgumentItem{Type: "integer", Variadic: true}, "", "[]int64"},
		{"variadic boolean", spec.ArgumentItem{Type: "boolean", Variadic: true}, "", "[]bool"},
		{"passthrough is always strings", spec.ArgumentItem{Type: "integer", Passthrough: true}, "", "[]string"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := goArgFieldType(tt.arg, tt.typeName); got != tt.want {
				t.Errorf("goArgFieldType = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestPositionalArgIndexes(t *testing.T) {
	// passthrough arguments are not positional, wherever they are declared
	args := []spec.ArgumentItem{{Name: "a"}, {Name: "rest", Passthrough: true}, {Name: "b"}, {Name: "c", Variadic: true}}
	got := PositionalArgIndexes(args)
	want := []int{0, -1, 1, 2}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("positionalArgIndexes = %v, want %v", got, want)
		}
	}
}

func TestNewGoArgEntry_Bounds(t *testing.T) {
	got := NewGoArgEntry(spec.ArgumentItem{Name: "f", Variadic: true, MinItems: 1, MaxItems: 3}, 0, "Cmd")
	if got.MinItems != 1 || got.MaxItems != 3 {
		t.Errorf("variadic bounds = %d, %d; want 1, 3", got.MinItems, got.MaxItems)
	}
	got = NewGoArgEntry(spec.ArgumentItem{Name: "f", MinItems: 1, MaxItems: 3}, 0, "Cmd")
	if got.MinItems != 0 || got.MaxItems != 0 {
		t.Errorf("a non-variadic argument must not carry bounds, got %d, %d", got.MinItems, got.MaxItems)
	}
}
