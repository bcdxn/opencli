package urfavecli_test

import (
	"bytes"
	_ "embed"
	"os"
	"path/filepath"
	"testing"

	"github.com/bcdxn/opencli/codec"
	"github.com/bcdxn/opencli/gen"
	"github.com/bcdxn/opencli/gen/internal/testutil"
	"github.com/bcdxn/opencli/spec"
)

func TestCLI_UrfaveCli(t *testing.T) {
	doc, err := codec.UnmarshalYAML(testutil.ExampleYAML)
	if err != nil {
		t.Fatalf("unexpected error unmarshaling example OpenCLI doc: %v", err)
	}

	files, err := gen.CLI(
		doc,
		gen.GenCLIWithFramework(gen.UrfaveCliFramework),
	)
	if err != nil {
		t.Fatalf("unexpected error generating UrfaveCli CLI: %v", err)
	}

	if len(files) == 0 {
		t.Fatal("expected generated files but got none")
	}

	for relPath, content := range files {
		goldenPath := filepath.Join("testdata", relPath)

		if *testutil.Update {
			if err := os.MkdirAll(filepath.Dir(goldenPath), 0755); err != nil {
				t.Fatalf("failed to create golden dir for %s: %v", goldenPath, err)
			}
			if err := os.WriteFile(goldenPath, content, 0644); err != nil {
				t.Fatalf("failed to write golden file %s: %v", goldenPath, err)
			}
			continue
		}

		expected, err := os.ReadFile(goldenPath)
		if err != nil {
			t.Fatalf("failed to read golden file %s (run with -update to generate): %v", goldenPath, err)
		}

		if !bytes.Equal(content, expected) {
			t.Errorf("generated file %s does not match golden file", relPath)
		}
	}
}

// TestCLI_UrfaveCli_ConfigEmissionConditional verifies that gencli/config.gen.go is only
// emitted when at least one flag declares an alternative source. Specs without this feature
// must produce no extra config file (and therefore no unused imports), matching the cobra
// framework's behavior.
func TestCLI_UrfaveCli_ConfigEmissionConditional(t *testing.T) {
	generate := func(t *testing.T, docYAML string) map[string][]byte {
		t.Helper()
		doc, err := codec.UnmarshalYAML([]byte(docYAML))
		if err != nil {
			t.Fatalf("unexpected error unmarshaling doc: %v", err)
		}
		files, err := gen.CLI(
			doc,
			gen.GenCLIWithFramework(gen.UrfaveCliFramework),
		)
		if err != nil {
			t.Fatalf("unexpected error generating UrfaveCli CLI: %v", err)
		}
		return files
	}

	fileNames := func(files map[string][]byte) []string {
		names := make([]string, 0, len(files))
		for n := range files {
			names = append(names, n)
		}
		return names
	}

	t.Run("no_alt_sources", func(t *testing.T) {
		files := generate(t, `opencliVersion: `+spec.SchemaVersion+`
info:
  title: minimal cli for alt-source emission test
  binary: minicli
commands:
  minicli greet [flags]:
    summary: say hello
`)

		if _, hasConfig := files["gencli/config.gen.go"]; hasConfig {
			t.Errorf("config.gen.go should not be emitted without alternative sources; generated files: %v", fileNames(files))
		}

		runContent, ok := files["gencli/run.gen.go"]
		if !ok {
			t.Fatal("expected gencli/run.gen.go in output")
		}
		if bytes.Contains(runContent, []byte("loadConfig()")) {
			t.Error("run.gen.go should not call loadConfig without alternative sources")
		}
	})

	t.Run("with_alt_sources", func(t *testing.T) {
		files := generate(t, `opencliVersion: `+spec.SchemaVersion+`
info:
  title: minimal cli for alt-source emission test
  binary: minicli
commands:
  minicli greet [flags]:
    summary: say hello
    flags:
      - name: username
        type: string
        alternativeSources:
          - "$MINI_USER"
`)

		if _, hasConfig := files["gencli/config.gen.go"]; !hasConfig {
			t.Errorf("expected config.gen.go when alt sources present; generated files: %v", fileNames(files))
		}

		runContent, ok := files["gencli/run.gen.go"]
		if !ok {
			t.Fatal("expected gencli/run.gen.go in output")
		}
		if !bytes.Contains(runContent, []byte("loadConfig()")) {
			t.Error("expected run.gen.go to call loadConfig when alt sources present")
		}
	})
}
