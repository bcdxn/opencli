package validate

import (
	"strings"
	"testing"

	"github.com/bcdxn/opencli/spec"
)

func TestRunLogicalValidations_ExitCodes(t *testing.T) {
	doc := func(codes ...spec.ExitCode) *spec.Document {
		return &spec.Document{
			Global:   &spec.Global{ExitCodes: codes},
			Commands: &spec.CommandItem{CommandLine: "test", Kind: spec.CommandKindAction},
		}
	}
	ok := spec.ExitCode{Code: 0, Status: "OK"}
	internal := spec.ExitCode{Code: 1, Status: "INTERNAL_CLI_ERROR"}

	tests := []struct {
		name    string
		doc     *spec.Document
		wantErr string
		wantPth string
	}{
		{"none declared", doc(), "", ""},
		{"unique", doc(ok, internal), "", ""},
		{"duplicate status", doc(ok, spec.ExitCode{Code: 5, Status: "OK"}), "duplicate exit code status 'OK'", "global.exitCodes[1]"},
		{"duplicate code", doc(ok, spec.ExitCode{Code: 0, Status: "INTERNAL_CLI_ERROR"}), "duplicate exit code 0", "global.exitCodes[1]"},
		{"declared code collides with default of undeclared status", doc(spec.ExitCode{Code: 2, Status: "INTERNAL_CLI_ERROR"}), "INTERNAL_CLI_ERROR and BAD_USER_INPUT_ERROR are both 2", "global.exitCodes"},
		{"declared code avoids defaults", doc(spec.ExitCode{Code: 10, Status: "INTERNAL_CLI_ERROR"}), "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := runLogicalValidations(tt.doc)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("expected no error, got: %v", err)
				}
				return
			}
			verr, isVerr := err.(*ValidationError)
			if !isVerr || !strings.Contains(verr.Message, tt.wantErr) || verr.Path != tt.wantPth {
				t.Fatalf("got %v, want message containing %q at %q", err, tt.wantErr, tt.wantPth)
			}
		})
	}
}
