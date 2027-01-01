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

func BuildCommandFileCore(
	cmdSegment string,
	summary string,
	description string,
	aliases []string,
	hidden bool,
	visibleChildren bool,
	visibleArgs bool,
	visibleFlags bool,
	commandModifiers []string,
	argsModifiers []string,
	flagsModifiers []string,
	passthroughModifiers []string,
	segments []string,
	binary string,
	binaryPascal string,
	moduleVersion string,
	isRoot bool,
	isGroup bool,
) CommandFileCoreTmplData {
	methodName := naming.BuildMethodName(segments)

	return CommandFileCoreTmplData{
		ModuleVersion:            moduleVersion,
		Binary:                   binary,
		BinaryPascal:             binaryPascal,
		Segment:                  cmdSegment,
		IsRoot:                   isRoot,
		IsGroup:                  isGroup,
		IsHidden:                 hidden,
		MethodName:               methodName,
		ArgsTypeName:             methodName + "Args",
		FlagsTypeName:            methodName + "Flags",
		Summary:                  summary,
		Description:              strings.TrimRight(description, "\n"),
		Aliases:                  aliases,
		VisibleChildren:          visibleChildren,
		VisibleArgs:              visibleArgs,
		VisibleFlags:             visibleFlags,
		CommandModifiers:         commandModifiers,
		ArgsModifiers:            argsModifiers,
		FlagsModifiers:           flagsModifiers,
		PassthroughArgsModifiers: passthroughModifiers,
	}
}
