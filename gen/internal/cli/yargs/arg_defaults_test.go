package yargs

import (
	"math"
	"testing"

	"github.com/bcdxn/opencli/spec"
)

// The yargs generator renders an argument's default as a TypeScript literal of the argument's type,
// and nothing for a default that does not apply (or a type the codec does not produce).
func TestYargsArgDefaultLit(t *testing.T) {
	for name, tt := range map[string]struct {
		arg  spec.ArgumentItem
		want string
	}{
		"string":                 {spec.ArgumentItem{Default: `say "hi"`}, `"say \"hi\""`},
		"integer":                {spec.ArgumentItem{Default: int64(5)}, "5"},
		"number":                 {spec.ArgumentItem{Default: 1.5}, "1.5"},
		"whole number":           {spec.ArgumentItem{Default: float64(2)}, "2"},
		"boolean":                {spec.ArgumentItem{Default: true}, "true"},
		"no default":             {spec.ArgumentItem{}, ""},
		"required ignores it":    {spec.ArgumentItem{Required: true, Default: "x"}, ""},
		"variadic ignores it":    {spec.ArgumentItem{Variadic: true, Default: "x"}, ""},
		"passthrough ignores it": {spec.ArgumentItem{Passthrough: true, Default: "x"}, ""},
		"an unexpected Go type":  {spec.ArgumentItem{Default: []string{"a"}}, ""},
		// A document passed straight to gen.CLI has not been through the codec, so its defaults may
		// have any Go numeric type.
		"int":                 {spec.ArgumentItem{Default: 5}, "5"},
		"negative int":        {spec.ArgumentItem{Default: -5}, "-5"},
		"int8":                {spec.ArgumentItem{Default: int8(5)}, "5"},
		"int16":               {spec.ArgumentItem{Default: int16(5)}, "5"},
		"int32":               {spec.ArgumentItem{Default: int32(5)}, "5"},
		"uint":                {spec.ArgumentItem{Default: uint(5)}, "5"},
		"uint8":               {spec.ArgumentItem{Default: uint8(5)}, "5"},
		"uint64 beyond int64": {spec.ArgumentItem{Default: uint64(18446744073709551615)}, "18446744073709551615"},
		"float32":             {spec.ArgumentItem{Default: float32(0.1)}, "0.1"},
		"a named string type": {spec.ArgumentItem{Default: namedString("fast")}, `"fast"`},
		"NaN":                 {spec.ArgumentItem{Default: math.NaN()}, "NaN"},
		"positive infinity":   {spec.ArgumentItem{Default: math.Inf(1)}, "Infinity"},
		"negative infinity":   {spec.ArgumentItem{Default: math.Inf(-1)}, "-Infinity"},
	} {
		if got := yargsArgDefaultLit(tt.arg); got != tt.want {
			t.Errorf("%s: yargsArgDefaultLit() = %q, want %q", name, got, tt.want)
		}
	}
}

type namedString string
