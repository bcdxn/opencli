package gocommon

import (
	"reflect"
	"testing"

	"github.com/bcdxn/opencli/gen/internal/cli/codegen"
	"github.com/bcdxn/opencli/spec"
)

func TestNewFlagEntry(t *testing.T) {
	sources := []spec.AlternativeSource{{Type: "$ENV", Property: "IDS"}}
	got := NewFlagEntry(spec.FlagItem{
		Name: "pet-id", Summary: "ids", Type: "integer", Variadic: true, Required: true,
		MinItems: 2, MaxItems: 5, Choices: []spec.Choice{{Value: 7}}, AltSources: sources,
	}, "")
	want := FlagEntry{
		FieldName: "PetId", FlagName: "pet-id", GoType: "[]int64", Summary: "ids", IsVariadic: true,
		MinItems: 2, MaxItems: 5, ChoiceLits: []string{"7"}, AltSources: sources, MustBeGiven: true,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
}

func TestNewFlagEntry_MustBeGiven(t *testing.T) {
	if !NewFlagEntry(spec.FlagItem{Required: true}, "").MustBeGiven {
		t.Error("a required flag without a default must be given")
	}
	// false is a default like any other: it satisfies the requirement.
	if NewFlagEntry(spec.FlagItem{Required: true, Default: false}, "").MustBeGiven {
		t.Error("a required flag with a default need not be given")
	}
	if NewFlagEntry(spec.FlagItem{}, "").MustBeGiven {
		t.Error("an optional flag need not be given")
	}
}

func TestNewFlagEntry_Count(t *testing.T) {
	got := NewFlagEntry(spec.FlagItem{Name: "verbose", Type: spec.TypeCount}, "")
	if !got.IsCount || got.GoType != "int" {
		t.Errorf("got IsCount=%v GoType=%q, want true and int", got.IsCount, got.GoType)
	}
}

func TestAnyMustBeGiven(t *testing.T) {
	optional, required := []FlagEntry{{}}, []FlagEntry{{}, {MustBeGiven: true}}
	if AnyMustBeGiven[FlagEntry]() || AnyMustBeGiven(optional, nil) {
		t.Error("expected false without a required flag")
	}
	if !AnyMustBeGiven(optional, required) {
		t.Error("expected true when a later list has a required flag")
	}
}

func TestProgramDataAddFlag(t *testing.T) {
	var program ProgramData
	program.AddFlag(FlagEntry{})
	if !reflect.DeepEqual(program, ProgramData{}) {
		t.Errorf("a plain flag requires nothing, got %+v", program)
	}

	program.AddFlag(FlagEntry{MustBeGiven: true})
	program.AddFlag(FlagEntry{ChoiceLits: []string{"1"}})
	program.AddFlag(FlagEntry{AltSources: []spec.AlternativeSource{{Type: "$FILE", Property: "$.x"}}})
	// A later plain flag must not undo what earlier ones require.
	program.AddFlag(FlagEntry{})

	if !program.HasRequiredFlags || !program.HasValueHelpers || !program.HasAltSources || !program.HasFileAltSource {
		t.Errorf("expected every requirement to be recorded, got %+v", program)
	}
}

func TestProgramDataAddArgs(t *testing.T) {
	var program ProgramData
	program.AddArgs([]GoArgEntry{{}})
	if program.HasValueHelpers {
		t.Error("a string argument needs no value helpers")
	}
	program.AddArgs([]GoArgEntry{{ParseFn: "parseIntegerArg"}})
	program.AddArgs([]GoArgEntry{{}})
	if !program.HasValueHelpers {
		t.Error("a typed argument needs value helpers")
	}
}

func TestNewCommandData(t *testing.T) {
	cmd := &spec.CommandItem{
		Segment: "add",
		Summary: "adds",
		Args: []spec.ArgumentItem{
			{Name: "name", Required: true},
			{Name: "photo-urls", Variadic: true, MaxItems: 3},
			{Name: "rest", Passthrough: true, Required: true},
		},
		Flags: []spec.FlagItem{{Name: "force", Type: "boolean"}},
	}
	program := codegen.ProgramData{ModuleVersion: "v1", Binary: "petstore", BinaryPascal: "Petstore"}
	got := NewCommandData(cmd, []string{"petstore", "pet", "add"}, program)

	for field, values := range map[string][2]string{
		"PackageName":  {got.PackageName, "gencli"},
		"FuncName":     {got.FuncName, "NewCmdPetstorePetAdd"},
		"SpecFuncName": {got.SpecFuncName, "getSpecPetstorePetAddCmd"},
		"OutPath":      {got.OutPath, "gencli/cmd_petstore_pet_add.gen.go"},
		"CommandLine":  {got.CommandLine, "petstore pet add"},
		"MethodName":   {got.MethodName, "PetstorePetAdd"},
		"Binary":       {got.Binary, "petstore"},
	} {
		if values[0] != values[1] {
			t.Errorf("%s = %q, want %q", field, values[0], values[1])
		}
	}

	// The passthrough argument is not positional: it counts towards neither the maximum nor the
	// required positional arguments.
	if got.MaxPositional != 2 || !got.HasPositionalArg || !got.HasPassthroughArg ||
		!got.HasVariadicPositional || !got.HasRequiredPositionalArg || !got.HasVariadicBounds {
		t.Errorf("unexpected argument shape: %+v", got)
	}
	if len(got.GoArgs) != 3 || got.GoArgs[1].Position != 1 || got.GoArgs[2].Position != -1 {
		t.Errorf("unexpected argument bindings: %+v", got.GoArgs)
	}
	if len(got.SpecArgs) != 3 || len(got.SpecFlags) != 1 || got.SpecFlags[0].Name != "force" {
		t.Errorf("unexpected help data: args %+v flags %+v", got.SpecArgs, got.SpecFlags)
	}
	if got.IsGroup || got.IsRoot || len(got.ChildImports) != 0 {
		t.Errorf("expected a leaf command, got %+v", got)
	}
}

func TestNewCommandData_PassthroughOnly(t *testing.T) {
	cmd := &spec.CommandItem{Args: []spec.ArgumentItem{{Name: "rest", Passthrough: true, Required: true, Variadic: true}}}
	got := NewCommandData(cmd, []string{"run"}, codegen.ProgramData{})
	if got.HasPositionalArg || got.HasVariadicPositional || got.HasRequiredPositionalArg || got.MaxPositional != 0 {
		t.Errorf("a passthrough argument is not positional, got %+v", got)
	}
}

func TestNewCommandData_Group(t *testing.T) {
	cmd := &spec.CommandItem{Commands: []*spec.CommandItem{
		{Segment: "add", Summary: "adds"},
		{Segment: "find-by-status", Summary: "finds"},
	}}
	got := NewCommandData(cmd, []string{"petstore"}, codegen.ProgramData{})

	want := []SubCmdImport{
		{FuncName: "NewCmdPetstoreAdd", Segment: "add", Summary: "adds"},
		{FuncName: "NewCmdPetstoreFindByStatus", Segment: "find-by-status", Summary: "finds"},
	}
	if !got.IsGroup || !got.IsRoot || !reflect.DeepEqual(got.ChildImports, want) {
		t.Errorf("got IsGroup=%v IsRoot=%v children %+v", got.IsGroup, got.IsRoot, got.ChildImports)
	}
}

func TestNewCmdEntry(t *testing.T) {
	got := NewCmdEntry(&spec.CommandItem{
		Args:  []spec.ArgumentItem{{Name: "pet-id", Type: "integer"}},
		Flags: []spec.FlagItem{{Name: "status", Type: "string", Choices: []spec.Choice{{Value: "sold"}}}},
	}, "PetGet")

	if got.MethodName != "PetGet" || got.ArgsTypeName != "PetGetArgs" || got.FlagsTypeName != "PetGetFlags" {
		t.Errorf("unexpected names: %+v", got)
	}
	if len(got.Args) != 1 || got.Args[0].FieldName != "PetId" || got.Args[0].GoType != "int64" {
		t.Errorf("unexpected args: %+v", got.Args)
	}
	if len(got.Flags) != 1 || got.Flags[0].FieldName != "Status" || got.Flags[0].GoType != "PetGetStatus" {
		t.Errorf("unexpected flags: %+v", got.Flags)
	}
}
