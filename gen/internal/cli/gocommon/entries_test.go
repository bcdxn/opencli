package gocommon

import "testing"

func TestCommandNames(t *testing.T) {
	tests := []struct {
		name                            string
		segments                        []string
		funcName, specFuncName, outPath string
	}{
		{"no_segments", nil, "NewCmdRoot", "getSpecRootCmd", "gencli/cmd_root.gen.go"},
		{"binary", []string{"petstore"}, "NewCmdPetstore", "getSpecPetstoreCmd", "gencli/cmd_petstore.gen.go"},
		// Dashes and underscores can appear in neither a Go identifier nor, by convention, the file name.
		{
			"nested_with_separators", []string{"petstore", "pet", "find-by_status"},
			"NewCmdPetstorePetFindByStatus", "getSpecPetstorePetFindByStatusCmd", "gencli/cmd_petstore_pet_findbystatus.gen.go",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CommandFuncName(tt.segments); got != tt.funcName {
				t.Errorf("CommandFuncName = %q, want %q", got, tt.funcName)
			}
			if got := GetSpecFuncName(tt.segments); got != tt.specFuncName {
				t.Errorf("GetSpecFuncName = %q, want %q", got, tt.specFuncName)
			}
			if got := CommandOutPath(tt.segments); got != tt.outPath {
				t.Errorf("CommandOutPath = %q, want %q", got, tt.outPath)
			}
		})
	}
}
