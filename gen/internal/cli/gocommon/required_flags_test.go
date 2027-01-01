package gocommon

import (
	"testing"

	"github.com/bcdxn/opencli/spec"
)

func TestRequiredFlagHint(t *testing.T) {
	for name, tt := range map[string]struct {
		sources []spec.AlternativeSource
		want    string
	}{
		"no sources":    {nil, ""},
		"env":           {[]spec.AlternativeSource{{Type: "$ENV", Property: "APP_TOKEN"}}, "or set $APP_TOKEN"},
		"env then file": {[]spec.AlternativeSource{{Type: "$ENV", Property: "APP_TOKEN"}, {Type: "$FILE", Property: "$.auth.token"}}, "or set $APP_TOKEN or config property $.auth.token"},
	} {
		t.Run(name, func(t *testing.T) {
			if got := RequiredFlagHint(tt.sources); got != tt.want {
				t.Errorf("requiredFlagHint = %q, want %q", got, tt.want)
			}
		})
	}
}
