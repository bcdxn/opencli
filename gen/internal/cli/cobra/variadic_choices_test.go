package cobra_test

import (
	"strings"
	"testing"

	"github.com/bcdxn/opencli/gen"
	"github.com/bcdxn/opencli/gen/internal/testutil"
	"github.com/bcdxn/opencli/spec"
)

// TestCLI_CobraVariadicChoiceFlag ensures a repeatable flag with choices keeps the enum type
// safety layer in cobra output: a []Enum params field, element-wise conversion and validation,
// and a list default for the []string flag binding.
func TestCLI_CobraVariadicChoiceFlag(t *testing.T) {
	doc := &spec.Document{
		OpenCLIVersion: spec.SchemaVersion,
		Info:           spec.Info{Title: "VChoice CLI", Binary: "vchoice"},
		Commands: &spec.CommandItem{
			Segment: "greet",
			Summary: "Say hello",
			Flags: []spec.FlagItem{{
				Name:     "language",
				Type:     "string",
				Variadic: true,
				Default:  []string{"english"},
				Choices:  []spec.Choice{{Value: "english"}, {Value: "spanish"}},
			}},
		},
	}

	files, err := gen.CLI(doc, gen.GenCLIWithFramework(gen.CobraFramework))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	params := string(files["gencli/params.gen.go"])
	cmd := string(files["gencli/cmd_greet.gen.go"])
	if params == "" || cmd == "" {
		t.Fatalf("unexpected generated files: %v", testutil.FileNames(files))
	}

	for _, want := range []string{
		"type GreetLanguage string",
		`GreetLanguageSpanish GreetLanguage = "spanish"`,
		"Language []GreetLanguage",
		"func parseGreetLanguageSlice(in []string) []GreetLanguage",
	} {
		if !strings.Contains(params, want) {
			t.Errorf("params.gen.go missing %q\n%s", want, params)
		}
	}
	for _, want := range []string{
		"Language: parseGreetLanguageSlice(flagLanguage),",
		"for _, v := range cmdFlags.Language {",
		"if !v.IsValid() {",
		`[]string{"english"}`,
	} {
		if !strings.Contains(cmd, want) {
			t.Errorf("cmd_greet.gen.go missing %q\n%s", want, cmd)
		}
	}
}
