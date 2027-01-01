package cobra_test

import (
	"bytes"
	_ "embed"
	"os"
	"path/filepath"
	"testing"

	"github.com/bcdxn/opencli/codec"
	"github.com/bcdxn/opencli/gen"
	"github.com/bcdxn/opencli/gen/internal/testutil"
)

func TestCLI_Cobra(t *testing.T) {
	doc, err := codec.UnmarshalYAML(testutil.ExampleYAML)
	if err != nil {
		t.Fatalf("unexpected error unmarshaling example OpenCLI doc: %v", err)
	}

	files, err := gen.CLI(
		doc,
		gen.GenCLIWithFramework(gen.CobraFramework),
	)
	if err != nil {
		t.Fatalf("unexpected error generating CLI: %v", err)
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
