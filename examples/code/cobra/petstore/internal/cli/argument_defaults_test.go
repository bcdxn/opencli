package cli

import (
	"strings"
	"testing"
)

// The spec gives `pet add`'s optional path-to-req-body argument the default ./pet.json (and omits its
// type, which then defaults to string): the action receives the default when the argument is left out,
// and the value given on the command line otherwise. Help shows the default.
func TestArgumentDefault(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    []string
		notWant []string
	}{
		{"default applies when the argument is omitted", []string{"pet", "add"}, []string{"petstore pet add invoked", "path-to-req-body: ./pet.json"}, nil},
		{"a given value replaces the default", []string{"pet", "add", "./rex.json"}, []string{"path-to-req-body: ./rex.json"}, []string{"./pet.json"}},
		{"the default applies next to flags", []string{"pet", "add", "--name", "Rex"}, []string{"path-to-req-body: ./pet.json"}, nil},
		{"an argument without a default stays empty", []string{"pet", "update"}, []string{"petstore pet update invoked"}, []string{"path-to-req-body:"}},
		{"help shows the default", []string{"pet", "add", "--help"}, []string{"<path-to-req-body>", `(default "./pet.json")`}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, out := runPetstore(t, tt.args...)
			if code != 0 {
				t.Fatalf("expected exit code 0, got %d (output: %q)", code, out)
			}
			for _, want := range tt.want {
				if !strings.Contains(out, want) {
					t.Errorf("expected output to contain %q, got %q", want, out)
				}
			}
			for _, notWant := range tt.notWant {
				if strings.Contains(out, notWant) {
					t.Errorf("expected output not to contain %q, got %q", notWant, out)
				}
			}
		})
	}
}
