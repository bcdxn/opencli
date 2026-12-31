package validate_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/bcdxn/opencli/spec"
	"github.com/bcdxn/opencli/validate"
)

func namesDoc(commands string) []byte {
	return []byte(`opencliVersion: ` + spec.SchemaVersion + `
info:
  title: Test CLI
  version: "1.0.0"
  binary: test
commands:
` + commands)
}

func flagNamesDoc(name string) []byte {
	return namesDoc(fmt.Sprintf(`  test [flags]:
    flags:
      - name: %s
        type: string
`, name))
}

// A flag name is its long form: at least two characters, starting with a letter, with hyphens and
// underscores only between letters and digits. Short forms are aliases.
func TestValidateYAML_FlagNames(t *testing.T) {
	for _, name := range []string{"output", "dry-run", "photo_urls", "additionalMetadata", "v2", "pet-id", "a1-b2_c3"} {
		if err := validate.ValidateYAML(flagNamesDoc(name)); err != nil {
			t.Errorf("flag name %q should validate, got: %v", name, err)
		}
	}
	for _, name := range []string{`"v"`, `"-v"`, `"--verbose"`, `"1abc"`, `"_x"`, `"a--b"`, `"a-"`, `"a_"`, `"x y"`, `"é"`, `"a=b"`, `""`} {
		err := validate.ValidateYAML(flagNamesDoc(name))
		if err == nil {
			t.Errorf("flag name %s should be rejected", name)
		}
	}
}

func commandAliasDoc(aliases string) []byte {
	return namesDoc(fmt.Sprintf(`  test {command}:
    kind: group
  test list:
    aliases: %s
`, aliases))
}

func TestValidateYAML_CommandAliasPattern(t *testing.T) {
	for _, aliases := range []string{`[ls]`, `[ls, list-all, "l_s", l2]`} {
		if err := validate.ValidateYAML(commandAliasDoc(aliases)); err != nil {
			t.Errorf("aliases %s should validate, got: %v", aliases, err)
		}
	}
	for _, aliases := range []string{`["l s"]`, `["1l"]`, `["-l"]`, `[""]`, `["a/b"]`, `["é"]`, `[ls, ls]`} {
		if err := validate.ValidateYAML(commandAliasDoc(aliases)); err == nil {
			t.Errorf("aliases %s should be rejected", aliases)
		}
	}
}

// A command key is the command names separated by single spaces, optionally followed by a usage
// suffix that starts with a non-letter, so a key cannot hide odd characters in a command name.
func TestValidateYAML_CommandKeyPattern(t *testing.T) {
	valid := []string{
		"test",
		"test list",
		"test pet find-by-status [flags]",
		"test {command} <arguments> [flags]",
		"test greet --name <string> [flags]",
		"test tag <id> <tags...> [flags] -- <arguments>",
		"test sub_command",
	}
	for _, key := range valid {
		if err := validate.ValidateYAML(namesDoc(fmt.Sprintf("  %q:\n    summary: s\n", key))); err != nil {
			t.Errorf("command key %q should validate, got: %v", key, err)
		}
	}
	// A digit after a space begins the usage suffix, so this is the command `test` plus a suffix.
	if err := validate.ValidateYAML(namesDoc("  \"test 1list\":\n    summary: s\n")); err != nil {
		t.Errorf("command key %q should validate as `test` plus a usage suffix, got: %v", "test 1list", err)
	}
	invalid := []string{
		"",
		" test",
		"1test",
		"test  list", // more than one space between names
		"test li$t",  // illegal character in a name
		"test.list",  // illegal separator
		"test list!", // the usage suffix must be separated by a space
	}
	for _, key := range invalid {
		if err := validate.ValidateYAML(namesDoc(fmt.Sprintf("  %q:\n    summary: s\n", key))); err == nil {
			t.Errorf("command key %q should be rejected", key)
		}
	}
}

