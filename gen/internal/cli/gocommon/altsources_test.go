package gocommon

import (
	"go/ast"
	"go/parser"
	"slices"
	"strconv"
	"testing"

	"github.com/bcdxn/opencli/spec"
)

func TestFormatAltSources(t *testing.T) {
	env := spec.AlternativeSource{Type: "$ENV", Property: "PETSTORE_USER"}
	file := spec.AlternativeSource{Type: "$FILE", Property: "$.auth.user"}

	tests := []struct {
		name    string
		sources []spec.AlternativeSource
		want    string
	}{
		// A flag without alternative sources must still yield an expression that compiles.
		{"nil", nil, "nil"},
		{"empty", []spec.AlternativeSource{}, "nil"},
		{"single", []spec.AlternativeSource{env}, `[]AltSource{{Type: "$ENV", Property: "PETSTORE_USER"}}`},
		// The generated code tries the sources in order, so the declared order is their precedence.
		{
			"env_before_file", []spec.AlternativeSource{env, file},
			`[]AltSource{{Type: "$ENV", Property: "PETSTORE_USER"}, {Type: "$FILE", Property: "$.auth.user"}}`,
		},
		{
			"file_before_env", []spec.AlternativeSource{file, env},
			`[]AltSource{{Type: "$FILE", Property: "$.auth.user"}, {Type: "$ENV", Property: "PETSTORE_USER"}}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FormatAltSources(tt.sources); got != tt.want {
				t.Errorf("FormatAltSources(%+v)\n  = %s\nwant %s", tt.sources, got, tt.want)
			}
		})
	}
}

// The result is pasted into generated source, so whatever a property contains has to stay inside its
// string literal: it must parse as Go and read back unchanged.
func TestFormatAltSources_EscapesProperties(t *testing.T) {
	properties := []string{
		`$.auth["user name"]`,
		`C:\config\user`,
		"line one\nline two",
		`"}}; panic("injected`,
		"ключ",
	}
	var sources []spec.AlternativeSource
	for _, p := range properties {
		sources = append(sources, spec.AlternativeSource{Type: "$FILE", Property: p})
	}

	code := FormatAltSources(sources)
	expr, err := parser.ParseExpr(code)
	if err != nil {
		t.Fatalf("not a Go expression: %v\n%s", err, code)
	}
	literal, ok := expr.(*ast.CompositeLit)
	if !ok {
		t.Fatalf("got %T, want a composite literal\n%s", expr, code)
	}

	var got []string
	for _, element := range literal.Elts {
		for _, field := range element.(*ast.CompositeLit).Elts {
			kv := field.(*ast.KeyValueExpr)
			if kv.Key.(*ast.Ident).Name != "Property" {
				continue
			}
			value, err := strconv.Unquote(kv.Value.(*ast.BasicLit).Value)
			if err != nil {
				t.Fatalf("unquoting %s: %v", kv.Value.(*ast.BasicLit).Value, err)
			}
			got = append(got, value)
		}
	}
	if !slices.Equal(got, properties) {
		t.Errorf("properties read back as %q, want %q", got, properties)
	}
}
