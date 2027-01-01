package codegen

import (
	"testing"

	"github.com/bcdxn/opencli/spec"
)

func TestSpecArgDefault(t *testing.T) {
	if SpecArgDefault(spec.ArgumentItem{Name: "a"}) != nil {
		t.Error("no default must be nil")
	}
	if SpecArgDefault(spec.ArgumentItem{Name: "a", Required: true, Default: "x"}) != nil {
		t.Error("a default that does not apply must be nil")
	}
	if got := SpecArgDefault(spec.ArgumentItem{Name: "a", Default: false}); got != false || !HasDefault(got) {
		t.Errorf("a default of false must be kept, got %#v", got)
	}
}
