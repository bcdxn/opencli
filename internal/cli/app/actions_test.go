package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bcdxn/opencli/internal/cli/gencli"
	"github.com/bcdxn/opencli/spec"
)

// MockFileWriter implements gencli.FileWriter for testing
type MockFileWriter struct {
	*bytes.Buffer
}

func (m *MockFileWriter) Fd() uintptr {
	return 1 // stdout file descriptor
}

// validSpecJSON is a minimal valid OpenCLI specification in JSON format
const validSpecJSON = `{
	"opencliVersion": "` + spec.SchemaVersion + `",
  "info": {
    "title": "Test CLI",
    "binary": "test",
    "version": "1.0.0"
  },
  "global": {
    "config": {
      "json": "~/.test/config.json"
    }
  },
  "commands": {
    "test": {
      "summary": "Test command"
    }
  }
}`

// validSpecYAML is a minimal valid OpenCLI specification in YAML format
const validSpecYAML = `opencliVersion: ` + spec.SchemaVersion + `
info:
  title: Test CLI
  binary: test
  version: 1.0.0
global:
  config:
    json: ~/.test/config.json
commands:
  test:
    summary: Test command
`

// invalidSpec is an invalid OpenCLI specification (missing required fields)
const invalidSpec = `{
	"opencliVersion": "` + spec.SchemaVersion + `"
}`

func TestOcliCheckValidJSON(t *testing.T) {
	// Create temporary file with valid JSON spec
	tmpfile, err := os.CreateTemp("", "valid-spec-*.json")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tmpfile.Name())

	if _, err := tmpfile.WriteString(validSpecJSON); err != nil {
		t.Fatalf("failed to write to temp file: %v", err)
	}
	tmpfile.Close()

	// Setup
	ios, _, output, _ := gencli.TestIOS()
	actions := Actions{IOS: ios}

	args := gencli.OcliCheckArgs{PathToSpec: tmpfile.Name()}
	flags := gencli.OcliCheckFlags{FailOnErr: true}

	// Execute
	err = actions.OcliCheck(t.Context(), args, flags)

	// Verify
	if err != nil {
		t.Errorf("expected no error for valid JSON spec, got: %v", err)
	}

	outputStr := output.String()
	if !contains(outputStr, "✓ Checking") {
		t.Errorf("expected success indicator in output, got: %s", outputStr)
	}
	if !contains(outputStr, "✓ Document is valid") {
		t.Errorf("expected valid document message, got: %s", outputStr)
	}
	if !contains(outputStr, "Format: json") {
		t.Errorf("expected JSON format in output, got: %s", outputStr)
	}
}

func TestOcliCheckValidYAML(t *testing.T) {
	// Create temporary file with valid YAML spec
	tmpfile, err := os.CreateTemp("", "valid-spec-*.yaml")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tmpfile.Name())

	if _, err := tmpfile.WriteString(validSpecYAML); err != nil {
		t.Fatalf("failed to write to temp file: %v", err)
	}
	tmpfile.Close()

	// Setup
	ios, _, output, _ := gencli.TestIOS()
	actions := Actions{IOS: ios}

	args := gencli.OcliCheckArgs{PathToSpec: tmpfile.Name()}
	flags := gencli.OcliCheckFlags{FailOnErr: true}

	// Execute
	err = actions.OcliCheck(t.Context(), args, flags)

	// Verify
	if err != nil {
		t.Errorf("expected no error for valid YAML spec, got: %v", err)
	}

	outputStr := output.String()
	if !contains(outputStr, "✓ Checking") {
		t.Errorf("expected success indicator in output, got: %s", outputStr)
	}
	if !contains(outputStr, "✓ Document is valid") {
		t.Errorf("expected valid document message, got: %s", outputStr)
	}
	if !contains(outputStr, "Format: yaml") {
		t.Errorf("expected YAML format in output, got: %s", outputStr)
	}
}

func TestOcliCheckValidYML(t *testing.T) {
	// Create temporary file with valid YML spec (alternate extension)
	tmpfile, err := os.CreateTemp("", "valid-spec-*.yml")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tmpfile.Name())

	if _, err := tmpfile.WriteString(validSpecYAML); err != nil {
		t.Fatalf("failed to write to temp file: %v", err)
	}
	tmpfile.Close()

	// Setup
	ios, _, output, _ := gencli.TestIOS()
	actions := Actions{IOS: ios}

	args := gencli.OcliCheckArgs{PathToSpec: tmpfile.Name()}
	flags := gencli.OcliCheckFlags{FailOnErr: true}

	// Execute
	err = actions.OcliCheck(t.Context(), args, flags)

	// Verify
	if err != nil {
		t.Errorf("expected no error for valid YML spec, got: %v", err)
	}

	outputStr := output.String()
	if !contains(outputStr, "Format: yml") {
		t.Errorf("expected YML format in output, got: %s", outputStr)
	}
}

