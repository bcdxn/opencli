package gocommon

import (
	"github.com/bcdxn/opencli/gen/internal/cli/codegen"
	"github.com/bcdxn/opencli/gen/internal/naming"
	"github.com/bcdxn/opencli/spec"
)

// ProgramData is the part of the support-file template data the two Go generators share.
type ProgramData struct {
	codegen.ProgramData
	LeafCommands []CmdEntry
	// HasRequiredFlags is true if any flag is required with no default, in which case errors.gen.go
	// includes the helper that reports every missing required flag at once.
	HasRequiredFlags bool
	// HasValueHelpers is true if any positional argument is an integer, number or boolean, or such a
	// flag has choices: the helpers in gencli/values.gen.go parse and check them.
	HasValueHelpers bool
}

// AddArgs records what the arguments of one command require of the support files.
func (p *ProgramData) AddArgs(args []GoArgEntry) {
	for _, arg := range args {
		p.HasValueHelpers = p.HasValueHelpers || arg.ParseFn != ""
	}
}

// AddFlag records what one flag requires of the support files.
func (p *ProgramData) AddFlag(flag FlagEntry) {
	p.AddAltSources(flag.AltSources)
	p.HasRequiredFlags = p.HasRequiredFlags || flag.MustBeGiven
	p.HasValueHelpers = p.HasValueHelpers || len(flag.ChoiceLits) > 0
}

// FlagEntry is how a flag is bound in a Go command, whichever the framework. Each generator embeds
// it and adds how its framework declares and reads the flag.
type FlagEntry struct {
	FieldName  string
	FlagName   string
	GoType     string // the base type, even when the flag has a generated enum type
	Default    string // Go literal of the default value
	Summary    string
	TypeName   string // non-empty when the struct field uses a generated type (needs cast)
	IsVariadic bool   // repeatable flag; with TypeName the field is a slice of that type
	// MinItems / MaxItems bound the values of a variadic flag when it has any (0: no bound).
	MinItems int
	MaxItems int
	// ChoiceLits are the Go literals an integer, number or boolean flag must be one of; empty otherwise.
	ChoiceLits []string
	// Choices are the members of the generated enum type; only set for global flags, since those of a
	// command's own flags come from its CmdEntry.
	Choices    []ChoiceEntry
	AltSources []spec.AlternativeSource
	// IsCount is true for `count` flags.
	IsCount bool
	// MustBeGiven is true for a required flag with no default: the command line (or, when it has
	// alternative sources, one of them) has to supply a value.
	MustBeGiven bool
}

// Base returns the framework-independent binding, for helpers that work on either framework's entries.
func (f FlagEntry) Base() FlagEntry { return f }

// AnyMustBeGiven reports whether any flag in the lists is required with no default.
func AnyMustBeGiven[E interface{ Base() FlagEntry }](lists ...[]E) bool {
	for _, flags := range lists {
		for _, f := range flags {
			if f.Base().MustBeGiven {
				return true
			}
		}
	}
	return false
}

// NewFlagEntry builds the binding of a flag, all but its Default, which each framework renders its
// own way. typeName is the flag's generated enum type, if it has one (see GoFlagEnum).
func NewFlagEntry(flag spec.FlagItem, typeName string) FlagEntry {
	return FlagEntry{
		FieldName:   naming.ToPascalCase(flag.Name),
		FlagName:    flag.Name,
		GoType:      ToGoType(flag.Type, flag.Variadic),
		Summary:     flag.Summary,
		TypeName:    typeName,
		IsVariadic:  flag.Variadic,
		MinItems:    FlagBound(flag, flag.MinItems),
		MaxItems:    FlagBound(flag, flag.MaxItems),
		ChoiceLits:  GoFlagChoiceLits(flag),
		AltSources:  flag.AltSources,
		IsCount:     flag.IsCount(),
		MustBeGiven: flag.Required && flag.Default == nil,
	}
}

// CommandData is the part of the command-file template data the two Go generators share: everything
// but the flags.
type CommandData struct {
	codegen.CommandFileCoreTmplData
	PackageName  string // always "gencli"
	ChildImports []SubCmdImport
	GoArgs       []GoArgEntry
	// HasPassthroughArg / HasPositionalArg describe the command's arguments so the generated
	// code only declares the variables it uses.
	HasPassthroughArg bool
	HasPositionalArg  bool
	// MaxPositional is how many positional values the command accepts; with HasVariadicPositional
	// any number is accepted. Values beyond that are rejected as unknown arguments.
	MaxPositional         int
	HasVariadicPositional bool
	// HasVariadicBounds is true when a minItems/maxItems check is generated (it needs strconv).
	HasVariadicBounds bool
	// HasRequiredPositionalArg is true when at least one positional argument is required.
	HasRequiredPositionalArg bool
}

// NewCommandData builds the command data of cmd, found at the path segments.
func NewCommandData(cmd *spec.CommandItem, segments []string, program codegen.ProgramData) CommandData {
	data := CommandData{
		CommandFileCoreTmplData: codegen.BuildCommandFileCore(cmd, segments, program),
		PackageName:             "gencli",
		ChildImports:            buildChildImports(cmd.Commands, segments),
	}
	data.FuncName = CommandFuncName(segments)
	data.SpecFuncName = GetSpecFuncName(segments)
	data.OutPath = CommandOutPath(segments)
	for _, flag := range cmd.Flags {
		data.SpecFlags = append(data.SpecFlags, codegen.NewSpecFlagEntry(flag))
	}

	positions := PositionalArgIndexes(cmd.Args)
	for i, arg := range cmd.Args {
		data.SpecArgs = append(data.SpecArgs, codegen.SpecArgEntry{Name: arg.Name, Summary: arg.Summary, Default: codegen.SpecArgDefault(arg)})
		data.GoArgs = append(data.GoArgs, NewGoArgEntry(arg, positions[i], data.MethodName))
		if arg.Passthrough {
			data.HasPassthroughArg = true
			continue
		}
		data.HasPositionalArg = true
		data.MaxPositional++
		data.HasVariadicPositional = data.HasVariadicPositional || arg.Variadic
		data.HasRequiredPositionalArg = data.HasRequiredPositionalArg || arg.Required
	}
	data.HasVariadicBounds = HasVariadicBounds(data.GoArgs)
	return data
}

// NewCmdEntry builds the Args and Flags types of a leaf command.
func NewCmdEntry(cmd *spec.CommandItem, methodName string) CmdEntry {
	entry := CmdEntry{
		MethodName:    methodName,
		ArgsTypeName:  methodName + "Args",
		FlagsTypeName: methodName + "Flags",
	}
	for _, arg := range cmd.Args {
		entry.Args = append(entry.Args, NewGoArgField(arg, methodName))
	}
	for _, flag := range cmd.Flags {
		entry.Flags = append(entry.Flags, NewGoFlagField(flag, methodName))
	}
	return entry
}

// buildChildImports returns same-package call stubs for each direct child command.
func buildChildImports(cmds []*spec.CommandItem, parentSegments []string) []SubCmdImport {
	var imports []SubCmdImport
	for _, cmd := range cmds {
		imports = append(imports, SubCmdImport{
			FuncName: CommandFuncName(codegen.AppendSegment(parentSegments, cmd.Segment)),
			Segment:  cmd.Segment,
			Summary:  cmd.Summary,
		})
	}
	return imports
}
