package yargs

import (
	"testing"
)

func TestHelpDefaultText(t *testing.T) {
	for _, tt := range []struct {
		in   any
		want string
	}{
		{nil, ""},
		{"rex", `(default "rex")`},
		{3, "(default 3)"},
		{1.5, "(default 1.5)"},
		{true, "(default true)"},
	} {
		if got := helpDefaultText(tt.in); got != tt.want {
			t.Errorf("helpDefaultText(%v) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
