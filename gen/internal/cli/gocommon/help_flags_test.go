package gocommon

import (
	"testing"

	"github.com/bcdxn/opencli/spec"
)

var (
	envSource  = spec.AlternativeSource{Type: "$ENV", Property: "REPRO_TOKEN"}
	fileSource = spec.AlternativeSource{Type: "$FILE", Property: "$.auth.token"}
)

func TestFormatSpecAltSources(t *testing.T) {
	if got, want := FormatSpecAltSources(nil), "[]spec.AlternativeSource{}"; got != want {
		t.Errorf("formatSpecAltSources(nil) = %q, want %q", got, want)
	}
	got := FormatSpecAltSources([]spec.AlternativeSource{envSource, fileSource})
	want := `[]spec.AlternativeSource{{Type: "$ENV", Property: "REPRO_TOKEN"}, {Type: "$FILE", Property: "$.auth.token"}}`
	if got != want {
		t.Errorf("formatSpecAltSources() = %q, want %q", got, want)
	}
}
