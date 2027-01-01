package gocommon

import (
	"strings"

	"github.com/bcdxn/opencli/gen/internal/naming"
)

// CmdEntry holds the pre-computed template data for a single leaf command.
type CmdEntry struct {
	MethodName    string
	ArgsTypeName  string
	FlagsTypeName string
	Args          []fieldEntry
	Flags         []fieldEntry
}

// fieldEntry holds the pre-computed template data for a single arg/flag struct field.
type fieldEntry struct {
	FieldName string
	GoType    string
	TypeName  string // generated type name when Choices is non-empty
	Choices   []ChoiceEntry
	// IsVariadic marks a repeatable flag; its field is a slice of TypeName.
	IsVariadic bool
}

// ChoiceEntry holds a single enumerated choice for a generated string type.
type ChoiceEntry struct {
	ConstName string // e.g. "PetstorePetAddStatusAvailable"
	Value     string // e.g. "available"
}

// SubCmdImport holds data needed to call a child command constructor (same package, no import).
type SubCmdImport struct {
	FuncName string // NewCmdPet, NewCmdPetAdd, ...
	Segment  string // original segment name, for getSpec*Cmd
	Summary  string // for getSpec*Cmd
}

// CommandFuncName returns the NewCmd* function name for the given segment path.
// [] -> "NewCmdRoot", ["pet"] -> "NewCmdPet", ["pet","add"] -> "NewCmdPetAdd"
func CommandFuncName(segments []string) string {
	if len(segments) == 0 {
		return "NewCmdRoot"
	}
	parts := make([]string, len(segments))
	for i, s := range segments {
		parts[i] = naming.ToPascalCase(s)
	}
	return "NewCmd" + strings.Join(parts, "")
}

// GetSpecFuncName returns the getSpec*Cmd function name for the given segment path.
// [] -> "getSpecRootCmd", ["pet","add"] -> "getSpecPetAddCmd"
func GetSpecFuncName(segments []string) string {
	if len(segments) == 0 {
		return "getSpecRootCmd"
	}
	parts := make([]string, len(segments))
	for i, s := range segments {
		parts[i] = naming.ToPascalCase(s)
	}
	return "getSpec" + strings.Join(parts, "") + "Cmd"
}

// CommandOutPath returns the output file path (under gencli/) for the given segment path.
// [] -> "gencli/root.go", ["pet"] -> "gencli/pet.go", ["pet","add"] -> "gencli/pet_add.go"
func CommandOutPath(segments []string) string {
	if len(segments) == 0 {
		return "gencli/cmd_root.gen.go"
	}
	parts := make([]string, len(segments))
	for i, s := range segments {
		parts[i] = naming.ToGoPackageName(s)
	}
	return "gencli/cmd_" + strings.Join(parts, "_") + ".gen.go"
}