func TestValidateYAML_NameAndAliasCollisions(t *testing.T) {
	tests := []struct {
		name     string
		commands string
		wantErr  string
	}{
		{
			name: "flag alias equals its own name",
			commands: `  test [flags]:
    flags:
      - name: output
        type: string
        aliases: [output]
`,
			wantErr: "duplicate flag alias 'output'",
		},
		{
			name: "flag name equals another flag's alias",
			commands: `  test [flags]:
    flags:
      - name: quiet
        type: boolean
        aliases: [silent]
      - name: silent
        type: boolean
`,
			wantErr: "duplicate flag name 'silent'",
		},
		{
			name: "flag alias equals another flag's name",
			commands: `  test [flags]:
    flags:
      - name: silent
        type: boolean
      - name: quiet
        type: boolean
        aliases: [silent]
`,
			wantErr: "duplicate flag alias 'silent'",
		},
		{
			name: "two flags share an alias",
			commands: `  test [flags]:
    flags:
      - name: quiet
        type: boolean
        aliases: [q]
      - name: query
        type: string
        aliases: [q]
`,
			wantErr: "duplicate flag alias 'q'",
		},
		{
			name: "two command exit codes with the same number",
			commands: `  test run:
    exitCodes:
      - code: 4
        category: NOT_FOUND_ERROR
        name: MISSING
        summary: a
      - code: 4
        category: CONFLICT_ERROR
        name: CLASH
        summary: b
`,
			wantErr: "duplicate exit code 4 (also defined at index 0)",
		},
		{
			name: "a command exit code that contradicts the global list",
			commands: `  test run:
    exitCodes:
      - code: 2
        category: CONFLICT_ERROR
        summary: clash
`,
			wantErr: "exit code 2 is the category CONFLICT_ERROR here but BAD_USER_INPUT_ERROR in the CLI's global exit codes",
		},
		{
			name: "a command may restate a built-in exit code",
			commands: `  test run:
    exitCodes:
      - code: 2
        category: BAD_USER_INPUT_ERROR
        summary: bad input
`,
		},
		{
			name: "flag names are checked per command, not across commands",
			commands: `  test {command}:
    kind: group
  test one [flags]:
    flags:
      - name: output
        type: string
        aliases: [o]
  test two [flags]:
    flags:
      - name: output
        type: string
        aliases: [o]
`,
		},
		{
			name: "command alias equals its own name",
			commands: `  test {command}:
    kind: group
  test list:
    aliases: [list]
`,
			wantErr: "command alias 'list' is the same as the name of command 'test list'",
		},
		{
			name: "command alias equals a sibling command",
			commands: `  test {command}:
    kind: group
  test list:
    aliases: [get]
  test get:
    summary: s
`,
			wantErr: "command alias 'get' conflicts with command 'test get'",
		},
		{
			name: "two sibling commands share an alias",
			commands: `  test {command}:
    kind: group
  test list:
    aliases: [ls]
  test files:
    aliases: [ls]
`,
			wantErr: "command alias 'ls' conflicts with command 'test list'",
		},
		{
			name: "the same alias on commands with different parents is fine",
			commands: `  test {command}:
    kind: group
  test a {command}:
    kind: group
  test b {command}:
    kind: group
  test a list:
    aliases: [ls]
  test b list:
    aliases: [ls]
`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validate.ValidateYAML(namesDoc(tt.commands))
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("expected no error, got: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected error containing %q, got: %v", tt.wantErr, err)
			}
		})
	}
}

// Every command key starts with `info.binary`: the binary is the root command and the rest nest under it.
func TestValidateYAML_CommandsStartWithBinary(t *testing.T) {
	for _, key := range []string{"other", "other list", "testx", "tes", "Test"} {
		err := validate.ValidateYAML(namesDoc(fmt.Sprintf("  %q:\n    summary: s\n", key)))
		if err == nil || !strings.Contains(err.Error(), "must start with the CLI binary name 'test'") {
			t.Errorf("command key %q should be rejected for not starting with the binary, got: %v", key, err)
		}
	}
	// a second root alongside a valid one is rejected too
	err := validate.ValidateYAML(namesDoc("  test:\n    summary: s\n  other run:\n    summary: s\n"))
	if err == nil || !strings.Contains(err.Error(), "'other run'") {
		t.Errorf("a second root command should be rejected, got: %v", err)
	}
	// the binary is a single command name
	for _, binary := range []string{`"foo bar"`, `"1foo"`, `"-foo"`, `""`} {
		doc := "opencliVersion: " + spec.SchemaVersion + "\ninfo:\n  title: T\n  version: \"1\"\n  binary: " + binary + "\n"
		if err := validate.ValidateYAML([]byte(doc)); err == nil {
			t.Errorf("binary %s should be rejected", binary)
		}
	}
}

