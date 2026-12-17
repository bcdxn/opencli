package validate

import (
	"errors"
	"strings"
	"testing"

	"github.com/bcdxn/opencli/spec"
)

// These tests exercise the logical validation pass directly. Documents loaded through ValidateYAML
// or ValidateJSON are rejected by the JSON Schema before reaching this pass, so documents built in Go
// are the only way to reach it with an invalid count flag.

func docWithFlags(global []spec.FlagItem, cmd []spec.FlagItem) *spec.Document {
	doc := &spec.Document{
		Commands: &spec.CommandItem{CommandLine: "test", Kind: spec.CommandKindAction, Flags: cmd},
	}
	if global != nil {
		doc.Global = &spec.Global{Flags: global}
	}
	return doc
}

func TestRunLogicalValidations_CountFlag(t *testing.T) {
	valid := spec.FlagItem{Name: "verbose", Type: spec.TypeCount, Aliases: []string{"v"}}
	variadic := spec.FlagItem{Name: "verbose", Type: spec.TypeCount, Variadic: true}
	choices := spec.FlagItem{Name: "quiet", Type: spec.TypeCount, Choices: []spec.Choice{{Value: 1}}}

	tests := []struct {
		name    string
		doc     *spec.Document
		wantErr string
		wantPth string
	}{
		{"valid command count flag", docWithFlags(nil, []spec.FlagItem{valid}), "", ""},
		{"valid global count flag", docWithFlags([]spec.FlagItem{valid}, nil), "", ""},
		{"command count flag variadic", docWithFlags(nil, []spec.FlagItem{variadic}), "cannot be variadic", "flags[0]"},
		{"command count flag choices", docWithFlags(nil, []spec.FlagItem{choices}), "cannot define choices", "flags[0]"},
		{"global count flag variadic", docWithFlags([]spec.FlagItem{variadic}, nil), "cannot be variadic", "global.flags[0]"},
		{"global count flag choices", docWithFlags([]spec.FlagItem{valid, choices}, nil), "cannot define choices", "global.flags[1]"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := runLogicalValidations(tt.doc)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("expected no error, got: %v", err)
				}
				return
			}
			var verr *ValidationError
			if !errors.As(err, &verr) {
				t.Fatalf("expected *ValidationError, got: %v", err)
			}
			if !strings.Contains(verr.Message, tt.wantErr) {
				t.Fatalf("expected message containing %q, got: %q", tt.wantErr, verr.Message)
			}
			if !strings.Contains(verr.Path, tt.wantPth) {
				t.Fatalf("expected path containing %q, got: %q", tt.wantPth, verr.Path)
			}
		})
	}
}

// Global flags are held to the same rules as command flags.
func TestRunLogicalValidations_GlobalFlagRules(t *testing.T) {
	tests := []struct {
		name    string
		flags   []spec.FlagItem
		wantErr string
	}{
		{"minItems without variadic", []spec.FlagItem{{Name: "tag", Type: "string", MinItems: 1}}, "minItems but is not variadic"},
		{"maxItems without variadic", []spec.FlagItem{{Name: "tag", Type: "string", MaxItems: 1}}, "maxItems but is not variadic"},
		{"minItems greater than maxItems", []spec.FlagItem{{Name: "tag", Type: "string", Variadic: true, MinItems: 3, MaxItems: 1}}, "minItems (3) greater than maxItems (1)"},
		{"valid variadic", []spec.FlagItem{{Name: "tag", Type: "string", Variadic: true, MinItems: 1, MaxItems: 3}}, ""},
		{"duplicate name", []spec.FlagItem{{Name: "a", Type: "string"}, {Name: "a", Type: "string"}}, "duplicate flag name 'a'"},
		{"duplicate alias", []spec.FlagItem{{Name: "a", Type: "string", Aliases: []string{"x"}}, {Name: "b", Type: "string", Aliases: []string{"x"}}}, "duplicate flag alias 'x'"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := runLogicalValidations(docWithFlags(tt.flags, nil))
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("expected no error, got: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected error containing %q, got: %v", tt.wantErr, err)
			}
		})
	}
}

// The JSON Schema also rejects these, but documents built in Go skip the schema, so the logical pass
// keeps its own copy of the rules.
func TestRunLogicalValidations_MinMaxItemsWithoutVariadic(t *testing.T) {
	cmd := func(args []spec.ArgumentItem, flags []spec.FlagItem) *spec.Document {
		return &spec.Document{Commands: &spec.CommandItem{CommandLine: "test", Kind: spec.CommandKindAction, Args: args, Flags: flags}}
	}
	tests := []struct {
		name    string
		doc     *spec.Document
		wantErr string
	}{
		{"arg minItems", cmd([]spec.ArgumentItem{{Name: "a", MinItems: 1}}, nil), "argument 'a' has minItems but is not variadic"},
		{"arg maxItems", cmd([]spec.ArgumentItem{{Name: "a", MaxItems: 1}}, nil), "argument 'a' has maxItems but is not variadic"},
		{"flag minItems", cmd(nil, []spec.FlagItem{{Name: "f", Type: "string", MinItems: 1}}), "flag 'f' has minItems but is not variadic"},
		{"flag maxItems", cmd(nil, []spec.FlagItem{{Name: "f", Type: "string", MaxItems: 1}}), "flag 'f' has maxItems but is not variadic"},
		{"two variadic args", cmd([]spec.ArgumentItem{{Name: "a", Variadic: true}, {Name: "b", Variadic: true}}, nil), "only one variadic argument may be declared"},
		{"variadic arg not last", cmd([]spec.ArgumentItem{{Name: "a", Variadic: true}, {Name: "b"}}, nil), "variadic argument 'a' must be the last positional argument"},
		{"passthrough after variadic", cmd([]spec.ArgumentItem{{Name: "a", Variadic: true}, {Name: "b", Passthrough: true}}, nil), ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := runLogicalValidations(tt.doc)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("expected no error, got: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected error containing %q, got: %v", tt.wantErr, err)
			}
		})
	}
}
