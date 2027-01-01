package gocommon

import (
	"testing"
)

func TestToGoType(t *testing.T) {
	tests := []struct {
		typ      string
		variadic bool
		want     string
	}{
		{"string", false, "string"},
		{"integer", false, "int64"},
		{"boolean", false, "bool"},
		{"number", false, "float64"},
		{"unknown", false, "string"},
		{"string", true, "[]string"},
		{"integer", true, "[]int64"},
	}
	for _, tt := range tests {
		got := ToGoType(tt.typ, tt.variadic)
		if got != tt.want {
			t.Errorf("toGoType(%q, %v) = %q, want %q", tt.typ, tt.variadic, got, tt.want)
		}
	}
}
