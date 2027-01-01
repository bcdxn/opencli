package codegen

import (
	"reflect"
	"testing"

	"github.com/bcdxn/opencli/spec"
)

func TestResolveExitCodes(t *testing.T) {
	t.Run("defaults without exitCodes", func(t *testing.T) {
		_, got, err := ResolveExitCodes(&spec.Document{})
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, ExitCodeValues{OK: 0, Internal: 1, BadUserInput: 2}) {
			t.Fatalf("unexpected defaults: %+v", got)
		}
	})
	t.Run("spec values override by category", func(t *testing.T) {
		_, got, err := ResolveExitCodes(&spec.Document{Global: &spec.Global{ExitCodes: []spec.ExitCode{
			{Code: 0, Category: "OK"},
			{Code: 10, Category: "INTERNAL_CLI_ERROR"},
			{Code: 64, Category: "BAD_USER_INPUT_ERROR"},
			{Code: 77, Category: "UNAUTHORIZED_ERROR"},
		}}})
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, ExitCodeValues{OK: 0, Internal: 10, BadUserInput: 64}) {
			t.Fatalf("unexpected values: %+v", got)
		}
	})
	t.Run("missing category keeps default", func(t *testing.T) {
		_, got, err := ResolveExitCodes(&spec.Document{Global: &spec.Global{ExitCodes: []spec.ExitCode{{Code: 64, Category: "BAD_USER_INPUT_ERROR"}}}})
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, ExitCodeValues{OK: 0, Internal: 1, BadUserInput: 64}) {
			t.Fatalf("unexpected values: %+v", got)
		}
	})
}