func TestOcliCheckInvalidSpecFailOnErr(t *testing.T) {
	// Create temporary file with invalid spec
	tmpfile, err := os.CreateTemp("", "invalid-spec-*.json")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tmpfile.Name())

	if _, err := tmpfile.WriteString(invalidSpec); err != nil {
		t.Fatalf("failed to write to temp file: %v", err)
	}
	tmpfile.Close()

	// Setup
	ios, _, output, _ := gencli.TestIOS()
	actions := Actions{IOS: ios}

	args := gencli.OcliCheckArgs{PathToSpec: tmpfile.Name()}
	flags := gencli.OcliCheckFlags{FailOnErr: true}

	// Execute
	err = actions.OcliCheck(t.Context(), args, flags)

	// Verify - should return error
	if err == nil {
		t.Errorf("expected error for invalid spec with FailOnErr=true, got nil")
	}

	_, ok := err.(*gencli.ValidationError)
	if !ok {
		t.Errorf("expected CLIError, got %T", err)
	}

	outputStr := output.String()
	if !contains(outputStr, "✗ Validation failed") {
		t.Errorf("expected validation failed message, got: %s", outputStr)
	}
}

func TestOcliCheckInvalidSpecNoFailOnErr(t *testing.T) {
	// Create temporary file with invalid spec
	tmpfile, err := os.CreateTemp("", "invalid-spec-*.json")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tmpfile.Name())

	if _, err := tmpfile.WriteString(invalidSpec); err != nil {
		t.Fatalf("failed to write to temp file: %v", err)
	}
	tmpfile.Close()

	// Setup
	ios, _, output, _ := gencli.TestIOS()
	actions := Actions{IOS: ios}

	args := gencli.OcliCheckArgs{PathToSpec: tmpfile.Name()}
	flags := gencli.OcliCheckFlags{FailOnErr: false}

	// Execute
	err = actions.OcliCheck(t.Context(), args, flags)

	// Verify - should NOT return error
	if err != nil {
		t.Errorf("expected no error for invalid spec with FailOnErr=false, got: %v", err)
	}

	outputStr := output.String()
	if !contains(outputStr, "✗ Validation failed") {
		t.Errorf("expected validation failed message, got: %s", outputStr)
	}
}

func TestOcliCheckFileNotFound(t *testing.T) {
	// Setup
	ios, _, _, _ := gencli.TestIOS()
	actions := Actions{IOS: ios}

	args := gencli.OcliCheckArgs{PathToSpec: "/nonexistent/path/to/file.json"}
	flags := gencli.OcliCheckFlags{FailOnErr: true}

	// Execute
	err := actions.OcliCheck(t.Context(), args, flags)

	// Verify
	if err == nil {
		t.Errorf("expected error for nonexistent file, got nil")
	}

	cliErr, ok := err.(*gencli.ValidationError)
	if !ok {
		t.Errorf("expected CLIError, got %T", err)
	}

	if !contains(cliErr.Message, "file not found") {
		t.Errorf("expected 'file not found' in error message, got: %s", cliErr.Message)
	}
}

func TestOcliCheckDirectoryPath(t *testing.T) {
	// Create temporary directory
	tmpdir, err := os.MkdirTemp("", "test-dir-*")
	if err != nil {
		t.Fatalf("failed to create temp directory: %v", err)
	}
	defer os.RemoveAll(tmpdir)

	// Setup
	ios, _, _, _ := gencli.TestIOS()
	actions := Actions{IOS: ios}

	args := gencli.OcliCheckArgs{PathToSpec: tmpdir}
	flags := gencli.OcliCheckFlags{FailOnErr: true}

	// Execute
	err = actions.OcliCheck(t.Context(), args, flags)

	// Verify
	if err == nil {
		t.Errorf("expected error for directory path, got nil")
	}

	cliErr, ok := err.(*gencli.ValidationError)
	if !ok {
		t.Errorf("expected ValidationError, got %T", err)
	}

	if !contains(cliErr.Message, "is a directory") {
		t.Errorf("expected 'is a directory' in error message, got: %s", cliErr.Message)
	}
}

