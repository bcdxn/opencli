package gencli

import (
	"reflect"
	"testing"
)

// splitEscapedCommas is emitted into every generated Go CLI; this guards the escaping rules the
// spec documents for variadic environment variables.
func TestSplitEscapedCommas(t *testing.T) {
	tests := []struct {
		in   string
		want []string
	}{
		{"a,b,c", []string{"a", "b", "c"}},
		{" a , b ", []string{"a", "b"}},
		{`a,b\,c`, []string{"a", `b,c`}},
		{`a\\,b`, []string{`a\`, "b"}},
		{`a\\\,b`, []string{`a\,b`}},
		{`a\nb`, []string{`a\nb`}},
		{`trailing\`, []string{`trailing\`}},
		{"a,,b,", []string{"a", "b"}},
		{",", nil},
		{"", nil},
	}
	for _, tt := range tests {
		if got := splitEscapedCommas(tt.in); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("splitEscapedCommas(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
