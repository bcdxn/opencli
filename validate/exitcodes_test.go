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
		{"named codes may precede the one that goes by the category's name", doc(ok, internal, spec.ExitCode{Code: 78, Category: "BAD_USER_INPUT_ERROR", Name: "INVALID_CONFIG"}, spec.ExitCode{Code: 64, Category: "BAD_USER_INPUT_ERROR"}), "", ""},
		{"two unnamed codes in a category", doc(ok, internal, spec.ExitCode{Code: 64, Category: "BAD_USER_INPUT_ERROR"}, spec.ExitCode{Code: 65, Category: "BAD_USER_INPUT_ERROR"}), "the category BAD_USER_INPUT_ERROR already has a code at index 2 that goes by its name", "global.exitCodes[3]"},
		{"an unnamed code and one named after the category", doc(ok, internal, spec.ExitCode{Code: 64, Category: "BAD_USER_INPUT_ERROR", Name: "BAD_USER_INPUT_ERROR"}, spec.ExitCode{Code: 65, Category: "BAD_USER_INPUT_ERROR"}), "already has a code at index 2", "global.exitCodes[3]"},
		{"two unnamed codes in a non-built-in category", doc(ok, spec.ExitCode{Code: 4, Category: "NOT_FOUND_ERROR"}, spec.ExitCode{Code: 5, Category: "NOT_FOUND_ERROR"}), "the category NOT_FOUND_ERROR already has a code", "global.exitCodes[2]"},
		{"a named code cannot take over a built-in code", doc(ok, internal, spec.ExitCode{Code: 2, Category: "BAD_USER_INPUT_ERROR", Name: "INVALID_ARGS"}), "exit code 2 is used by both INVALID_ARGS and BAD_USER_INPUT_ERROR (default)", "global.exitCodes"},
		{"duplicate name", doc(ok, spec.ExitCode{Code: 4, Category: "NOT_FOUND_ERROR", Name: "MISSING"}, spec.ExitCode{Code: 5, Category: "NOT_FOUND_ERROR", Name: "MISSING"}), "duplicate exit code name 'MISSING'", "global.exitCodes[2]"},
		{"names generating the same constant", doc(ok, spec.ExitCode{Code: 4, Category: "NOT_FOUND_ERROR", Name: "NO_PET"}, spec.ExitCode{Code: 5, Category: "NOT_FOUND_ERROR", Name: "NO__PET"}), "both generate the constant", "global.exitCodes"},
		{"name colliding with a built-in constant", doc(ok, spec.ExitCode{Code: 4, Category: "UNAVAILABLE_ERROR", Name: "INTERNAL_ERR"}), "already uses", "global.exitCodes"},
		{"code 0 in another category", doc(ok, spec.ExitCode{Code: 0, Category: "INTERNAL_CLI_ERROR"}), "exit code 0 has the category INTERNAL_CLI_ERROR, but exit code 0 is always the category OK", "global.exitCodes"},
		{"OK with a nonzero code", doc(spec.ExitCode{Code: 3, Category: "OK"}), "exit code 3 has the category OK, but success is always exit code 0", "global.exitCodes"},
		{"a second OK code, skipped by first-declared-wins", doc(ok, spec.ExitCode{Code: 7, Category: "OK", Name: "ALSO_FINE"}), "exit code 7 has the category OK", "global.exitCodes"},
		{"duplicate code", doc(ok, internal, spec.ExitCode{Code: 77, Category: "UNAUTHENTICATED_ERROR"}, spec.ExitCode{Code: 77, Category: "UNAUTHORIZED_ERROR"}), "exit code 77 is used by both UNAUTHENTICATED_ERROR and UNAUTHORIZED_ERROR", "global.exitCodes"},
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

// A document built in code can bypass the schema, so the logical validation rejects an empty argument
// or passthrough name too: either would become an empty field name in the generated code.
func TestRunLogicalValidations_EmptyArgumentNames(t *testing.T) {
	for name, tt := range map[string]struct {
		arg     spec.ArgumentItem
		wantErr string
	}{
		"argument":    {spec.ArgumentItem{Name: ""}, "argument name must not be empty"},
		"passthrough": {spec.ArgumentItem{Name: "", Passthrough: true}, "passthrough name must not be empty"},
	} {
		doc := &spec.Document{Commands: &spec.CommandItem{CommandLine: "test", Kind: spec.CommandKindAction, Args: []spec.ArgumentItem{tt.arg}}}
		err := runLogicalValidations(doc)
		verr, ok := err.(*ValidationError)
		if !ok || verr.Message != tt.wantErr || verr.Path != "command 'test', args[0]" {
			t.Errorf("%s: got %v, want %q at args[0]", name, err, tt.wantErr)
		}
	}
}