func TestOcliCheckUnsupportedFormat(t *testing.T) {
	// Create temporary file with unsupported extension
	tmpfile, err := os.CreateTemp("", "spec-*.txt")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tmpfile.Name())

	if _, err := tmpfile.WriteString(validSpecJSON); err != nil {
		t.Fatalf("failed to write to temp file: %v", err)
	}
	tmpfile.Close()

	// Setup
	ios, _, _, _ := gencli.TestIOS()
	actions := Actions{IOS: ios}

	args := gencli.OcliCheckArgs{PathToSpec: tmpfile.Name()}
	flags := gencli.OcliCheckFlags{FailOnErr: true}

	// Execute
	err = actions.OcliCheck(t.Context(), args, flags)

	// Verify
	if err == nil {
		t.Errorf("expected error for unsupported format, got nil")
	}

	cliErr, ok := err.(*gencli.ValidationError)
	if !ok {
		t.Errorf("expected ValidationError, got %T", err)
	}

	if !contains(cliErr.Message, "unsupported file format") {
		t.Errorf("expected 'unsupported file format' in error message, got: %s", cliErr.Message)
	}
}

func TestOcliCheckPermissionDenied(t *testing.T) {
	// Create temporary file
	tmpfile, err := os.CreateTemp("", "spec-*.json")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	filePath := tmpfile.Name()

	if _, err := tmpfile.WriteString(validSpecJSON); err != nil {
		t.Fatalf("failed to write to temp file: %v", err)
	}
	tmpfile.Close()

	// Remove read permissions
	if err := os.Chmod(filePath, 0000); err != nil {
		t.Fatalf("failed to change file permissions: %v", err)
	}
	defer func() {
		os.Chmod(filePath, 0644) // Restore permissions for cleanup
		os.Remove(filePath)
	}()

	// Setup
	ios, _, _, _ := gencli.TestIOS()
	actions := Actions{IOS: ios}

	args := gencli.OcliCheckArgs{PathToSpec: filePath}
	flags := gencli.OcliCheckFlags{FailOnErr: true}

	// Execute
	err = actions.OcliCheck(t.Context(), args, flags)

	// Verify
	if err == nil {
		t.Errorf("expected error for permission denied, got nil")
	}

	_, ok := err.(*gencli.ValidationError)
	if !ok {
		t.Errorf("expected ValidationError, got %T", err)
	}
}

func TestOcliCheckOutputFormatting(t *testing.T) {
	// Create temporary file with valid spec
	tmpfile, err := os.CreateTemp("", "spec-*.json")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tmpfile.Name())

	if _, err := tmpfile.WriteString(validSpecJSON); err != nil {
		t.Fatalf("failed to write to temp file: %v", err)
	}
	tmpfile.Close()

	// Setup
	ios, _, output, _ := gencli.TestIOS()
	actions := Actions{IOS: ios}

	args := gencli.OcliCheckArgs{PathToSpec: tmpfile.Name()}
	flags := gencli.OcliCheckFlags{FailOnErr: true}

	// Execute
	err = actions.OcliCheck(t.Context(), args, flags)

	// Verify output format
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	outputStr := output.String()

	// Check for proper formatting
	if !contains(outputStr, "✓ Checking") {
		t.Error("missing checking indicator")
	}
	if !contains(outputStr, "Format:") {
		t.Error("missing format line")
	}
	if !contains(outputStr, "✓ Document is valid") {
		t.Error("missing valid document message")
	}

	// Verify file path is included
	filename := filepath.Base(tmpfile.Name())
	if !contains(outputStr, filename) {
		t.Errorf("expected filename '%s' in output, got: %s", filename, outputStr)
	}
}

