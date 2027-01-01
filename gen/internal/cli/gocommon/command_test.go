package gocommon

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"text/template"

	"github.com/bcdxn/opencli/spec"
)

func TestHasVariadicBounds(t *testing.T) {
	tests := []struct {
		name string
		args []GoArgEntry
		want bool
	}{
		{"no_args", nil, false},
		{"unbounded", []GoArgEntry{{IsVariadic: true}}, false},
		// A variadic argument that is given always has one value, so a minimum of 1 needs no check.
		{"min_of_one", []GoArgEntry{{IsVariadic: true, MinItems: 1}}, false},
		{"min_above_one", []GoArgEntry{{IsVariadic: true, MinItems: 2}}, true},
		{"max", []GoArgEntry{{}, {IsVariadic: true, MaxItems: 1}}, true},
		{"bounds_on_a_scalar", []GoArgEntry{{MinItems: 2, MaxItems: 3}}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := HasVariadicBounds(tt.args); got != tt.want {
				t.Errorf("HasVariadicBounds(%+v) = %v, want %v", tt.args, got, tt.want)
			}
		})
	}
}

func TestFlagBound(t *testing.T) {
	if got := FlagBound(spec.FlagItem{Variadic: true}, 3); got != 3 {
		t.Errorf("variadic flag: got %d, want 3", got)
	}
	if got := FlagBound(spec.FlagItem{}, 3); got != 0 {
		t.Errorf("scalar flag: got %d, want 0", got)
	}
}

// commonFuncs stands in for the functions a framework registers before parsing the shared partials.
func commonFuncs() template.FuncMap {
	return template.FuncMap{
		"flagChecks":       GoFlagChecks,
		"flagGiven":        func(name string) string { return fmt.Sprintf("given(%q)", name) },
		"altSources":       FormatAltSources,
		"altKind":          GoAltKind,
		"isSliceType":      func(goType string) bool { return strings.HasPrefix(goType, "[]") },
		"requiredFlagHint": RequiredFlagHint,
		"anyMustBeGiven":   AnyMustBeGiven[FlagEntry],
		"resolveFlagValue": func(f FlagEntry) string { return "value" + f.FieldName },
	}
}

func renderPartial(t *testing.T, name string, data any) string {
	t.Helper()
	tmpl, err := ParseGoCommonTemplates(template.New("test").Funcs(commonFuncs()))
	if err != nil {
		t.Fatalf("parsing the shared templates: %v", err)
	}
	var out bytes.Buffer
	if err := tmpl.ExecuteTemplate(&out, name, data); err != nil {
		t.Fatalf("executing %s: %v", name, err)
	}
	return out.String()
}

func TestParseGoCommonTemplates(t *testing.T) {
	tmpl, err := ParseGoCommonTemplates(template.New("test").Funcs(commonFuncs()))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"goArgBinding", "goFlagValueChecks", "goMissingFlags", "goAltSourceChecks", "goCmdFlagsBinding"} {
		if tmpl.Lookup(name) == nil {
			t.Errorf("partial %q is not defined", name)
		}
	}
}

// A framework that forgets to register its functions must fail at generation time.
func TestParseGoCommonTemplates_MissingFuncs(t *testing.T) {
	if _, err := ParseGoCommonTemplates(template.New("test")); err == nil {
		t.Error("expected an error when the framework's functions are not registered")
	}
}

// The flags binding is driven by GoFlagChecks: it checks the alternative sources before resolving
// the values, and checks the resolved values in cmdFlags afterwards.
func TestGoFlagChecks_InFlagsBinding(t *testing.T) {
	data := struct {
		GoFlags                     []FlagEntry
		FlagsTypeName, SpecFuncName string
	}{
		GoFlags: []FlagEntry{{
			FieldName: "Level", FlagName: "level", GoType: "int64", ChoiceLits: []string{"1", "2"},
			AltSources: []spec.AlternativeSource{{Type: "$ENV", Property: "LEVEL"}},
		}},
		FlagsTypeName: "RunFlags",
		SpecFuncName:  "getSpecRunCmd",
	}
	got := renderPartial(t, "goCmdFlagsBinding", data)

	last := -1
	for _, want := range []string{
		`checkAltSource(given("level"), "level", "integer", false, []AltSource{{Type: "$ENV", Property: "LEVEL"}})`,
		`cmdFlags := RunFlags{`,
		`Level: valueLevel,`,
		`!argIn(cmdFlags.Level, 1, 2)`,
		`a.UsageFunc(getSpecRunCmd())`,
	} {
		i := strings.LastIndex(got, want)
		if i < 0 {
			t.Fatalf("missing %q in:\n%s", want, got)
		}
		if i < last {
			t.Errorf("%q is out of order in:\n%s", want, got)
		}
		last = i
	}
}

func TestMissingFlagsPartial(t *testing.T) {
	data := struct {
		GoFlags, GlobalFlags []FlagEntry
		SpecFuncName         string
	}{
		GoFlags:     []FlagEntry{{FlagName: "name", MustBeGiven: true}, {FlagName: "optional"}},
		GlobalFlags: []FlagEntry{{FlagName: "token", MustBeGiven: true, AltSources: []spec.AlternativeSource{{Type: "$ENV", Property: "TOKEN"}}}},
	}
	got := renderPartial(t, "goMissingFlags", data)

	for _, want := range []string{
		`if !given("name") {`,
		`missingFlag{Name: "name", Hint: ""}`,
		`if !given("token") && !altSourceGiven([]AltSource{{Type: "$ENV", Property: "TOKEN"}}) {`,
		`missingFlag{Name: "token", Hint: "or set $TOKEN"}`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	if strings.Contains(got, `"optional"`) {
		t.Errorf("an optional flag must not be reported as missing:\n%s", got)
	}

	data.GoFlags, data.GlobalFlags = []FlagEntry{{FlagName: "optional"}}, nil
	if got := renderPartial(t, "goMissingFlags", data); strings.TrimSpace(got) != "" {
		t.Errorf("expected no check without required flags, got:\n%s", got)
	}
}
