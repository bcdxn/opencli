package codegen

import (
	"testing"

	"github.com/bcdxn/opencli/spec"
)

// TestProgramDataAddAltSources verifies what gates emission of the generated config file and its
// JSONPath import.
func TestProgramDataAddAltSources(t *testing.T) {
	env := spec.AlternativeSource{Type: "$ENV", Property: "X"}
	file := spec.AlternativeSource{Type: "$FILE", Property: "$.x"}
	tests := []struct {
		name     string
		flags    [][]spec.AlternativeSource
		wantHas  bool
		wantFile bool
	}{
		{"none", nil, false, false},
		{"env_only", [][]spec.AlternativeSource{{env}}, true, false},
		{"file_only", [][]spec.AlternativeSource{{file}}, true, true},
		{"mixed_across_flags", [][]spec.AlternativeSource{nil, {env, file}}, true, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var program ProgramData
			for _, sources := range tt.flags {
				program.AddAltSources(sources)
			}
			if program.HasAltSources != tt.wantHas || program.HasFileAltSource != tt.wantFile {
				t.Errorf("got (%v, %v), want (%v, %v)", program.HasAltSources, program.HasFileAltSource, tt.wantHas, tt.wantFile)
			}
		})
	}
}