func TestOcliGenDocsHTMLComponentWritesJSAsset(t *testing.T) {
	specDir := t.TempDir()
	specPath := filepath.Join(specDir, "test-cli.ocs.yaml")
	if err := os.WriteFile(specPath, []byte(validSpecYAML), 0644); err != nil {
		t.Fatalf("failed to write temp spec file: %v", err)
	}

	outDir := filepath.Join(specDir, "docs")
	ios, _, _, _ := gencli.TestIOS()
	actions := Actions{IOS: ios}

	args := gencli.OcliGenDocsArgs{PathToSpec: specPath}
	flags := gencli.OcliGenDocsFlags{
		Format: "html-embed",
		Out:    outDir,
	}

	err := actions.OcliGenDocs(t.Context(), args, flags)
	if err != nil {
		t.Fatalf("unexpected error generating html embed docs: %v", err)
	}

	assetPath := filepath.Join(outDir, "ocli-docs.js")
	asset, err := os.ReadFile(assetPath)
	if err != nil {
		t.Fatalf("expected embed asset %q to be created: %v", assetPath, err)
	}

	if !contains(string(asset), "global.OcliDocs = OcliDocs") {
		t.Fatalf("expected embed asset to expose OcliDocs initializer")
	}

	legacyHTMLPath := filepath.Join(outDir, "test-cli.ocs.html")
	if _, err := os.Stat(legacyHTMLPath); err == nil {
		t.Fatalf("did not expect legacy embed html output at %q", legacyHTMLPath)
	}
}

// Helper function to check if a string contains a substring
func contains(str, substr string) bool {
	return bytes.Contains([]byte(str), []byte(substr))
}

func TestOcliGenCliCobra(t *testing.T) {
	specDir := t.TempDir()
	specPath := filepath.Join(specDir, "test-cli.ocs.yaml")
	if err := os.WriteFile(specPath, []byte(validSpecYAML), 0644); err != nil {
		t.Fatalf("failed to write temp spec file: %v", err)
	}

	outDir := filepath.Join(specDir, "out")
	ios, _, output, _ := gencli.TestIOS()
	actions := Actions{IOS: ios}

	args := gencli.OcliGenCliArgs{PathToSpec: specPath}
	flags := gencli.OcliGenCliFlags{Framework: "cobra", Out: outDir}

	err := actions.OcliGenCli(t.Context(), args, flags)
	if err != nil {
		t.Fatalf("unexpected error generating cobra CLI: %v", err)
	}

	if !contains(output.String(), "✓ CLI Code written to") {
		t.Errorf("expected success message in output, got: %s", output.String())
	}

	// Cobra generator writes Go files under gencli/.
	entries, err := os.ReadDir(filepath.Join(outDir, "gencli"))
	if err != nil {
		t.Fatalf("expected gencli output directory to be created: %v", err)
	}
	if len(entries) == 0 {
		t.Fatal("expected generated cobra files but got none")
	}
}

func TestOcliGenCliYargs(t *testing.T) {
	specDir := t.TempDir()
	specPath := filepath.Join(specDir, "test-cli.ocs.yaml")
	if err := os.WriteFile(specPath, []byte(validSpecYAML), 0644); err != nil {
		t.Fatalf("failed to write temp spec file: %v", err)
	}

	outDir := filepath.Join(specDir, "out")
	ios, _, output, _ := gencli.TestIOS()
	actions := Actions{IOS: ios}

	args := gencli.OcliGenCliArgs{PathToSpec: specPath}
	flags := gencli.OcliGenCliFlags{Framework: "yargs", Out: outDir}

	err := actions.OcliGenCli(t.Context(), args, flags)
	if err != nil {
		t.Fatalf("unexpected error generating yargs CLI: %v", err)
	}

	if !contains(output.String(), "✓ CLI Code written to") {
		t.Errorf("expected success message in output, got: %s", output.String())
	}

	// Yargs generator writes TypeScript files under gencli/.
	entries, err := os.ReadDir(filepath.Join(outDir, "gencli"))
	if err != nil {
		t.Fatalf("expected gencli output directory to be created: %v", err)
	}
	if len(entries) == 0 {
		t.Fatal("expected generated yargs files but got none")
	}
	// Spot-check that at least run.ts and actions.ts were emitted.
	fileNames := make(map[string]bool)
	for _, e := range entries {
		fileNames[e.Name()] = true
	}
	for _, expected := range []string{"run.gen.ts", "actions.gen.ts", "params.gen.ts", "errors.gen.ts", "help.gen.ts", "types.gen.ts"} {
		if !fileNames[expected] {
			t.Errorf("expected generated file %s to exist in output directory", expected)
		}
	}
}

