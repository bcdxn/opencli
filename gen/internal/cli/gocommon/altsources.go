package gocommon

import (
	"fmt"
	"strings"

	"github.com/bcdxn/opencli/spec"
)

// FormatAltSources formats a slice of spec.AlternativeSource as a Go composite
// literal of the generated AltSource type, for use in generated template code.
func FormatAltSources(sources []spec.AlternativeSource) string {
	if len(sources) == 0 {
		return "nil"
	}
	var parts []string
	for _, s := range sources {
		parts = append(parts, fmt.Sprintf("{Type: %q, Property: %q}", s.Type, s.Property))
	}
	return fmt.Sprintf("[]AltSource{%s}", strings.Join(parts, ", "))
}
