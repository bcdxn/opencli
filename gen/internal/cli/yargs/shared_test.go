package yargs

import (
	"testing"
)

func TestToTSType(t *testing.T) {
	tests := []struct {
		typ      string
		variadic bool
		want     string
	}{
		{"string", false, "string"},
		{"integer", false, "number"},
		{"boolean", false, "boolean"},
		{"number", false, "number"},
		{"unknown", false, "string"},
		{"string", true, "string[]"},
		{"integer", true, "number[]"},
	}
	for _, tt := range tests {
		got := toTSType(tt.typ, tt.variadic)
		if got != tt.want {
			t.Errorf("toTSType(%q, %v) = %q, want %q", tt.typ, tt.variadic, got, tt.want)
		}
	}
}
