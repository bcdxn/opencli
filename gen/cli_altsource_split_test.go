package gen

import "testing"

const altSourceSplitSpec = `
global:
  config:
    yaml: ~/.test/config.yaml
commands:
  test run [flags]:
    flags:
      - name: tags
        type: string
        variadic: true
        alternativeSources:
          - "$TEST_TAGS"
          - "$.defaults.output-tags"
`

// Variadic environment variables are split on unescaped commas (`\,` is a literal comma), and config
// paths are rewritten to bracket notation so hyphenated keys resolve. Every framework's generated
// config carries both helpers.
func TestCLI_AltSourceCommaSplitAndPathHelpers(t *testing.T) {
	doc := cobraAliasesDoc(t, altSourceSplitSpec)

	cobra := generateCobra(t, doc)
	requireContains(t, "cobra config", cobra["gencli/config.gen.go"],
		"func splitEscapedCommas(value string) []string",
		"func bracketPath(expr string) string",
		"splitEscapedCommas(variable)",
		"jp.ParseString(bracketPath(expr))",
	)

	for name, framework := range map[string]CLIFramework{"urfave": UrfaveCliFramework} {
		files, err := CLI(doc, GenCLIWithFramework(framework))
		if err != nil {
			t.Fatalf("%s: unexpected error: %v", name, err)
		}
		requireContains(t, name+" config", string(files["gencli/config.gen.go"]),
			"func splitEscapedCommas(value string) []string",
			"func bracketPath(expr string) string",
			"splitEscapedCommas(variable)",
			"jp.ParseString(bracketPath(expr))",
		)
	}

	files, err := CLI(doc, GenCLIWithFramework(YargsFramework))
	if err != nil {
		t.Fatalf("yargs: unexpected error: %v", err)
	}
	requireContains(t, "yargs config", string(files["gencli/config.gen.ts"]),
		"function splitEscapedCommas(value: string): string[]",
		"function bracketPath(expr: string): string",
		"splitEscapedCommas(variable)",
		"path: bracketPath(expr)",
	)
}
