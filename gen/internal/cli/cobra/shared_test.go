package cobra

import (
	"strings"
	"testing"
)

func TestCobraSplitAliases(t *testing.T) {
	shorthand, extraShorts, longs := cobraSplitAliases([]string{"v", "verbose", "V", "q", "loud"})
	if shorthand != "v" {
		t.Errorf("shorthand = %q, want %q", shorthand, "v")
	}
	if got := strings.Join(extraShorts, ","); got != "V,q" {
		t.Errorf("extraShorts = %q, want %q", got, "V,q")
	}
	if got := strings.Join(longs, ","); got != "verbose,loud" {
		t.Errorf("longs = %q, want %q", got, "verbose,loud")
	}

	// A flag with only long aliases has no shorthand.
	shorthand, extraShorts, longs = cobraSplitAliases([]string{"verbose"})
	if shorthand != "" || len(extraShorts) != 0 || len(longs) != 1 {
		t.Errorf("long-only case failed: %q %v %v", shorthand, extraShorts, longs)
	}
}
