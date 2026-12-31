package gen

import (
	"strings"
	"testing"

	"github.com/bcdxn/opencli/spec"
)

// globalVariadicChoicesDoc declares repeatable global flags: `include` (string, choices, with an
// alternative source), `topic` (string, choices, no alternative source) and `level` (integer,
// choices, which stay untyped because only string choices generate an enum).
func globalVariadicChoicesDoc() *spec.Document {
	return &spec.Document{
		OpenCLIVersion: spec.SchemaVersion,
		Info:           spec.Info{Title: "GVChoice CLI", Binary: "gvchoice"},
		Global: &spec.Global{
			Flags: []spec.FlagItem{
				{
					Name: "include", Type: "string", Variadic: true,
					Choices:    []spec.Choice{{Value: "tags"}, {Value: "category"}},
					AltSources: []spec.AlternativeSource{{Type: "$ENV", Property: "GVCHOICE_INCLUDE"}},
				},
				{
					Name: "topic", Type: "string", Variadic: true,
					Choices: []spec.Choice{{Value: "news"}, {Value: "sport"}},
				},
				{
					Name: "level", Type: "integer", Variadic: true,
					Choices: []spec.Choice{{Value: 1}, {Value: 2}},
				},
			},
		},
		Commands: &spec.CommandItem{Segment: "ping", Summary: "Report that the CLI is alive"},
	}
}

// TestCLI_GoGlobalVariadicChoices ensures a repeatable global flag with string choices gets the same
// type safety as a command flag in cobra and urfave/cli: a generated enum, a []Enum field in
// GlobalFlags, a parse<Type>Slice conversion (around the alternative-source resolver when there is
// one) and per-element validation before the action runs.
func TestCLI_GoGlobalVariadicChoices(t *testing.T) {
	tests := []struct {
		framework CLIFramework
		include   string // how the handler reads the flag that has an alternative source
		topic     string // how the handler reads the flag that has none
		level     string // how the handler reads the integer flag
	}{
		{
			framework: CobraFramework,
			include:   `Include:      parseGvchoiceIncludeSlice(resolveStringSliceFlag(c.Flags(), "include", []AltSource{{Type: "$ENV", Property: "GVCHOICE_INCLUDE"}})),`,
			topic:     `Topic:        parseGvchoiceTopicSlice(flagTopic),`,
			level:     `Level:        flagLevel,`,
		},
		{
			framework: UrfaveCliFramework,
			include:   `Include: parseGvchoiceIncludeSlice(resolveStringSliceFlag(c.IsSet("include"), c.StringSlice("include"), []AltSource{{Type: "$ENV", Property: "GVCHOICE_INCLUDE"}})),`,
			topic:     `Topic:   parseGvchoiceTopicSlice(c.StringSlice("topic")),`,
			level:     `Level:   c.Int64Slice("level"),`,
		},
	}

	for _, tt := range tests {
		t.Run(string(tt.framework), func(t *testing.T) {
			files, err := CLI(globalVariadicChoicesDoc(), GenCLIWithFramework(tt.framework))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			params := string(files["gencli/params.gen.go"])
			ping := string(files["gencli/cmd_ping.gen.go"])
			if params == "" || ping == "" {
				t.Fatalf("unexpected generated files: %v", fileNames(files))
			}

			for _, want := range []string{
				"type GvchoiceInclude string",
				`GvchoiceIncludeTags     GvchoiceInclude = "tags"`,
				"func parseGvchoiceIncludeSlice(in []string) []GvchoiceInclude {",
				"type GvchoiceTopic string",
				"func parseGvchoiceTopicSlice(in []string) []GvchoiceTopic {",
			} {
				if !strings.Contains(params, want) {
					t.Errorf("params.gen.go missing %q\n%s", want, params)
				}
			}
			for _, want := range []string{"Include []GvchoiceInclude", "Topic   []GvchoiceTopic", "Level   []int64"} {
				if !containsNormalized(params, want) {
					t.Errorf("GlobalFlags missing field %q\n%s", want, params)
				}
			}
			if strings.Contains(params, "GvchoiceLevel") {
				t.Errorf("an integer flag with choices must stay untyped\n%s", params)
			}

			for _, want := range []string{
				tt.include,
				tt.topic,
				tt.level,
				"for _, v := range globalFlags.Include {",
				"for _, v := range globalFlags.Topic {",
				`"invalid value for --include flag: "+string(v)`,
				`"invalid value for --topic flag: "+string(v)`,
			} {
				if !containsNormalized(ping, want) {
					t.Errorf("cmd_ping.gen.go missing %q\n%s", want, ping)
				}
			}
			// Only the typed flags are validated, and never with the scalar "!= empty" check.
			if strings.Contains(ping, "globalFlags.Level") || strings.Contains(ping, `globalFlags.Include != ""`) {
				t.Errorf("unexpected validation in cmd_ping.gen.go\n%s", ping)
			}
		})
	}
}

// containsNormalized reports whether s contains want once runs of whitespace (gofmt alignment
// padding) are collapsed to single spaces in both.
func containsNormalized(s, want string) bool {
	return strings.Contains(strings.Join(strings.Fields(s), " "), strings.Join(strings.Fields(want), " "))
}