// A global flag may read a config-file source only when `global.config` declares a config file.
func TestValidateYAML_GlobalFlagConfigSource(t *testing.T) {
	doc := func(config string) []byte {
		return []byte(`opencliVersion: ` + spec.SchemaVersion + `
info:
  title: Test CLI
  version: "1.0.0"
  binary: test
global:
` + config + `  flags:
    - name: color
      alternativeSources:
        - "$.ui.color"
        - "$TEST_COLOR"
commands:
  test:
    summary: s
`)
	}
	err := validate.ValidateYAML(doc(""))
	if err == nil || !strings.Contains(err.Error(), "global flag 'color' references a config path source but no config files are defined in global.config") ||
		!strings.Contains(err.Error(), "global.flags[0].alternativeSources[0]") {
		t.Errorf("a global flag config source without global.config should be rejected, got: %v", err)
	}
	if err := validate.ValidateYAML(doc("  config:\n    yaml: ~/.test.yaml\n")); err != nil {
		t.Errorf("a global flag config source with global.config should validate, got: %v", err)
	}
}

// Choices are unique: the schema rejects identical entries and the validator rejects entries that share
// a value but differ in description.
func TestValidateYAML_DuplicateChoices(t *testing.T) {
	for name, choices := range map[string]string{
		"identical":  "[{value: a}, {value: a}]",
		"same value": "[{value: a, description: x}, {value: a, description: y}]",
		"integer":    "[{value: 1}, {value: 2}, {value: 1, description: x}]",
	} {
		typ := "string"
		if name == "integer" {
			typ = "integer"
		}
		for _, kind := range []string{"flag", "arg"} {
			var doc string
			if kind == "flag" {
				doc = fmt.Sprintf("  test [flags]:\n    flags:\n      - {name: mode, type: %s, choices: %s}\n", typ, choices)
			} else {
				doc = fmt.Sprintf("  test <mode>:\n    args:\n      - {name: mode, type: %s, choices: %s}\n", typ, choices)
			}
			if err := validate.ValidateYAML(namesDoc(doc)); err == nil {
				t.Errorf("%s %s choices should be rejected", name, kind)
			}
		}
	}
	ok := namesDoc("  test [flags]:\n    flags:\n      - {name: mode, choices: [{value: a}, {value: b}]}\n")
	if err := validate.ValidateYAML(ok); err != nil {
		t.Errorf("distinct choices should validate, got: %v", err)
	}
}

// An alternative source is read by one flag: it is not listed twice on a flag and not shared by two flags
// of a command or by a command flag and a global flag. Different commands may reuse a source.
func TestValidateYAML_DuplicateAlternativeSources(t *testing.T) {
	doc := func(global, commands string) []byte {
		g := ""
		if global != "" {
			g = "global:\n  config:\n    yaml: ~/.test.yaml\n  flags:\n" + global
		}
		return []byte(`opencliVersion: ` + spec.SchemaVersion + `
info:
  title: Test CLI
  version: "1.0.0"
  binary: test
` + g + "commands:\n" + commands)
	}
	flag := func(name, sources string) string {
		return fmt.Sprintf("      - {name: %s, alternativeSources: %s}\n", name, sources)
	}
	cmd := func(name string, flags ...string) string {
		return "  " + name + ":\n    flags:\n" + strings.Join(flags, "")
	}
	rejected := map[string][]byte{
		"twice on one flag (env)":    doc("", cmd("test", flag("aa", `["$X", "$X"]`))),
		"twice on one flag (config)": doc("", cmd("test", flag("aa", `["$.a.b", "$.a.b"]`))),
		"two flags in a command":     doc("", cmd("test", flag("aa", `["$X"]`), flag("bb", `["$Y", "$X"]`))),
		"two flags, config":          doc("", cmd("test", flag("aa", `["$.a.b"]`), flag("bb", `["$.a.b"]`))),
		"command flag and global":    doc(flag("aa", `["$X"]`), cmd("test", flag("bb", `["$X"]`))),
		"two global flags":           doc(flag("aa", `["$X"]`)+flag("bb", `["$X"]`), cmd("test")),
	}
	for name, d := range rejected {
		if err := validate.ValidateYAML(d); err == nil {
			t.Errorf("%s should be rejected", name)
		}
	}
	// the same source on flags of different commands is fine, as is a distinct source on each flag
	ok := doc("", cmd("test {command}", flag("aa", `["$X"]`))+cmd("test one", flag("bb", `["$X"]`))+cmd("test two", flag("cc", `["$X", "$Y"]`)))
	if err := validate.ValidateYAML(ok); err != nil {
		t.Errorf("a source reused across commands should validate, got: %v", err)
	}
	err := validate.ValidateYAML(doc(flag("aa", `["$X"]`), cmd("test", flag("bb", `["$X"]`))))
	if err == nil || !strings.Contains(err.Error(), "which global flag 'aa' already reads") {
		t.Errorf("unexpected error: %v", err)
	}
}
