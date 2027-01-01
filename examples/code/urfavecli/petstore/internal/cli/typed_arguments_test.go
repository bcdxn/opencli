package cli

import (
	"strings"
	"testing"
)

// `store order delete <id>` declares an integer argument and `pet find-by-status [limit]` an optional
// integer one with the default 10. An integer argument reaches the action as an int64 (the actions
// print it with %d), a default has the same type, and a value that is not a whole number is bad user
// input reported before the action runs.
func TestIntegerArguments(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"a required integer argument", []string{"store", "order", "delete", "42"}, "id: 42\n"},
		{"leading zeros are parsed", []string{"store", "order", "delete", "007"}, "id: 7\n"},
		{"zero is a value", []string{"store", "order", "delete", "0"}, "id: 0\n"},
		{"an optional integer argument", []string{"pet", "find-by-status", "3", "--status", "available"}, "limit: 3\n"},
		{"the default has the integer type", []string{"pet", "find-by-status", "--status", "available"}, "limit: 10\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, out := runPetstore(t, tt.args...)
			if code != 0 || !strings.Contains(out, tt.want) {
				t.Fatalf("expected exit code 0 and %q, got %d (output: %q)", tt.want, code, out)
			}
		})
	}

	for _, bad := range []string{"abc", "1.5", "1e3", "0x10", "9223372036854775808"} {
		for _, args := range [][]string{
			{"store", "order", "delete", bad},
			{"pet", "find-by-status", bad, "--status", "available"},
		} {
			t.Run("not an integer: "+strings.Join(args, " "), func(t *testing.T) {
				code, out := runPetstore(t, args...)
				if code != badUserInputExitCode {
					t.Fatalf("expected exit code %d, got %d (output: %q)", badUserInputExitCode, code, out)
				}
				if !strings.Contains(out, "argument: "+bad+" (expected an integer)") {
					t.Fatalf("expected the bad value to be reported, got %q", out)
				}
				if strings.Contains(out, "invoked") {
					t.Fatalf("the action must not run, got %q", out)
				}
			})
		}
	}
}
