package gen

import (
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/bcdxn/opencli/codec"
	"github.com/bcdxn/opencli/spec"
)

var processExitRe = regexp.MustCompile(`process\.exit\(([^)]*)\)`)

func TestResolveExitCodes(t *testing.T) {
	t.Run("defaults without exitCodes", func(t *testing.T) {
		_, got, err := resolveExitCodes(&spec.Document{})
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, exitCodeValues{OK: 0, Internal: 1, BadUserInput: 2}) {
			t.Fatalf("unexpected defaults: %+v", got)
		}
	})
	t.Run("spec values override by category", func(t *testing.T) {
		_, got, err := resolveExitCodes(&spec.Document{Global: &spec.Global{ExitCodes: []spec.ExitCode{
			{Code: 0, Category: "OK"},
			{Code: 10, Category: "INTERNAL_CLI_ERROR"},
			{Code: 64, Category: "BAD_USER_INPUT_ERROR"},
			{Code: 77, Category: "UNAUTHORIZED_ERROR"},
		}}})
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, exitCodeValues{OK: 0, Internal: 10, BadUserInput: 64}) {
			t.Fatalf("unexpected values: %+v", got)
		}
	})
	t.Run("missing category keeps default", func(t *testing.T) {
		_, got, err := resolveExitCodes(&spec.Document{Global: &spec.Global{ExitCodes: []spec.ExitCode{{Code: 64, Category: "BAD_USER_INPUT_ERROR"}}}})
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, exitCodeValues{OK: 0, Internal: 1, BadUserInput: 64}) {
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
		CobraFramework:     {"ExitCodeOK              int = 0", "ExitCodeInternalErr     int = 10", "ExitCodeBadUserInputErr int = 64"},
		UrfaveCliFramework: {"ExitCodeOK              int = 0", "ExitCodeInternalErr     int = 10", "ExitCodeBadUserInputErr int = 64"},
		YargsFramework:     {"OK: 0,", "InternalErr: 10,", "BadUserInputErr: 64,"},
	}
	for fw, snippets := range want {
		t.Run(string(fw), func(t *testing.T) {
			files, err := CLI(doc, GenCLIWithFramework(fw))
			if err != nil {
				t.Fatal(err)
			}
			var errs string
			for path, c := range files {
				if strings.HasSuffix(path, "errors.gen.go") || strings.HasSuffix(path, "errors.gen.ts") {
					errs = string(c)
				}
				if fw != YargsFramework {
					continue
				}
				// Every exit must come from the spec's codes, never a literal.
				for _, m := range processExitRe.FindAllStringSubmatch(string(c), -1) {
					if arg := m[1]; !strings.HasPrefix(arg, "ExitCode.") && arg != "err.code" {
						t.Errorf("%s: process.exit(%s) does not use a spec exit code", path, arg)
					}
				}
				// A successful run falls off the end of run(), so it must set the success code itself.
				if strings.HasSuffix(path, "gencli/run.gen.ts") && !strings.Contains(string(c), "process.exitCode = ExitCode.OK;") {
					t.Errorf("%s never applies the OK exit code on success", path)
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
		{Code: 0, Category: "OK", Summary: "ok"},
		{Code: 10, Category: "INTERNAL_CLI_ERROR", Summary: "internal"},
		{Code: 64, Category: "BAD_USER_INPUT_ERROR", Summary: "input"},
	}
	return doc, nil
}

func TestCLI_ExitCodeCollisionWithDefault(t *testing.T) {
	doc, err := unmarshalExitCodesSpec()
	if err != nil {
		t.Fatal(err)
	}
	// INTERNAL_CLI_ERROR = 2 collides with the default of the undeclared BAD_USER_INPUT_ERROR.
	doc.Global.ExitCodes = []spec.ExitCode{{Code: 2, Category: "INTERNAL_CLI_ERROR"}}
	opts := &genCLIOptions{ModuleVersion: "test", Strict: true}
	generators := map[string]func(*spec.Document, *genCLIOptions) (map[string][]byte, error){
		"cobra":  genCLICobra,
		"urfave": genCLIUrfaveCli,
		"yargs":  genCLIYargs,
	}
	// Call each generator directly: they must reject collisions themselves, not rely on CLI.
	for name, gen := range generators {
		if _, err := gen(doc, opts); err == nil || !strings.Contains(err.Error(), "exit code 2 is used by both") {
			t.Errorf("%s: expected collision error, got %v", name, err)
		}
	}
	for _, fw := range []CLIFramework{CobraFramework, UrfaveCliFramework, YargsFramework} {
		if _, err := CLI(doc, GenCLIWithFramework(fw)); err == nil {
			t.Errorf("%s: CLI accepted colliding exit codes", fw)
		}
	}
}

// A code with a name gets a constant in every framework's generated errors file; the built-in
// constants resolve to the code that goes by the category's name, wherever it is declared.
func TestCLI_NamedExitCodes(t *testing.T) {
	doc, err := unmarshalExitCodesSpec()
	if err != nil {
		t.Fatal(err)
	}
	doc.Global.ExitCodes = []spec.ExitCode{
		{Code: 0, Category: "OK", Summary: "ok"},
		{Code: 1, Category: "INTERNAL_CLI_ERROR", Summary: "internal"},
		// declared before the code that goes by the category's name, which is still the one used
		{Code: 78, Category: "BAD_USER_INPUT_ERROR", Name: "INVALID_CONFIG", Summary: "bad config"},
		{Code: 2, Category: "BAD_USER_INPUT_ERROR", Summary: "input"},
		{Code: 4, Category: "NOT_FOUND_ERROR", Name: "PET_NOT_FOUND", Summary: "no such pet"},
	}
	want := map[CLIFramework][]string{
		CobraFramework:     {"ExitCodeBadUserInputErr int = 2", "ExitCodeInvalidConfig int = 78", "ExitCodePetNotFound int = 4"},
		UrfaveCliFramework: {"ExitCodeBadUserInputErr int = 2", "ExitCodeInvalidConfig int = 78", "ExitCodePetNotFound int = 4"},
		YargsFramework:     {"BadUserInputErr: 2,", "InvalidConfig: 78,", "PetNotFound: 4,"},
	}
	for fw, snippets := range want {
		t.Run(string(fw), func(t *testing.T) {
			files, err := CLI(doc, GenCLIWithFramework(fw))
			if err != nil {
				t.Fatal(err)
			}
			var errs string
			for path, c := range files {
				if strings.HasSuffix(path, "errors.gen.go") || strings.HasSuffix(path, "errors.gen.ts") {
					errs = string(c)
				}
			}
			requireContains(t, string(fw)+" errors", errs, snippets...)
		})
	}
}

// Success is always exit code 0: a document that did not come through the schema cannot make the
// generated CLI exit with another success status, or report 0 for a failure.
func TestCLI_SuccessIsAlwaysExitCodeZero(t *testing.T) {
	for name, codes := range map[string][]spec.ExitCode{
		"OK with a nonzero code": {{Code: 3, Category: "OK", Summary: "ok"}},
		"a second OK code":       {{Code: 0, Category: "OK", Summary: "ok"}, {Code: 5, Category: "OK", Summary: "also ok"}},
		"code 0 for a failure":   {{Code: 0, Category: "INTERNAL_CLI_ERROR", Summary: "internal"}},
	} {
		doc, err := unmarshalExitCodesSpec()
		if err != nil {
			t.Fatal(err)
		}
		doc.Global.ExitCodes = codes
		for _, fw := range []CLIFramework{CobraFramework, UrfaveCliFramework, YargsFramework} {
			_, err := CLI(doc, GenCLIWithFramework(fw))
			if err == nil || !strings.Contains(err.Error(), "always") {
				t.Errorf("%s / %s: expected the generator to reject it, got: %v", name, fw, err)
			}
		}
	}
}
