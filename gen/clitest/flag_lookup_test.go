package clitest_test

import (
	"testing"

	"github.com/bcdxn/opencli/gen"
	"github.com/bcdxn/opencli/gen/internal/testutil"
)

// yargs-parser only adds a camelCase alias for some option names, so generated code has to
// read argv by the name the spec declares.
func TestCLI_YargsReadsFlagsByDeclaredName(t *testing.T) {
	files, err := gen.CLI(countDoc(t, `
global:
  flags:
    - name: LOG_LEVEL
commands:
  test run [flags]:
    flags:
      - name: URL
      - name: DRY_RUN
        type: boolean
      - name: URL-path
      - name: API-KEY
        alternativeSources:
          - "$API_KEY"
`), gen.GenCLIWithFramework(gen.YargsFramework))
	if err != nil {
		t.Fatalf("unexpected error generating yargs CLI: %v", err)
	}
	cmd := string(files["gencli/cmd-test-run.gen.ts"])

	testutil.RequireContains(t, "command", cmd,
		`url: argv["URL"] as string`,
		`dryRun: argv["DRY_RUN"] as boolean`,
		`urlPath: argv["URL-path"] as string`,
		`apiKey: resolveStringFlag(argv, ["API-KEY", "apiKey"]`,
	)
	testutil.RequireNotContains(t, "command", cmd, "argv.url", "argv.dryRun", "argv.urlPath")
}
