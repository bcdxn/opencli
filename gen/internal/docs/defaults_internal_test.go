package docs

import (
	"testing"
)

func TestDocDefault(t *testing.T) {
	tests := []struct {
		in   any
		want string
	}{
		{"rex", "rex"},
		{int64(5), "5"},
		{float64(1000000), "1000000"}, // never 1e+06
		{2.5, "2.5"},
		{true, "true"},
		{[]string{"a", "b"}, "[a b]"},
		{[]float64{1000000, 2.5}, "[1000000 2.5]"},
		{[]int64{}, "[]"},
	}
	for _, tt := range tests {
		if got := docDefault(tt.in); got != tt.want {
			t.Errorf("docDefault(%#v) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
