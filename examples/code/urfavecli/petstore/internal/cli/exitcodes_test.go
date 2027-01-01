package cli

import (
	"strings"
	"testing"
)

// The spec names three extra exit codes under global.exitCodes (PET_NOT_FOUND, RATE_LIMITED and
// INVALID_PET_ID). The generator turns each into a constant, and `pet get` returns them for a few
// stand-in IDs, so the process really exits with the named code.
func TestNamedExitCodes(t *testing.T) {
	tests := []struct {
		args    []string
		code    int
		message string
	}{
		{[]string{"pet", "get", "--id", "404"}, 3, "no pet exists with ID 404"},
		{[]string{"pet", "get", "--id", "429"}, 4, "rate limit exceeded"},
		{[]string{"pet", "get", "--id", "0"}, 65, "the pet ID must be a positive integer"},
		{[]string{"pet", "get", "--id=-5"}, 65, "the pet ID must be a positive integer"},
		// INVALID_PET_ID shares BAD_USER_INPUT_ERROR with the built-in code 2, which generated
		// validation keeps using.
		{[]string{"pet", "get", "--id", "abc"}, 2, ""},
		{[]string{"pet", "get", "--id", "7"}, 0, "petstore pet get invoked"},
	}
	for _, tt := range tests {
		t.Run(strings.Join(tt.args, " "), func(t *testing.T) {
			code, out := runPetstore(t, tt.args...)
			if code != tt.code {
				t.Fatalf("expected exit code %d, got %d (output: %q)", tt.code, code, out)
			}
			if !strings.Contains(out, tt.message) {
				t.Fatalf("expected output to contain %q, got %q", tt.message, out)
			}
		})
	}
}
