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
	ok := spec.ExitCode{Code: 0, Category: "OK"}
	internal := spec.ExitCode{Code: 1, Category: "INTERNAL_CLI_ERROR"}

	tests := []struct {
		name    string
		doc     *spec.Document
		wantErr string
		wantPth string
	}{
		{"none declared", doc(), "", ""},
		{"unique", doc(ok, internal), "", ""},
		{"codes may share a category", doc(ok, internal, spec.ExitCode{Code: 64, Category: "BAD_USER_INPUT_ERROR"}, spec.ExitCode{Code: 78, Category: "BAD_USER_INPUT_ERROR", Name: "INVALID_CONFIG"}), "", ""},
		{"duplicate name", doc(ok, spec.ExitCode{Code: 4, Category: "NOT_FOUND_ERROR", Name: "MISSING"}, spec.ExitCode{Code: 5, Category: "NOT_FOUND_ERROR", Name: "MISSING"}), "duplicate exit code name 'MISSING'", "global.exitCodes[2]"},
		{"names generating the same constant", doc(ok, spec.ExitCode{Code: 4, Category: "NOT_FOUND_ERROR", Name: "NO_PET"}, spec.ExitCode{Code: 5, Category: "NOT_FOUND_ERROR", Name: "NO__PET"}), "both generate the constant", "global.exitCodes"},
		{"name colliding with a built-in constant", doc(ok, spec.ExitCode{Code: 4, Category: "UNAVAILABLE_ERROR", Name: "INTERNAL_ERR"}), "already uses", "global.exitCodes"},
		{"duplicate code", doc(ok, spec.ExitCode{Code: 0, Category: "INTERNAL_CLI_ERROR"}), "exit code 0 is used by both OK and INTERNAL_CLI_ERROR", "global.exitCodes"},
		{"declared code collides with default of undeclared status", doc(spec.ExitCode{Code: 2, Category: "INTERNAL_CLI_ERROR"}), "exit code 2 is used by both INTERNAL_CLI_ERROR and BAD_USER_INPUT_ERROR (default)", "global.exitCodes"},
		{"other status collides with default of undeclared status", doc(ok, spec.ExitCode{Code: 1, Category: "UNAUTHENTICATED_ERROR"}), "exit code 1 is used by both UNAUTHENTICATED_ERROR and INTERNAL_CLI_ERROR (default)", "global.exitCodes"},
		{"non-generator statuses sharing a code", doc(ok, internal, spec.ExitCode{Code: 77, Category: "UNAUTHENTICATED_ERROR"}, spec.ExitCode{Code: 77, Category: "UNAUTHORIZED_ERROR"}), "exit code 77 is used by both", "global.exitCodes"},
		{"declared code avoids defaults", doc(spec.ExitCode{Code: 10, Category: "INTERNAL_CLI_ERROR"}), "", ""},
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

func TestRunLogicalValidations_CommandExitCodeNames(t *testing.T) {
	dup := []spec.ExitCode{
		{Code: 4, Category: "NOT_FOUND_ERROR", Name: "MISSING"},
		{Code: 5, Category: "CONFLICT_ERROR", Name: "MISSING"},
	}
	doc := &spec.Document{Commands: &spec.CommandItem{CommandLine: "test run", Kind: spec.CommandKindAction, ExitCodes: dup}}
	err := runLogicalValidations(doc)
	verr, ok := err.(*ValidationError)
	if !ok || !strings.Contains(verr.Message, "duplicate exit code name 'MISSING'") || verr.Path != "command 'test run', exitCodes[1]" {
		t.Fatalf("got %v, want duplicate exit code name error at the command's exitCodes[1]", err)
	}

	// The same name in the global list and a command list is fine: command lists document the codes
	// a command can return and may repeat a global one.
	doc = &spec.Document{
		Global:   &spec.Global{ExitCodes: dup[:1]},
		Commands: &spec.CommandItem{CommandLine: "test run", Kind: spec.CommandKindAction, ExitCodes: dup[:1]},
	}
	if err := runLogicalValidations(doc); err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
}

// The argument rules are also enforced on a document that did not come through the schema (e.g. one
// built in code): a default needs an optional, non-variadic, non-passthrough argument.
func TestRunLogicalValidations_ArgumentDefaultRules(t *testing.T) {
	for name, arg := range map[string]spec.ArgumentItem{
		"required":    {Name: "path", Required: true, Default: "x"},
		"variadic":    {Name: "path", Variadic: true, Default: "x"},
		"passthrough": {Name: "path", Passthrough: true, Default: "x"},
	} {
		doc := &spec.Document{Commands: &spec.CommandItem{CommandLine: "test", Kind: spec.CommandKindAction, Args: []spec.ArgumentItem{arg}}}
		err := runLogicalValidations(doc)
		verr, ok := err.(*ValidationError)
		if !ok || !strings.Contains(verr.Message, "cannot define a default") || verr.Path != "command 'test', args[0]" {
			t.Errorf("%s: got %v, want a default-rule error at args[0]", name, err)
		}
	}
}
