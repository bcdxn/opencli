package clitest_test

import (
	"strings"
	"testing"

	"github.com/bcdxn/opencli/gen"
	"github.com/bcdxn/opencli/gen/internal/testutil"
	"github.com/bcdxn/opencli/spec"
)

// flagBoundsDoc declares a global variadic flag with a maximum and command flags with a minimum, a
// maximum and both, plus a variadic flag without bounds and a scalar flag.
func flagBoundsDoc() *spec.Document {
	return &spec.Document{
		OpenCLIVersion: spec.SchemaVersion,
		Info:           spec.Info{Title: "Bounds CLI", Binary: "bounds"},
		Global: &spec.Global{
			Flags: []spec.FlagItem{
				{Name: "region", Type: "string", Variadic: true, MaxItems: 2},
			},
		},
		Commands: &spec.CommandItem{
			Segment: "tag",
			Summary: "Tag things",
			Flags: []spec.FlagItem{
				{Name: "both", Type: "string", Variadic: true, MinItems: 2, MaxItems: 3},
				{Name: "atleast", Type: "integer", Variadic: true, MinItems: 2},
				{Name: "atmost", Type: "string", Variadic: true, MaxItems: 1},
				{Name: "one", Type: "string", Variadic: true, MinItems: 1},
				{Name: "free", Type: "string", Variadic: true},
				{Name: "name", Type: "string"},
			},
		},
	}
}

func TestCLI_GoEnforcesFlagBounds(t *testing.T) {
	for _, fw := range []gen.CLIFramework{gen.CobraFramework, gen.UrfaveCliFramework} {
		t.Run(string(fw), func(t *testing.T) {
			files, err := gen.CLI(flagBoundsDoc(), gen.GenCLIWithFramework(fw))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			tag := string(files["gencli/cmd_tag.gen.go"])

			// checks read the resolved values, so a default or alternative source is bounded too
			testutil.RequireContains(t, "tag", tag,
				"if n := len(cmdFlags.Both); n > 0 && n < 2 {",
				`"flag --both needs at least 2 value(s), got "+strconv.Itoa(n)`,
				"if n := len(cmdFlags.Both); n > 3 {",
				`"flag --both accepts at most 3 value(s), got "+strconv.Itoa(n)`,
				"if n := len(cmdFlags.Atleast); n > 0 && n < 2 {",
				"if n := len(cmdFlags.Atmost); n > 1 {",
				"if n := len(globalFlags.Region); n > 2 {",
				"a.UsageFunc(getSpecTagCmd())",
			)
			testutil.RequireNotContains(t, "tag", tag,
				"flag --atmost needs",    // no minimum
				"flag --atleast accepts", // no maximum
				"flag --one needs",       // a minimum of 1 never fails
				"cmdFlags.Free); n",      // unbounded
				"cmdFlags.Name); n",      // not variadic
			)

			// the checks run before the action is called
			testutil.RequireContains(t, "action", tag, "a.Tag(")
			if strings.Index(tag, "accepts at most 3") > strings.Index(tag, "a.Tag(") {
				t.Error("the bounds checks must run before the action")
			}
			testutil.RequireContains(t, "imports", tag, `"strconv"`)
		})
	}
}

func TestCLI_GoFlagBoundsAreAbsentWhenUnbounded(t *testing.T) {
	doc := flagBoundsDoc()
	doc.Global = nil
	doc.Commands.Flags = []spec.FlagItem{
		{Name: "free", Type: "string", Variadic: true},
		{Name: "one", Type: "string", Variadic: true, MinItems: 1},
		{Name: "scalar", Type: "string", MinItems: 3}, // not variadic: ignored
	}
	for _, fw := range []gen.CLIFramework{gen.CobraFramework, gen.UrfaveCliFramework} {
		files, err := gen.CLI(doc, gen.GenCLIWithFramework(fw))
		if err != nil {
			t.Fatalf("%s: %v", fw, err)
		}
		testutil.RequireNotContains(t, string(fw), string(files["gencli/cmd_tag.gen.go"]), "value(s)")
	}
}

func TestCLI_YargsEnforcesFlagBounds(t *testing.T) {
	files, err := gen.CLI(flagBoundsDoc(), gen.GenCLIWithFramework(gen.YargsFramework))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	tag := testutil.Squash(string(files["gencli/cmd-tag.gen.ts"]))

	testutil.RequireContains(t, "tag", tag,
		testutil.Squash("const _n = (cmdFlags.both ?? []).length;"),
		testutil.Squash("if (_n > 0 && _n < 2) {"),
		"flag --both needs at least 2 value(s), got ${_n}",
		testutil.Squash("if (_n > 3) {"),
		"flag --both accepts at most 3 value(s), got ${_n}",
		"flag --atleast needs at least 2 value(s)",
		"flag --atmost accepts at most 1 value(s)",
		// a global flag is checked on its resolved value, which is then what the action reads
		testutil.Squash("const _n = (_gFlags.region ?? []).length;"),
		"flag --region accepts at most 2 value(s), got ${_n}",
		"setGlobalFlags(_gFlags);",
	)
	testutil.RequireNotContains(t, "tag", tag,
		"flag --atmost needs", "flag --atleast accepts", "flag --one ", "cmdFlags.free ?? []", "cmdFlags.name ?? []",
	)
	if strings.Index(tag, "accepts at most 3") > strings.Index(tag, "return actions.Tag(") {
		t.Error("the bounds checks must run before the action")
	}
}
