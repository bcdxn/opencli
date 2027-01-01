package gen

import "testing"

// Generated help names flag types as the spec does (string, number, integer, boolean, count), in
// every framework, so that moving a CLI between frameworks does not change what its help says.
func TestCLI_HelpUsesSpecTypeNames(t *testing.T) {
	doc := countDoc(t, `
commands:
  test {command} <arguments> [flags]:
    kind: group
  test run [flags]:
    flags:
      - name: name
        type: string
      - name: retries
        type: integer
      - name: ratio
        type: number
      - name: plain
        type: boolean
      - name: excl
        type: count
      - name: ids
        type: boolean
        variadic: true
`)
	for _, fw := range []CLIFramework{CobraFramework, UrfaveCliFramework} {
		files, err := CLI(doc, GenCLIWithFramework(fw))
		if err != nil {
			t.Fatalf("%s: %v", fw, err)
		}
		help := string(files["gencli/help.gen.go"])
		requireContains(t, string(fw), help, "func flagValueType(flag spec.FlagItem) string {", "return flag.Type")
		requireNotContains(t, string(fw), help, `return "int64"`, `return "float64"`, `return "bool"`)
	}

	files, err := CLI(doc, GenCLIWithFramework(YargsFramework))
	if err != nil {
		t.Fatal(err)
	}
	cmd := string(files["gencli/cmd-test-run.gen.ts"])
	for _, want := range []string{
		`name: "name", summary: "", aliases: [], type: "string"`,
		`name: "retries", summary: "", aliases: [], type: "integer"`,
		`name: "ratio", summary: "", aliases: [], type: "number"`,
		`name: "plain", summary: "", aliases: [], type: "boolean"`,
		`name: "excl", summary: "", aliases: [], type: "count"`,
		`name: "ids", summary: "", aliases: [], type: "boolean", isVariadic: true`,
	} {
		requireContains(t, "yargs command", cmd, want)
	}
	// every flag gets an explicit label; command-line-usage would hide Boolean ones otherwise
	requireContains(t, "yargs help", string(files["gencli/help.gen.ts"]), "typeLabel: typeLabel", `f.type ?? "string"`)
	requireNotContains(t, "yargs help", string(files["gencli/help.gen.ts"]), "type: f.type")
}

// Defaults are shown in yargs help as in the Go CLIs: (default "x") for strings, (default 3) otherwise.
func TestCLI_YargsHelpShowsDefaults(t *testing.T) {
	doc := countDoc(t, `
commands:
  test {command} <arguments> [flags]:
    kind: group
  test run [flags]:
    flags:
      - name: name
        type: string
        default: rex
      - name: retries
        type: integer
        default: 3
      - name: loud
        type: boolean
        default: true
      - name: nodefault
        type: string
`)
	files, err := CLI(doc, GenCLIWithFramework(YargsFramework))
	if err != nil {
		t.Fatal(err)
	}
	cmd := string(files["gencli/cmd-test-run.gen.ts"])
	requireContains(t, "yargs command", cmd,
		`name: "name", summary: "", aliases: [], type: "string", defaultText: "(default \"rex\")"`,
		`name: "retries", summary: "", aliases: [], type: "integer", defaultText: "(default 3)"`,
		`name: "loud", summary: "", aliases: [], type: "boolean", defaultText: "(default true)"`,
	)
	requireNotContains(t, "yargs command", cmd, `name: "nodefault", summary: "", aliases: [], type: "string", defaultText`)
	requireContains(t, "yargs help", string(files["gencli/help.gen.ts"]), "f.defaultText", "{dim ${escapeChalk(f.defaultText)}}")
}

func TestHelpDefaultText(t *testing.T) {
	for _, tt := range []struct {
		in   any
		want string
	}{
		{nil, ""},
		{"rex", `(default "rex")`},
		{3, "(default 3)"},
		{1.5, "(default 1.5)"},
		{true, "(default true)"},
	} {
		if got := helpDefaultText(tt.in); got != tt.want {
			t.Errorf("helpDefaultText(%v) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