func TestOcliGenCliUnsupportedFramework(t *testing.T) {
	specDir := t.TempDir()
	specPath := filepath.Join(specDir, "test-cli.ocs.yaml")
	if err := os.WriteFile(specPath, []byte(validSpecYAML), 0644); err != nil {
		t.Fatalf("failed to write temp spec file: %v", err)
	}

	ios, _, _, _ := gencli.TestIOS()
	actions := Actions{IOS: ios}

	args := gencli.OcliGenCliArgs{PathToSpec: specPath}
	flags := gencli.OcliGenCliFlags{Framework: "unsupported", Out: t.TempDir()}

	err := actions.OcliGenCli(t.Context(), args, flags)
	if err == nil {
		t.Fatal("expected error for unsupported framework, got nil")
	}
	if _, ok := err.(*gencli.ValidationError); !ok {
		t.Errorf("expected ValidationError for unsupported framework, got %T", err)
	}
	if !contains(err.Error(), "unsupported CLI framework") {
		t.Errorf("expected 'unsupported CLI framework' in error message, got: %s", err.Error())
	}
}

func TestOcliGenCliFileNotFound(t *testing.T) {
	ios, _, _, _ := gencli.TestIOS()
	actions := Actions{IOS: ios}

	args := gencli.OcliGenCliArgs{PathToSpec: "/nonexistent/path/to/spec.yaml"}
	flags := gencli.OcliGenCliFlags{Framework: "cobra", Out: t.TempDir()}

	err := actions.OcliGenCli(t.Context(), args, flags)
	if err == nil {
		t.Fatal("expected error for nonexistent spec file, got nil")
	}
	if _, ok := err.(*gencli.ValidationError); !ok {
		t.Errorf("expected ValidationError for missing file, got %T", err)
	}
}

func TestNewActions(t *testing.T) {
	a := NewActions("1.2.3")
	if a.Version() != "1.2.3" {
		t.Fatalf("expected version 1.2.3, got %q", a.Version())
	}
	if a.IOStreams() == nil {
		t.Fatal("expected non-nil IOStreams")
	}
}

func TestActionsHelpFuncAndUsageFunc(t *testing.T) {
	a := NewActions("1.0.0")
	cmd := &spec.CommandItem{Summary: "test command"}
	// HelpFunc and UsageFunc delegate to gencli defaults; verify they don't panic
	a.HelpFunc(cmd)
	_ = a.UsageFunc(cmd)
}

func TestOcliGenDocsDirectory(t *testing.T) {
	specDir := t.TempDir()
	specPath := filepath.Join(specDir, "specs")
	if err := os.Mkdir(specPath, 0755); err != nil {
		t.Fatalf("failed to create temp directory: %v", err)
	}

	ios, _, _, _ := gencli.TestIOS()
	actions := Actions{IOS: ios}

	args := gencli.OcliGenDocsArgs{PathToSpec: specPath}
	flags := gencli.OcliGenDocsFlags{Format: "markdown", Out: t.TempDir()}

	err := actions.OcliGenDocs(t.Context(), args, flags)
	if err == nil {
		t.Fatal("expected error for directory path, got nil")
	}
	if _, ok := err.(*gencli.ValidationError); !ok {
		t.Errorf("expected ValidationError for directory, got %T", err)
	}
}

func TestOcliGenDocsJSONSpec(t *testing.T) {
	specDir := t.TempDir()
	specPath := filepath.Join(specDir, "test-cli.ocs.json")
	if err := os.WriteFile(specPath, []byte(validSpecJSON), 0644); err != nil {
		t.Fatalf("failed to write temp spec file: %v", err)
	}

	outDir := t.TempDir()
	ios, _, _, _ := gencli.TestIOS()
	actions := Actions{IOS: ios}

	args := gencli.OcliGenDocsArgs{PathToSpec: specPath}
	flags := gencli.OcliGenDocsFlags{Format: "markdown", Out: outDir}

	err := actions.OcliGenDocs(t.Context(), args, flags)
	if err != nil {
		t.Fatalf("unexpected error generating docs from JSON spec: %v", err)
	}

	expectedOut := filepath.Join(outDir, "test-cli.ocs.md")
	if _, err := os.Stat(expectedOut); err != nil {
		t.Fatalf("expected output file %q to be created: %v", expectedOut, err)
	}
}

func TestOcliGenDocsUnsupportedExtension(t *testing.T) {
	specDir := t.TempDir()
	specPath := filepath.Join(specDir, "test-cli.ocs.txt")
	if err := os.WriteFile(specPath, []byte(validSpecYAML), 0644); err != nil {
		t.Fatalf("failed to write temp spec file: %v", err)
	}

	ios, _, _, _ := gencli.TestIOS()
	actions := Actions{IOS: ios}

	args := gencli.OcliGenDocsArgs{PathToSpec: specPath}
	flags := gencli.OcliGenDocsFlags{Format: "markdown", Out: t.TempDir()}

	err := actions.OcliGenDocs(t.Context(), args, flags)
	if err == nil {
		t.Fatal("expected error for unsupported extension, got nil")
	}
	if _, ok := err.(*gencli.ValidationError); !ok {
		t.Errorf("expected ValidationError for unsupported extension, got %T", err)
	}
}

