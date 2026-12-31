package gen

import (
	"reflect"
	"testing"

	"github.com/bcdxn/opencli/spec"
)

var (
	envSource  = spec.AlternativeSource{Type: "$ENV", Property: "REPRO_TOKEN"}
	fileSource = spec.AlternativeSource{Type: "$FILE", Property: "$.auth.token"}
)

func TestHelpFlagNotes(t *testing.T) {
	for _, tt := range []struct {
		name string
		flag spec.FlagItem
		want string
	}{
		{"nothing to note", spec.FlagItem{}, ""},
		{"required", spec.FlagItem{Required: true}, "(required)"},
		{"required but defaulted", spec.FlagItem{Required: true, Default: 8080}, ""},
		{"env source", spec.FlagItem{AltSources: []spec.AlternativeSource{envSource}}, "[env: REPRO_TOKEN]"},
		{
			"required with env and file sources",
			spec.FlagItem{Required: true, AltSources: []spec.AlternativeSource{envSource, fileSource}},
			"(required) [env: REPRO_TOKEN, file: $.auth.token]",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := helpFlagNotes(tt.flag); got != tt.want {
				t.Errorf("helpFlagNotes() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestFormatSpecAltSources(t *testing.T) {
	if got, want := formatSpecAltSources(nil), "[]spec.AlternativeSource{}"; got != want {
		t.Errorf("formatSpecAltSources(nil) = %q, want %q", got, want)
	}
	got := formatSpecAltSources([]spec.AlternativeSource{envSource, fileSource})
	want := `[]spec.AlternativeSource{{Type: "$ENV", Property: "REPRO_TOKEN"}, {Type: "$FILE", Property: "$.auth.token"}}`
	if got != want {
		t.Errorf("formatSpecAltSources() = %q, want %q", got, want)
	}
}

func TestSpecGlobalFlagEntries(t *testing.T) {
	names := func(entries []specFlagEntry) []string {
		var out []string
		for _, e := range entries {
			out = append(out, e.Name)
		}
		return out
	}
	newEntry := func(f spec.FlagItem) specFlagEntry { return specFlagEntry{Name: f.Name} }

	t.Run("no global section", func(t *testing.T) {
		if got := specGlobalFlagEntries(&spec.Document{}, newEntry); got != nil {
			t.Errorf("expected nil, got %v", got)
		}
	})

	t.Run("help, version and hidden flags are left out", func(t *testing.T) {
		doc := &spec.Document{Global: &spec.Global{Flags: []spec.FlagItem{
			{Name: "help"}, {Name: "version"}, {Name: "secret", Hidden: true}, {Name: "token"}, {Name: "verbose"},
		}}}
		want := []string{"token", "verbose"}
		if got := names(specGlobalFlagEntries(doc, newEntry)); !reflect.DeepEqual(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
	})
}

// The spec data of a flag carries `required`, the alternative sources and the raw default into the
// generated help, and the notes yargs help shows are derived from it.
func TestSpecFlagEntryCarriesRequiredAndAltSources(t *testing.T) {
	flag := spec.FlagItem{
		Name:       "token",
		Type:       "string",
		Required:   true,
		AltSources: []spec.AlternativeSource{envSource},
	}
	entry := newSpecFlagEntry(flag)
	if entry.Name != "token" || entry.Type != "string" || entry.Default != nil {
		t.Errorf("unexpected entry %+v", entry)
	}
	if !entry.Required || !reflect.DeepEqual(entry.AltSources, flag.AltSources) {
		t.Errorf("expected Required and AltSources to be carried, got %+v", entry)
	}
	if want := "(required) [env: REPRO_TOKEN]"; specFlagNotes(entry) != want {
		t.Errorf("specFlagNotes() = %q, want %q", specFlagNotes(entry), want)
	}

	flag.Default = "x"
	entry = newSpecFlagEntry(flag)
	if entry.Default != "x" {
		t.Errorf("the default must be carried raw, got %#v", entry.Default)
	}
	if want := "[env: REPRO_TOKEN]"; specFlagNotes(entry) != want {
		t.Errorf("a flag with a default is never required, got %q, want %q", specFlagNotes(entry), want)
	}
}

const helpFlagsDoc = `
global:
  flags:
    - name: help
      type: boolean
    - name: token
      type: string
      required: true
      summary: API token
      aliases: [t]
      alternativeSources:
        - "$REPRO_TOKEN"
        - "$.auth.token"
    - name: region
      type: string
      default: us
commands:
  test {command} [flags]:
    kind: group
  test run [flags]:
    flags:
      - name: port
        type: integer
        default: 8080
        required: true
        alternativeSources:
          - "$REPRO_PORT"
`

// The generated Go help data carries required, alternative sources and the global flags.
func TestCLI_GoHelpDataCarriesFlagNotesAndGlobalFlags(t *testing.T) {
	doc := countDoc(t, helpFlagsDoc)
	for _, fw := range []CLIFramework{CobraFramework, UrfaveCliFramework} {
		files, err := CLI(doc, GenCLIWithFramework(fw))
		if err != nil {
			t.Fatalf("%s: %v", fw, err)
		}
		requireContains(t, string(fw)+" command", string(files["gencli/cmd_test_run.gen.go"]),
			`Required: true,`,
			`AltSources: []spec.AlternativeSource{{Type: "$ENV", Property: "REPRO_PORT"}},`)
		help := string(files["gencli/help.gen.go"])
		requireContains(t, string(fw)+" help", help,
			"func specGlobalFlags() []spec.FlagItem {",
			`Name: "token",`, `Summary: "API token",`, `Aliases: []string{"t"},`,
			`AltSources: []spec.AlternativeSource{{Type: "$ENV", Property: "REPRO_TOKEN"}, {Type: "$FILE", Property: "$.auth.token"}},`,
			`Name: "region",`, `Default: "us",`)
		requireNotContains(t, string(fw)+" help", help, `Name: "help",`)
	}
}

// Without global flags, the generated Go help data declares none.
func TestCLI_GoHelpDataWithoutGlobalFlags(t *testing.T) {
	doc := countDoc(t, `
commands:
  test {command} [flags]:
    kind: group
  test run [flags]:
    summary: Run
`)
	for _, fw := range []CLIFramework{CobraFramework, UrfaveCliFramework} {
		files, err := CLI(doc, GenCLIWithFramework(fw))
		if err != nil {
			t.Fatalf("%s: %v", fw, err)
		}
		requireContains(t, string(fw), string(files["gencli/help.gen.go"]),
			"func specGlobalFlags() []spec.FlagItem {\n\treturn nil\n}")
	}
}

// The yargs help data carries the notes of command flags and the global flags.
func TestCLI_YargsHelpDataCarriesFlagNotesAndGlobalFlags(t *testing.T) {
	files, err := CLI(countDoc(t, helpFlagsDoc), GenCLIWithFramework(YargsFramework))
	if err != nil {
		t.Fatal(err)
	}
	// a required flag with a default is not reported as required, only its source
	requireContains(t, "yargs command", string(files["gencli/cmd-test-run.gen.ts"]),
		`defaultText: "(default 8080)", notesText: "[env: REPRO_PORT]"`)
	help := string(files["gencli/help.gen.ts"])
	requireContains(t, "yargs help", help,
		`const globalFlags: CommandHelpDataFlag[] = [`,
		`{ name: "token", summary: "API token", aliases: ["t"], type: "string", notesText: "(required) [env: REPRO_TOKEN, file: $.auth.token]" },`,
		`{ name: "region", summary: "", aliases: [], type: "string", defaultText: "(default \"us\")" },`,
		"appendGlobalFlagSections(sections);", "f.notesText")
	requireNotContains(t, "yargs help", help, `name: "help"`)
}
