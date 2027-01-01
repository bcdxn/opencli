package gocommon

import (
	"testing"
)

func TestGoDefaultLiteral(t *testing.T) {
	tests := []struct {
		in   any
		want string
	}{
		{"./pet.json", `"./pet.json"`},
		{`a"b`, `"a\"b"`},
		{int64(5), "5"},
		{2.5, "2.5"},
		{float64(1000000), "1000000"}, // never 1e+06
		{true, "true"},
		{false, "false"},
	}
	for _, tt := range tests {
		if got := GoDefaultLiteral(tt.in); got != tt.want {
			t.Errorf("goDefaultLiteral(%#v) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