func TestOcliGenDocsUnsupportedFormat(t *testing.T) {
	specDir := t.TempDir()
	specPath := filepath.Join(specDir, "test-cli.ocs.yaml")
	if err := os.WriteFile(specPath, []byte(validSpecYAML), 0644); err != nil {
		t.Fatalf("failed to write temp spec file: %v", err)
	}

	ios, _, _, _ := gencli.TestIOS()
	actions := Actions{IOS: ios}

	args := gencli.OcliGenDocsArgs{PathToSpec: specPath}
	flags := gencli.OcliGenDocsFlags{Format: "pdf", Out: t.TempDir()}

	err := actions.OcliGenDocs(t.Context(), args, flags)
	if err == nil {
		t.Fatal("expected error for unsupported format, got nil")
	}
	if _, ok := err.(*gencli.ValidationError); !ok {
		t.Errorf("expected ValidationError for unsupported format, got %T", err)
	}
}

func TestOcliGenDocsParseError(t *testing.T) {
	specDir := t.TempDir()
	specPath := filepath.Join(specDir, "test-cli.ocs.yaml")
	if err := os.WriteFile(specPath, []byte("invalid: [yaml: content:"), 0644); err != nil {
		t.Fatalf("failed to write temp spec file: %v", err)
	}

	ios, _, _, _ := gencli.TestIOS()
	actions := Actions{IOS: ios}

	args := gencli.OcliGenDocsArgs{PathToSpec: specPath}
	flags := gencli.OcliGenDocsFlags{Format: "markdown", Out: t.TempDir()}

	err := actions.OcliGenDocs(t.Context(), args, flags)
	if err == nil {
		t.Fatal("expected error for invalid YAML, got nil")
	}
	if _, ok := err.(*gencli.ValidationError); !ok {
		t.Errorf("expected ValidationError for parse error, got %T", err)
	}
}

func TestOcliGenDocsNoBadge(t *testing.T) {
	specDir := t.TempDir()
	specPath := filepath.Join(specDir, "test-cli.ocs.yaml")
	if err := os.WriteFile(specPath, []byte(validSpecYAML), 0644); err != nil {
		t.Fatalf("failed to write temp spec file: %v", err)
	}

	outDir := t.TempDir()
	ios, _, _, _ := gencli.TestIOS()
	actions := Actions{IOS: ios}

	args := gencli.OcliGenDocsArgs{PathToSpec: specPath}
	flags := gencli.OcliGenDocsFlags{Format: "markdown", Out: outDir, NoBadge: true}

	err := actions.OcliGenDocs(t.Context(), args, flags)
	if err != nil {
		t.Fatalf("unexpected error generating docs with --no-badge: %v", err)
	}

	outPath := filepath.Join(outDir, "test-cli.ocs.md")
	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("failed to read output file: %v", err)
	}
	if contains(string(data), "[![OpenCLI]") {
		t.Error("expected badge to be absent with NoBadge=true")
	}
}

func TestOcliGenDocsFileNotFound(t *testing.T) {
	ios, _, _, _ := gencli.TestIOS()
	actions := Actions{IOS: ios}

	args := gencli.OcliGenDocsArgs{PathToSpec: "/nonexistent/path/to/spec.yaml"}
	flags := gencli.OcliGenDocsFlags{Format: "markdown", Out: t.TempDir()}

	err := actions.OcliGenDocs(t.Context(), args, flags)
	if err == nil {
		t.Fatal("expected error for nonexistent file, got nil")
	}
	if _, ok := err.(*gencli.ValidationError); !ok {
		t.Errorf("expected ValidationError for missing file, got %T", err)
	}
}

