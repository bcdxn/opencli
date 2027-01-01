package gen

import (
	_ "embed"
	"testing"

	"github.com/bcdxn/opencli/spec"
)

func TestCLIFrameworkIsValid(t *testing.T) {
	tests := []struct {
		f    CLIFramework
		want bool
	}{
		{CobraFramework, true},
		{YargsFramework, true},
		{UrfaveCliFramework, true},
		{"INVALID", false},
		{"", false},
	}
	for _, tt := range tests {
		got := tt.f.IsValid()
		if got != tt.want {
			t.Errorf("CLIFramework(%q).IsValid() = %v, want %v", tt.f, got, tt.want)
		}
	}
}

func TestCLI_NilDoc(t *testing.T) {
	_, err := CLI(nil)
	if err == nil || err.Error() != "provided specification document was nil" {
		t.Fatalf("expected nil document error but got %s", err)
	}
}

func TestCLI_InvalidFramework(t *testing.T) {
	doc := &spec.Document{}
	_, err := CLI(doc, GenCLIWithFramework("INVALID"))
	if err == nil {
		t.Fatal("expected error for invalid framework")
	}
}

func TestDocFormatIsValid(t *testing.T) {
	tests := []struct {
		f    DocFormat
		want bool
	}{
		{Markdown, true},
		{HTML_PAGE, true},
		{HTML_EMBED, true},
		{MAN, true},
		{"INVALID", false},
	}
	for _, tt := range tests {
		got := tt.f.IsValid()
		if got != tt.want {
			t.Errorf("DocFormat(%q).IsValid() = %v, want %v", tt.f, got, tt.want)
		}
	}
}

func TestDocs_InvalidFormat(t *testing.T) {
	doc := &spec.Document{}
	_, err := Docs(doc, DocsWithFormat("INVALID"))
	if err == nil {
		t.Fatal("expected error for invalid format")
	}
}

func TestDocs_ManPageNotImplemented(t *testing.T) {
	doc := &spec.Document{}
	_, err := Docs(doc, DocsWithFormat(MAN))
	if err == nil {
		t.Fatal("expected error for ManPage format")
	}
}

func TestDocsOptions(t *testing.T) {
	// Verify functional options work without panic
	doc := &spec.Document{}
	_, _ = Docs(doc, DocsWithoutFooter())
	_, _ = Docs(doc, DocsWithoutBadge())
	_, _ = Docs(doc, DocsWithoutFooter(), DocsWithoutBadge())
}

func TestDocs_HTMLPage(t *testing.T) {
	doc := &spec.Document{}
	out, err := Docs(doc, DocsWithFormat(HTML_PAGE))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(out) == 0 {
		t.Fatal("expected HTML output")
	}
}
