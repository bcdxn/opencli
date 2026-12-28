package gen

import (
	"strings"
	"testing"

	"github.com/bcdxn/opencli/codec"
	"github.com/bcdxn/opencli/spec"
)

func TestResolveExitCodes(t *testing.T) {
	t.Run("defaults without exitCodes", func(t *testing.T) {
		got := resolveExitCodes(nil)
		if got != (exitCodeValues{OK: 0, Internal: 1, BadUserInput: 2}) {
			t.Fatalf("unexpected defaults: %+v", got)
		}
	})
	t.Run("spec values override by status", func(t *testing.T) {
		got := resolveExitCodes([]spec.ExitCode{
			{Code: 0, Status: "OK"},
			{Code: 10, Status: "INTERNAL_CLI_ERROR"},
			{Code: 64, Status: "BAD_USER_INPUT_ERROR"},
			{Code: 77, Status: "UNAUTHORIZED_ERROR"},
		})
		if got != (exitCodeValues{OK: 0, Internal: 10, BadUserInput: 64}) {
			t.Fatalf("unexpected values: %+v", got)
		}
	})
	t.Run("missing status keeps default", func(t *testing.T) {
		got := resolveExitCodes([]spec.ExitCode{{Code: 64, Status: "BAD_USER_INPUT_ERROR"}})
		if got != (exitCodeValues{OK: 0, Internal: 1, BadUserInput: 64}) {
			t.Fatalf("unexpected values: %+v", got)
		}
	})
}

func TestCLI_CustomExitCodes(t *testing.T) {
	doc, err := unmarshalExitCodesSpec()
	if err != nil {
		t.Fatal(err)
	}
	want := map[CLIFramework][]string{
		CobraFramework:     {"ExitCodeOK              int = 3", "ExitCodeInternalErr     int = 10", "ExitCodeBadUserInputErr int = 64"},
		UrfaveCliFramework: {"ExitCodeOK              int = 3", "ExitCodeInternalErr     int = 10", "ExitCodeBadUserInputErr int = 64"},
		YargsFramework:     {"OK: 3,", "InternalErr: 10,", "BadUserInputErr: 64,"},
	}
	for fw, snippets := range want {
		t.Run(string(fw), func(t *testing.T) {
			files, err := CLI(doc, GenCLIWithFramework(fw))
			if err != nil {
				t.Fatal(err)
			}
			var errs string
			for path, c := range files {
				if strings.HasSuffix(path, "errors.gen.go") || strings.HasSuffix(path, "errors.ts") {
					errs = string(c)
				}
				if fw == YargsFramework && strings.Contains(string(c), "process.exit(0)") {
					t.Errorf("%s still hard-codes process.exit(0)", path)
				}
			}
			for _, s := range snippets {
				if !strings.Contains(errs, s) {
					t.Errorf("errors file missing %q:\n%s", s, errs)
				}
			}
		})
	}
}

func unmarshalExitCodesSpec() (*spec.Document, error) {
	doc, err := codec.UnmarshalYAML(globalFlagsYAML)
	if err != nil {
		return nil, err
	}
	doc.Global.ExitCodes = []spec.ExitCode{
		{Code: 3, Status: "OK", Summary: "ok"},
		{Code: 10, Status: "INTERNAL_CLI_ERROR", Summary: "internal"},
		{Code: 64, Status: "BAD_USER_INPUT_ERROR", Summary: "input"},
	}
	return doc, nil
}

func TestCLI_ExitCodeCollisionWithDefault(t *testing.T) {
	doc, err := unmarshalExitCodesSpec()
	if err != nil {
		t.Fatal(err)
	}
	// INTERNAL_CLI_ERROR = 2 collides with the default of the undeclared BAD_USER_INPUT_ERROR.
	doc.Global.ExitCodes = []spec.ExitCode{{Code: 2, Status: "INTERNAL_CLI_ERROR"}}
	for _, fw := range []CLIFramework{CobraFramework, UrfaveCliFramework, YargsFramework} {
		if _, err := CLI(doc, GenCLIWithFramework(fw)); err == nil || !strings.Contains(err.Error(), "exit code 2 is used by both") {
			t.Errorf("%s: expected collision error, got %v", fw, err)
		}
	}
}