func TestOcliGenDocsNoFooter(t *testing.T) {
	specDir := t.TempDir()
	specPath := filepath.Join(specDir, "test-cli.ocs.yaml")
	if err := os.WriteFile(specPath, []byte(validSpecYAML), 0644); err != nil {
		t.Fatalf("failed to write temp spec file: %v", err)
	}

	outDir := t.TempDir()
	ios, _, _, _ := gencli.TestIOS()
	actions := Actions{IOS: ios}

	args := gencli.OcliGenDocsArgs{PathToSpec: specPath}
	flags := gencli.OcliGenDocsFlags{Format: "markdown", Out: outDir, NoFooter: true}

	err := actions.OcliGenDocs(t.Context(), args, flags)
	if err != nil {
		t.Fatalf("unexpected error generating docs with --no-footer: %v", err)
	}

	outPath := filepath.Join(outDir, "test-cli.ocs.md")
	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("failed to read output file: %v", err)
	}
	if contains(string(data), "Generated with [OpenCLI]") {
		t.Error("expected footer to be absent with NoFooter=true")
	}
}

func TestOcliGenCliDirectory(t *testing.T) {
	specDir := t.TempDir()
	specPath := filepath.Join(specDir, "specs")
	if err := os.Mkdir(specPath, 0755); err != nil {
		t.Fatalf("failed to create temp directory: %v", err)
	}

	ios, _, _, _ := gencli.TestIOS()
	actions := Actions{IOS: ios}

	args := gencli.OcliGenCliArgs{PathToSpec: specPath}
	flags := gencli.OcliGenCliFlags{Framework: "cobra", Out: t.TempDir()}

	err := actions.OcliGenCli(t.Context(), args, flags)
	if err == nil {
		t.Fatal("expected error for directory path, got nil")
	}
	if _, ok := err.(*gencli.ValidationError); !ok {
		t.Errorf("expected ValidationError for directory, got %T", err)
	}
}

func TestOcliGenCliJSONSpec(t *testing.T) {
	specDir := t.TempDir()
	specPath := filepath.Join(specDir, "test-cli.ocs.json")
	if err := os.WriteFile(specPath, []byte(validSpecJSON), 0644); err != nil {
		t.Fatalf("failed to write temp spec file: %v", err)
	}

	outDir := t.TempDir()
	ios, _, _, _ := gencli.TestIOS()
	actions := Actions{IOS: ios}

	args := gencli.OcliGenCliArgs{PathToSpec: specPath}
	flags := gencli.OcliGenCliFlags{Framework: "cobra", Out: outDir}

	err := actions.OcliGenCli(t.Context(), args, flags)
	if err != nil {
		t.Fatalf("unexpected error generating CLI from JSON spec: %v", err)
	}

	entries, err := os.ReadDir(filepath.Join(outDir, "gencli"))
	if err != nil {
		t.Fatalf("expected gencli output directory to be created: %v", err)
	}
	if len(entries) == 0 {
		t.Fatal("expected generated cobra files but got none")
	}
}

func TestOcliGenCliUnsupportedExtension(t *testing.T) {
	specDir := t.TempDir()
	specPath := filepath.Join(specDir, "test-cli.ocs.txt")
	if err := os.WriteFile(specPath, []byte(validSpecYAML), 0644); err != nil {
		t.Fatalf("failed to write temp spec file: %v", err)
	}

	ios, _, _, _ := gencli.TestIOS()
	actions := Actions{IOS: ios}

	args := gencli.OcliGenCliArgs{PathToSpec: specPath}
	flags := gencli.OcliGenCliFlags{Framework: "cobra", Out: t.TempDir()}

	err := actions.OcliGenCli(t.Context(), args, flags)
	if err == nil {
		t.Fatal("expected error for unsupported extension, got nil")
	}
	if _, ok := err.(*gencli.ValidationError); !ok {
		t.Errorf("expected ValidationError for unsupported extension, got %T", err)
	}
}

func TestOcliGenCliParseError(t *testing.T) {
	specDir := t.TempDir()
	specPath := filepath.Join(specDir, "test-cli.ocs.yaml")
	if err := os.WriteFile(specPath, []byte("invalid: [yaml: content:"), 0644); err != nil {
		t.Fatalf("failed to write temp spec file: %v", err)
	}

	ios, _, _, _ := gencli.TestIOS()
	actions := Actions{IOS: ios}

	args := gencli.OcliGenCliArgs{PathToSpec: specPath}
	flags := gencli.OcliGenCliFlags{Framework: "cobra", Out: t.TempDir()}

	err := actions.OcliGenCli(t.Context(), args, flags)
	if err == nil {
		t.Fatal("expected error for invalid YAML, got nil")
	}
	if _, ok := err.(*gencli.ValidationError); !ok {
		t.Errorf("expected ValidationError for parse error, got %T", err)
	}
}

