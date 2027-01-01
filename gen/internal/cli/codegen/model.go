// Package codegen holds the parts of CLI generation that do not depend on the target language: the
// generator options, the data of a command, its flags and arguments, and exit codes.
package codegen

import (
	"strings"

	"github.com/bcdxn/opencli/gen/internal/naming"
	"github.com/bcdxn/opencli/spec"
)

// Options are the options every framework generator receives.
type Options struct {
	ModuleVersion string
	// Strict makes generated yargs CLIs reject input yargs would otherwise accept silently.
	Strict bool
}

// SpecArgEntry holds the minimal spec data for an argument (used in getSpec*Cmd()).
type SpecArgEntry struct {
	Name    string
	Summary string
	// Default is the argument's default value, or nil when it has none that applies. Each framework's
	// template renders it as it needs: a Go literal for the embedded spec of cobra and urfave/cli,
	// or help text for yargs.
	Default any
}

// SpecFlagEntry holds the minimal spec data for a flag (used in getSpec*Cmd()).
type SpecFlagEntry struct {
	Name     string
	Summary  string
	Aliases  []string
	Type     string
	Variadic bool
	// Default is the flag's default value, or nil when it has none. Each framework's template renders
	// it as it needs: a Go literal for the embedded spec of cobra and urfave/cli, or help text for yargs.
	Default any
	// Required and AltSources are what help reports about where the flag's value must or can come from.
	Required   bool
	AltSources []spec.AlternativeSource
}

// CommandFileCoreTmplData is the shared template data used across framework command files.
// Framework-specific command data structs should embed this and only add unique fields.
type CommandFileCoreTmplData struct {
	ModuleVersion            string
	Binary                   string
	BinaryPascal             string
	FuncName                 string
	SpecFuncName             string
	OutPath                  string
	Segment                  string
	IsRoot                   bool
	IsGroup                  bool
	IsHidden                 bool
	MethodName               string
	ArgsTypeName             string
	FlagsTypeName            string
	Summary                  string
	Description              string
	Aliases                  []string
	CommandLine              string
	VisibleChildren          bool
	VisibleArgs              bool
	VisibleFlags             bool
	SpecArgs                 []SpecArgEntry
	SpecFlags                []SpecFlagEntry
	CommandModifiers         []string
	ArgsModifiers            []string
	FlagsModifiers           []string
	PassthroughArgsModifiers []string
}

func AppendSegment(parentSegments []string, segment string) []string {
	segments := make([]string, len(parentSegments)+1)
	copy(segments, parentSegments)
	segments[len(parentSegments)] = segment
	return segments
}

// BuildCommandFileCore fills in the command data that comes straight from the spec; segments is the
// path from the root to cmd. Each generator adds what depends on its language: the function and file
// names and the spec entries of the arguments and flags.
func BuildCommandFileCore(cmd *spec.CommandItem, segments []string, program ProgramData) CommandFileCoreTmplData {
	methodName := naming.BuildMethodName(segments)

	return CommandFileCoreTmplData{
		ModuleVersion:            program.ModuleVersion,
		Binary:                   program.Binary,
		BinaryPascal:             program.BinaryPascal,
		Segment:                  cmd.Segment,
		IsRoot:                   len(segments) == 1,
		IsGroup:                  cmd.Kind == spec.CommandKindGroup || len(cmd.Commands) > 0,
		IsHidden:                 cmd.Hidden,
		CommandLine:              strings.Join(segments, " "),
		MethodName:               methodName,
		ArgsTypeName:             methodName + "Args",
		FlagsTypeName:            methodName + "Flags",
		Summary:                  cmd.Summary,
		Description:              strings.TrimRight(cmd.Description, "\n"),
		Aliases:                  cmd.Aliases,
		VisibleChildren:          cmd.VisibleChildren,
		VisibleArgs:              cmd.VisibleArgs,
		VisibleFlags:             cmd.VisibleFlags,
		CommandModifiers:         cmd.CommandModifiers,
		ArgsModifiers:            cmd.ArgsModifiers,
		FlagsModifiers:           cmd.FlagsModifiers,
		PassthroughArgsModifiers: cmd.PassthroughArgsModifiers,
	}
}
