package yargs

import (
	"testing"

	"github.com/bcdxn/opencli/spec"
)

func TestYargsCommandDSL(t *testing.T) {
	tests := []struct {
		name string
		cmd  spec.CommandItem
		want string
	}{
		{"no arguments", spec.CommandItem{Segment: "list"}, "list"},
		{"required", spec.CommandItem{Segment: "get", Args: []spec.ArgumentItem{{Name: "id", Required: true}}}, "get"},
		{"optional", spec.CommandItem{Segment: "add", Args: []spec.ArgumentItem{{Name: "path"}}}, "add"},
		{"required then optional", spec.CommandItem{Segment: "x", Args: []spec.ArgumentItem{{Name: "a", Required: true}, {Name: "b"}}}, "x"},
		{"required variadic", spec.CommandItem{Segment: "rm", Args: []spec.ArgumentItem{{Name: "files", Required: true, Variadic: true}}}, "rm"},
		{"optional variadic", spec.CommandItem{Segment: "rm", Args: []spec.ArgumentItem{{Name: "files", Variadic: true}}}, "rm"},
		{"required then variadic", spec.CommandItem{Segment: "cp", Args: []spec.ArgumentItem{{Name: "dest", Required: true}, {Name: "src", Variadic: true}}}, "cp"},
		{"passthrough is not positional", spec.CommandItem{Segment: "list", Args: []spec.ArgumentItem{{Name: "rest", Passthrough: true}}}, "list"},
		{"passthrough after positional", spec.CommandItem{Segment: "run", Args: []spec.ArgumentItem{{Name: "n"}, {Name: "rest", Passthrough: true, Required: true}}}, "run"},
		{"command aliases", spec.CommandItem{Segment: "list", Aliases: []string{"ls"}, Args: []spec.ArgumentItem{{Name: "q"}}}, "list|ls"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := yargsCommandDSL(&tt.cmd); got != tt.want {
				t.Errorf("yargsCommandDSL = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestYargsArgFieldType(t *testing.T) {
	tests := []struct {
		arg  spec.ArgumentItem
		want string
	}{
		{spec.ArgumentItem{Type: "string"}, "string"},
		{spec.ArgumentItem{Type: "integer"}, "number"},
		{spec.ArgumentItem{Type: "boolean"}, "boolean"},
		{spec.ArgumentItem{Type: "string", Variadic: true}, "string[]"},
		{spec.ArgumentItem{Type: "number", Variadic: true}, "number[]"},
		{spec.ArgumentItem{Type: "string", Passthrough: true}, "string[]"},
		// passthrough values are literal strings whatever type the spec declares
		{spec.ArgumentItem{Type: "integer", Passthrough: true}, "string[]"},
	}
	for _, tt := range tests {
		if got := yargsArgFieldType(tt.arg); got != tt.want {
			t.Errorf("yargsArgFieldType(%+v) = %q, want %q", tt.arg, got, tt.want)
		}
	}
}

func TestYargsFlagDefault_ScalarOnVariadicIsWrapped(t *testing.T) {
	if got := yargsFlagDefault("english", true); got != `["english"]` {
		t.Errorf("variadic scalar default = %s", got)
	}
	if got := yargsFlagDefault([]string{"a", "b"}, true); got != `["a", "b"]` {
		t.Errorf("variadic list default = %s", got)
	}
	if got := yargsFlagDefault("english", false); got != `"english"` {
		t.Errorf("scalar default = %s", got)
	}
	if got := yargsFlagDefault(nil, true); got != "" {
		t.Errorf("nil default = %q", got)
	}
}