// `ocli gen cli --strict` (on by default) makes generated yargs CLIs reject unknown flags and
// subcommands; `--strict=false` keeps yargs' lenient parsing.
func TestOcliGenCliStrictFlag(t *testing.T) {
	specPath := filepath.Join(t.TempDir(), "test-cli.ocs.yaml")
	if err := os.WriteFile(specPath, []byte(validSpecYAML), 0644); err != nil {
		t.Fatalf("failed to write temp spec file: %v", err)
	}

	for _, tc := range []struct {
		name   string
		strict bool
	}{{"strict", true}, {"not strict", false}} {
		t.Run(tc.name, func(t *testing.T) {
			outDir := t.TempDir()
			ios, _, _, _ := gencli.TestIOS()
			actions := Actions{IOS: ios}

			flags := gencli.OcliGenCliFlags{Framework: "yargs", Out: outDir, Strict: tc.strict}
			if err := actions.OcliGenCli(t.Context(), gencli.OcliGenCliArgs{PathToSpec: specPath}, flags); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			run, err := os.ReadFile(filepath.Join(outDir, "gencli", "run.gen.ts"))
			if err != nil {
				t.Fatalf("expected gencli/run.ts to be generated: %v", err)
			}
			if got := strings.Contains(string(run), ".strictOptions()"); got != tc.strict {
				t.Errorf("run.ts strict options = %v, want %v", got, tc.strict)
			}
		})
	}
}

// Required flags are enforced by the generated command line, which reports every one that is missing
// in a single bad-user-input error: `ocli gen cli` needs both --out and --framework.
func TestRunReportsAllMissingRequiredFlags(t *testing.T) {
	t.Setenv("OCLI_CLI_FRAMEWORK", "")

	run := func(args ...string) (int, string) {
		ios, _, out, _ := gencli.TestIOS()
		original := os.Args
		os.Args = append([]string{"ocli"}, args...)
		t.Cleanup(func() { os.Args = original })
		code := gencli.Run(t.Context(), Actions{IOS: ios})
		return code, out.String()
	}

	code, out := run("gen", "cli", "spec.ocs.yaml")
	if code != gencli.ExitCodeBadUserInputErr {
		t.Fatalf("expected exit code %d, got %d (output: %q)", gencli.ExitCodeBadUserInputErr, code, out)
	}
	for _, want := range []string{"missing required flags:", "--out", "--framework (or set $OCLI_CLI_FRAMEWORK"} {
		if !strings.Contains(out, want) {
			t.Errorf("expected %q in %q", want, out)
		}
	}

	// once one is given, only the other is reported, with the singular wording
	code, out = run("gen", "cli", "--out", t.TempDir(), "spec.ocs.yaml")
	if code != gencli.ExitCodeBadUserInputErr || !strings.Contains(out, "--framework is required (or set $OCLI_CLI_FRAMEWORK") {
		t.Errorf("expected only --framework to be reported with exit code %d, got %d (output: %q)", gencli.ExitCodeBadUserInputErr, code, out)
	}
}

// A valid document with a warning still passes the check, even with --fail-on-err, and the warning is
// printed; a document without one prints none.
func TestOcliCheckWarnsOnRequiredFlagWithDefault(t *testing.T) {
	const withWarning = `opencliVersion: ` + spec.SchemaVersion + `
info:
  title: Test CLI
  binary: test
  version: 1.0.0
commands:
  test run:
    flags:
      - name: port
        type: integer
        required: true
        default: 8080
`
	run := func(t *testing.T, doc string) string {
		t.Helper()
		path := filepath.Join(t.TempDir(), "spec.yaml")
		if err := os.WriteFile(path, []byte(doc), 0o644); err != nil {
			t.Fatal(err)
		}
		ios, _, output, _ := gencli.TestIOS()
		err := Actions{IOS: ios}.OcliCheck(t.Context(), gencli.OcliCheckArgs{PathToSpec: path}, gencli.OcliCheckFlags{FailOnErr: true})
		if err != nil {
			t.Fatalf("warnings must not fail the check, got: %v", err)
		}
		return output.String()
	}

	out := run(t, withWarning)
	for _, want := range []string{"✓ Document is valid", "⚠ 1 warning(s):", "flag 'port' is required but also has a default"} {
		if !contains(out, want) {
			t.Errorf("expected %q in output, got: %s", want, out)
		}
	}
	if out := run(t, validSpecYAML); contains(out, "warning") {
		t.Errorf("a clean document must print no warnings, got: %s", out)
	}
}
