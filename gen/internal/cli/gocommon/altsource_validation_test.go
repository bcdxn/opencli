package gocommon

import (
	"testing"
)

func TestGoAltKind(t *testing.T) {
	for goType, want := range map[string]string{
		"string": `"string"`, "int64": `"integer"`, "float64": `"number"`, "bool": `"boolean"`,
		"[]string": `"string"`, "[]int64": `"integer"`, "[]float64": `"number"`, "[]bool": `"boolean"`,
	} {
		if got := GoAltKind(goType); got != want {
			t.Errorf("goAltKind(%q) = %s, want %s", goType, got, want)
		}
	}
}
