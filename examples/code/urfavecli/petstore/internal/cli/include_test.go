package cli

import (
	"strings"
	"testing"
)

// TestGlobalIncludeFlag covers the global, repeatable `--include` flag with choices. The generator
// types it as []PetstoreInclude, converts every value (from the command line or the
// PETSTORE_INCLUDE environment variable) and rejects any value outside the declared choices before
// the action runs.
func TestGlobalIncludeFlag(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		env     string
		code    int
		include string // the "include:" line the action prints, or "" for none
		message string // text expected in the output of a rejected run
	}{
		{name: "absent", args: []string{"store", "inventory"}, code: 0},
		{name: "single value", args: []string{"--include", "tags", "store", "inventory"}, code: 0, include: "include: tags"},
		{name: "repeated, in order", args: []string{"--include", "tags", "--include", "category", "store", "inventory"}, code: 0, include: "include: tags,category"},
		{name: "equals syntax", args: []string{"--include=category", "store", "inventory"}, code: 0, include: "include: category"},
		{name: "after the subcommand", args: []string{"store", "inventory", "--include", "tags"}, code: 0, include: "include: tags"},
		{name: "top level command", args: []string{"--include", "tags", "list"}, code: 0, include: "include: tags"},
		{name: "alongside a command flag", args: []string{"pet", "add", "--include", "category", "-n", "Rex"}, code: 0, include: "include: category"},
		{name: "from the environment", args: []string{"store", "inventory"}, env: "tags", code: 0, include: "include: tags"},
		{name: "command line wins over the environment", args: []string{"--include", "category", "store", "inventory"}, env: "tags", code: 0, include: "include: category"},
		{name: "invalid value", args: []string{"--include", "bogus", "store", "inventory"}, code: 2, message: "invalid value for --include flag: bogus"},
		{name: "one invalid value among valid ones", args: []string{"--include", "tags", "--include", "bogus", "store", "inventory"}, code: 2, message: "invalid value for --include flag: bogus"},
		{name: "invalid value from the environment", args: []string{"store", "inventory"}, env: "bogus", code: 2, message: "invalid value for --include flag: bogus"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Always set the variable so a value from the outer environment never leaks in; the
			// alternative source ignores an empty one.
			t.Setenv("PETSTORE_INCLUDE", tt.env)

			code, out := runPetstore(t, tt.args...)
			if code != tt.code {
				t.Fatalf("expected exit code %d, got %d (output: %q)", tt.code, code, out)
			}
			if tt.code != 0 {
				if tt.message != "" && !strings.Contains(out, tt.message) {
					t.Fatalf("expected %q in output, got %q", tt.message, out)
				}
				if strings.Contains(out, "invoked") {
					t.Fatalf("the action must not run for invalid input, got %q", out)
				}
				return
			}
			if tt.include == "" {
				if strings.Contains(out, "include:") {
					t.Fatalf("expected no include output, got %q", out)
				}
				return
			}
			if !strings.Contains(out, tt.include+"\n") {
				t.Fatalf("expected %q in output, got %q", tt.include, out)
			}
		})
	}
}