// A command's exit codes need unique numbers within the list, like the global ones, but get no implicit
// defaults: the command may list only the codes it can return, and may repeat codes the global list
// already declares.
func TestRunLogicalValidations_CommandExitCodeNumbers(t *testing.T) {
	missing := spec.ExitCode{Code: 4, Category: "NOT_FOUND_ERROR", Name: "MISSING"}
	clash := spec.ExitCode{Code: 4, Category: "CONFLICT_ERROR", Name: "CLASH"}
	other := spec.ExitCode{Code: 5, Category: "CONFLICT_ERROR", Name: "CLASH"}
	command := func(codes ...spec.ExitCode) *spec.CommandItem {
		return &spec.CommandItem{CommandLine: "test run", Kind: spec.CommandKindAction, ExitCodes: codes}
	}

	// the same number with different names and categories is still a duplicate
	err := runLogicalValidations(&spec.Document{Commands: command(missing, clash)})
	verr, ok := err.(*ValidationError)
	if !ok || !strings.Contains(verr.Message, "duplicate exit code 4 (also defined at index 0)") || verr.Path != "command 'test run', exitCodes[1]" {
		t.Fatalf("got %v, want a duplicate exit code 4 error at the command's exitCodes[1]", err)
	}

	for name, doc := range map[string]*spec.Document{
		"distinct numbers": {Commands: command(missing, other)},
		// no implicit defaults are added to the list itself: it may leave out 0, 1 and 2, or list them
		"the built-in codes with their default categories": {Commands: command(spec.ExitCode{Code: 1, Category: "INTERNAL_CLI_ERROR"}, spec.ExitCode{Code: 2, Category: "BAD_USER_INPUT_ERROR"})},
		"a command repeating a global code": {
			Global:   &spec.Global{ExitCodes: []spec.ExitCode{missing}},
			Commands: command(missing),
		},
		"the same number in two commands": {Commands: &spec.CommandItem{
			CommandLine: "test", Kind: spec.CommandKindGroup,
			Commands: []*spec.CommandItem{
				{Segment: "a", CommandLine: "test a", Kind: spec.CommandKindAction, ExitCodes: []spec.ExitCode{missing}},
				{Segment: "b", CommandLine: "test b", Kind: spec.CommandKindAction, ExitCodes: []spec.ExitCode{clash}},
			},
		}},
	} {
		if err := runLogicalValidations(doc); err != nil {
			t.Errorf("%s: expected no error, got: %v", name, err)
		}
	}
}

// A command may restate a global exit code, but a number means the same thing everywhere: it keeps the
// category (and name) it has in the CLI's global exit codes, and a name keeps its number. The defaults
// generated code raises for built-in categories the global list leaves out count as global too.
func TestRunLogicalValidations_CommandExitCodesAgreeWithGlobal(t *testing.T) {
	missing := spec.ExitCode{Code: 4, Category: "NOT_FOUND_ERROR", Name: "MISSING"}
	command := func(codes ...spec.ExitCode) *spec.CommandItem {
		return &spec.CommandItem{CommandLine: "test", Kind: spec.CommandKindGroup, Commands: []*spec.CommandItem{
			{Segment: "run", CommandLine: "test run", Kind: spec.CommandKindAction, ExitCodes: codes},
		}}
	}
	doc := func(global []spec.ExitCode, codes ...spec.ExitCode) *spec.Document {
		return &spec.Document{Global: &spec.Global{ExitCodes: global}, Commands: command(codes...)}
	}

	for name, d := range map[string]*spec.Document{
		"restating a global code exactly":                  doc([]spec.ExitCode{missing}, missing),
		"restating it without a name":                      doc([]spec.ExitCode{missing}, spec.ExitCode{Code: 4, Category: "NOT_FOUND_ERROR"}),
		"naming a global code that has no name":            doc([]spec.ExitCode{{Code: 4, Category: "NOT_FOUND_ERROR"}}, missing),
		"a number the global list does not use":            doc([]spec.ExitCode{missing}, spec.ExitCode{Code: 5, Category: "CONFLICT_ERROR", Name: "CLASH"}),
		"a built-in code with its default category":        doc(nil, spec.ExitCode{Code: 1, Category: "INTERNAL_CLI_ERROR"}),
		"code 1 once the global list moves INTERNAL to 10": doc([]spec.ExitCode{{Code: 10, Category: "INTERNAL_CLI_ERROR"}}, spec.ExitCode{Code: 1, Category: "NOT_FOUND_ERROR"}),
		"no global section at all":                         {Commands: command(missing)},
	} {
		if err := runLogicalValidations(d); err != nil {
			t.Errorf("%s: expected no error, got: %v", name, err)
		}
	}

	for name, tt := range map[string]struct {
		doc     *spec.Document
		wantErr string
	}{
		"the same number in another category": {
			doc([]spec.ExitCode{missing}, spec.ExitCode{Code: 4, Category: "CONFLICT_ERROR", Name: "CLASH"}),
			"exit code 4 is the category CONFLICT_ERROR here but NOT_FOUND_ERROR in the CLI's global exit codes",
		},
		"the same number under another name": {
			doc([]spec.ExitCode{missing}, spec.ExitCode{Code: 4, Category: "NOT_FOUND_ERROR", Name: "ABSENT"}),
			"exit code 4 is named ABSENT here but MISSING in the CLI's global exit codes",
		},
		"a global name on another number": {
			doc([]spec.ExitCode{missing}, spec.ExitCode{Code: 5, Category: "NOT_FOUND_ERROR", Name: "MISSING"}),
			"exit code name MISSING is code 5 here but code 4 in the CLI's global exit codes",
		},
		"a default code in another category": {
			doc(nil, spec.ExitCode{Code: 1, Category: "NOT_FOUND_ERROR"}),
			"exit code 1 is the category NOT_FOUND_ERROR here but INTERNAL_CLI_ERROR in the CLI's global exit codes",
		},
		"the default of a category the global list leaves out": {
			doc([]spec.ExitCode{{Code: 0, Category: "OK"}}, spec.ExitCode{Code: 2, Category: "CONFLICT_ERROR"}),
			"exit code 2 is the category CONFLICT_ERROR here but BAD_USER_INPUT_ERROR in the CLI's global exit codes",
		},
	} {
		err := runLogicalValidations(tt.doc)
		verr, ok := err.(*ValidationError)
		if !ok || !strings.Contains(verr.Message, tt.wantErr) || verr.Path != "command 'test run', exitCodes[0]" {
			t.Errorf("%s: got %v, want %q at the command's exitCodes[0]", name, err, tt.wantErr)
		}
	}
}
