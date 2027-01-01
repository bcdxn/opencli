package clitest_test

import (
	"testing"

	"github.com/bcdxn/opencli/gen"
	"github.com/bcdxn/opencli/gen/internal/testutil"
)

const altSourceSpec = `
global:
  flags:
    - name: retries
      type: integer
      alternativeSources:
        - "$TEST_RETRIES"
commands:
  test {command} <arguments> [flags]:
    kind: group
  test run [flags]:
    flags:
      - name: ratio
        type: number
        alternativeSources:
          - "$TEST_RATIO"
      - name: tags
        type: string
        variadic: true
        alternativeSources:
          - "$TEST_TAGS"
      - name: plain
        type: string
      - name: verbose
        type: count
`

// A value that an alternative source provides but the flag cannot hold (TEST_RATIO=abc for a number)
// is reported as a user-input error instead of being silently replaced by the flag's default. Every
// command checks its own alternative-sourced flags and the global ones; flags without alternative
// sources are not checked.
func TestCLI_GoAltSourceValuesAreValidated(t *testing.T) {
	doc := cobraAliasesDoc(t, altSourceSpec)

	cobra := generateCobra(t, doc)
	testutil.RequireContains(t, "cobra command", cobra["gencli/cmd_test_run.gen.go"],
		`if err := checkAltSource(c.Flags().Changed("ratio"), "ratio", "number", false, []AltSource{{Type: "$ENV", Property: "TEST_RATIO"}}); err != nil { return BadUserInput(err.Error()`,
		`if err := checkAltSource(c.Flags().Changed("tags"), "tags", "string", true, []AltSource{{Type: "$ENV", Property: "TEST_TAGS"}}); err != nil { return BadUserInput(err.Error()`,
		`if err := checkAltSource(c.Flags().Changed("retries"), "retries", "integer", false, []AltSource{{Type: "$ENV", Property: "TEST_RETRIES"}}); err != nil { return BadUserInput(err.Error()`,
	)
	testutil.RequireNotContains(t, "cobra command", cobra["gencli/cmd_test_run.gen.go"], `checkAltSource(c.Flags().Changed("plain")`, `checkAltSource(c.Flags().Changed("verbose")`)
	testutil.RequireContains(t, "cobra config", cobra["gencli/config.gen.go"],
		"func checkAltSource(set bool, flag, kind string, variadic bool, sources []AltSource) error",
	)

	files, err := gen.CLI(doc, gen.GenCLIWithFramework(gen.UrfaveCliFramework))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	testutil.RequireContains(t, "urfave command", string(files["gencli/cmd_test_run.gen.go"]),
		`if err := checkAltSource(c.IsSet("ratio"), "ratio", "number", false, []AltSource{{Type: "$ENV", Property: "TEST_RATIO"}}); err != nil { return BadUserInput(err.Error()`,
		`if err := checkAltSource(c.IsSet("tags"), "tags", "string", true, []AltSource{{Type: "$ENV", Property: "TEST_TAGS"}}); err != nil { return BadUserInput(err.Error()`,
		`if err := checkAltSource(c.IsSet("retries"), "retries", "integer", false, []AltSource{{Type: "$ENV", Property: "TEST_RETRIES"}}); err != nil { return BadUserInput(err.Error()`,
	)
	testutil.RequireNotContains(t, "urfave command", string(files["gencli/cmd_test_run.gen.go"]), `checkAltSource(c.IsSet("plain")`, `checkAltSource(c.IsSet("verbose")`)
	testutil.RequireContains(t, "urfave config", string(files["gencli/config.gen.go"]),
		"func checkAltSource(set bool, flag, kind string, variadic bool, sources []AltSource) error",
	)
}

// The yargs output validates alternative-source values the same way, and imports the helper only
// where a command has an alternative-sourced flag.
func TestCLI_YargsAltSourceValuesAreValidated(t *testing.T) {
	files, err := gen.CLI(cobraAliasesDoc(t, altSourceSpec), gen.GenCLIWithFramework(gen.YargsFramework))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	cmd := string(files["gencli/cmd-test-run.gen.ts"])
	testutil.RequireContains(t, "yargs command", cmd,
		`checkAltSource(["ratio"], "ratio", "number", false, [{ type: "$ENV", property: "TEST_RATIO" }])`,
		`checkAltSource(["tags"], "tags", "string", true, [{ type: "$ENV", property: "TEST_TAGS" }])`,
		// An integer flag is checked as an integer (a fractional value is rejected), a number flag as a number.
		`checkAltSource(["retries"], "retries", "integer", false, [{ type: "$ENV", property: "TEST_RETRIES" }])`,
		"if (_altErr) throw createBadUserInputError(_altErr",
		"checkAltSource,",
	)
	testutil.RequireNotContains(t, "yargs command", cmd, `checkAltSource(["plain"]`, `checkAltSource(["verbose"]`)
	testutil.RequireContains(t, "yargs config", string(files["gencli/config.gen.ts"]),
		"export function checkAltSource(",
		`kind: "string" | "number" | "integer" | "boolean"`,
		"function toInteger(v: unknown)",
		`kind === "integer" ? toInteger(v)`,
	)
}

// The error for a bad alternative-source value names the flag and the source but never the value,
// which may be a secret.
func TestCLI_AltSourceErrorOmitsValue(t *testing.T) {
	doc := cobraAliasesDoc(t, altSourceSpec)

	cobra := generateCobra(t, doc)
	urfave, err := gen.CLI(doc, gen.GenCLIWithFramework(gen.UrfaveCliFramework))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	yargs, err := gen.CLI(doc, gen.GenCLIWithFramework(gen.YargsFramework))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	for name, config := range map[string]string{
		"cobra":  cobra["gencli/config.gen.go"],
		"urfave": string(urfave["gencli/config.gen.go"]),
	} {
		testutil.RequireContains(t, name, config,
			`fmt.Errorf("invalid value for --%s from %s (expected %s)", flag, source, kind)`,
			`source = "$" + src.Property`,
		)
		testutil.RequireNotContains(t, name, config, "invalid value %v", "invalid := func(src AltSource, v any)")
	}
	testutil.RequireContains(t, "yargs", string(yargs["gencli/config.gen.ts"]),
		"`invalid value for --${flag} from ${",
		`"$" + src.property`,
		"(expected ${kind})`",
	)
	testutil.RequireNotContains(t, "yargs", string(yargs["gencli/config.gen.ts"]), "invalid value ${String(")
}
