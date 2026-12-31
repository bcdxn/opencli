package codec_test

import (
	"strings"
	"testing"

	"github.com/bcdxn/opencli/codec"
	"github.com/bcdxn/opencli/spec"
)

// Input that is missing or malformed is an error from the decoder, never a panic or an empty document.
func TestUnmarshal_RejectsMissingAndMalformedInput(t *testing.T) {
	tests := []struct {
		name    string
		decode  func([]byte) (*spec.Document, error)
		input   []byte
		wantErr string
	}{
		{"JSON: nil input", codec.UnmarshalJSON, nil, "spec document is nil"},
		{"YAML: nil input", codec.UnmarshalYAML, nil, "spec document is nil"},
		{"JSON: not JSON", codec.UnmarshalJSON, []byte("{"), ""},
		{"YAML: not YAML", codec.UnmarshalYAML, []byte("info: [unclosed"), ""},
		{"JSON: a command with a bad default", codec.UnmarshalJSON, []byte(`{"opencliVersion":"` + spec.SchemaVersion + `","info":{"title":"T","version":"1.0.0","binary":"t"},"commands":{"t run":{"flags":[{"name":"f","type":"integer","default":"many"}]}}}`), "error building OpenCLI spec document"},
		{"YAML: a global flag with a bad default", codec.UnmarshalYAML, []byte("opencliVersion: " + spec.SchemaVersion + "\ninfo: {title: T, version: 1.0.0, binary: t}\nglobal:\n  flags:\n    - {name: f, type: boolean, default: 1}\n"), "error building OpenCLI spec document"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc, err := tt.decode(tt.input)
			if err == nil {
				t.Fatalf("expected an error, got the document %+v", doc)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("error = %q, want it to contain %q", err, tt.wantErr)
			}
			if doc != nil {
				t.Errorf("an error must come with no document, got %+v", doc)
			}
		})
	}
}

func TestMarshal_RejectsANilDocument(t *testing.T) {
	if _, err := codec.MarshalJSON(nil); err == nil || !strings.Contains(err.Error(), "spec document is nil") {
		t.Errorf("MarshalJSON(nil) error = %v", err)
	}
	if _, err := codec.MarshalYAML(nil); err == nil || !strings.Contains(err.Error(), "spec document is nil") {
		t.Errorf("MarshalYAML(nil) error = %v", err)
	}
}

// A default that no encoding can express (here a channel, which can only come from code building a
// document by hand) is reported as an error from both encoders.
func TestMarshal_ReportsAValueItCannotEncode(t *testing.T) {
	doc, err := codec.UnmarshalYAML(defaultTestSpecYAML(t, "{name: f, type: string}"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	doc.Commands.Flags[0].Default = make(chan int)

	if _, err := codec.MarshalJSON(doc); err == nil || !strings.Contains(err.Error(), "error marshaling OpenCLI spec document") {
		t.Errorf("MarshalJSON error = %v", err)
	}
	if _, err := codec.MarshalYAML(doc); err == nil || !strings.Contains(err.Error(), "error marshaling OpenCLI spec document") {
		t.Errorf("MarshalYAML error = %v", err)
	}
}

// `commands` is optional in the schema, so a document with only `info` is valid: it decodes to a
// document with no command tree and encodes back without inventing one.
func TestDocumentWithoutCommands(t *testing.T) {
	const yamlDoc = "opencliVersion: " + spec.SchemaVersion + "\ninfo:\n  title: T\n  version: 1.0.0\n  binary: t\n"

	doc, err := codec.UnmarshalYAML([]byte(yamlDoc))
	if err != nil {
		t.Fatalf("YAML: unexpected error: %v", err)
	}
	if doc.Commands != nil {
		t.Errorf("YAML: Commands = %+v, want none", doc.Commands)
	}
	if out, err := codec.MarshalYAML(doc); err != nil || strings.Contains(string(out), "commands") {
		t.Errorf("YAML: marshal = %q, %v; want no commands section", out, err)
	}

	doc, err = codec.UnmarshalJSON([]byte(`{"opencliVersion":"` + spec.SchemaVersion + `","info":{"title":"T","version":"1.0.0","binary":"t"}}`))
	if err != nil {
		t.Fatalf("JSON: unexpected error: %v", err)
	}
	if doc.Commands != nil {
		t.Errorf("JSON: Commands = %+v, want none", doc.Commands)
	}
	if out, err := codec.MarshalJSON(doc); err != nil || strings.Contains(string(out), `"commands":{`) {
		t.Errorf("JSON: marshal = %q, %v; want no command tree", out, err)
	}
}
