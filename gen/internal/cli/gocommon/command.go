// Package gocommon holds what the two Go generators, cobra and urfavecli, have in common.
package gocommon

import (
	"embed"
	"fmt"
	"text/template"

	"github.com/bcdxn/opencli/gen/internal/naming"
	"github.com/bcdxn/opencli/spec"
)

// This file holds what the two Go generators (cobra and urfave/cli) have in common: the way a command's
// arguments and flags are turned into Go, and the template partials that bind them. What each framework
// does differently (how a flag is declared and read, how the command line is split) stays in its own
// generator.

//go:embed templates
var goCommonTemplateFiles embed.FS

// ParseGoCommonTemplates adds the shared template partials (see templates) to a Go
// framework's command template. The framework's functions must already be registered on t, because the
// partials use them (e.g. flagGiven, which spells how that framework asks whether a flag was given).
func ParseGoCommonTemplates(t *template.Template) (*template.Template, error) {
	content, err := goCommonTemplateFiles.ReadFile("templates/command.tmpl")
	if err != nil {
		return nil, fmt.Errorf("reading the shared command templates: %w", err)
	}
	return t.Parse(string(content))
}

// GoArgEntry describes how to bind a positional argument in a Go command. Positional arguments are
// parsed from the same text in both frameworks, so one entry serves both.
type GoArgEntry struct {
	Name       string // the argument's name in the spec, used in error messages
	FieldName  string
	Position   int // index among the positional arguments (passthrough arguments are not positional)
	IsRequired bool
	TypeName   string // non-empty when the struct field uses a generated enum type (needs cast)
	IsVariadic bool   // collects every remaining positional value
	// MinItems / MaxItems bound how many values a variadic argument receives when it is given; zero
	// means no bound. They are only set for variadic arguments.
	MinItems int
	MaxItems int
	// IsPassthrough marks an argument collected from everything after the `--` terminator.
	IsPassthrough bool
	// DefaultLit is the Go literal of the argument's default, used when it is not given on the command
	// line; empty when there is none. It has the argument's own type.
	DefaultLit string
	// ParseFn is the generated function that parses a typed (integer, number or boolean) argument from
	// its text, and Expected the hint appended to the error for a bad value; both are empty for a
	// string argument. ChoiceLits are the Go literals the parsed value must be one of (when it has choices).
	ParseFn    string
	Expected   string
	ChoiceLits []string
}

// NewGoArgEntry builds the binding of one positional argument; position is its index among the
// positional arguments and methodName prefixes the name of its generated enum type.
func NewGoArgEntry(arg spec.ArgumentItem, position int, methodName string) GoArgEntry {
	entry := GoArgEntry{
		Name:          arg.Name,
		FieldName:     naming.ToPascalCase(arg.Name),
		Position:      position,
		IsRequired:    arg.Required,
		IsVariadic:    arg.Variadic && !arg.Passthrough,
		IsPassthrough: arg.Passthrough,
		DefaultLit:    goArgDefaultLit(arg),
		ChoiceLits:    goArgChoiceLits(arg),
	}
	if goArgIsEnum(arg) {
		entry.TypeName = methodName + naming.ToPascalCase(arg.Name)
	}
	if entry.IsVariadic {
		entry.MinItems, entry.MaxItems = arg.MinItems, arg.MaxItems
	}
	entry.ParseFn, entry.Expected = goArgParse(arg)
	return entry
}

// NewGoArgField builds the field of an argument in the generated Args struct, with its enum when it is
// a string with choices.
func NewGoArgField(arg spec.ArgumentItem, methodName string) fieldEntry {
	fe := fieldEntry{
		FieldName: naming.ToPascalCase(arg.Name),
		GoType:    goArgGoType(arg),
	}
	if goArgIsEnum(arg) {
		fe.TypeName = methodName + naming.ToPascalCase(arg.Name)
		fe.GoType = goArgFieldType(arg, fe.TypeName)
		fe.Choices = goChoiceEntries(arg.Choices, fe.TypeName)
	}
	return fe
}

// GoFlagEnum returns the name of the generated enum type of a flag and its members, or no name when
// the flag has none: only a string flag with choices gets an enum (the choices of an integer, number or
// boolean flag are checked as values, see GoFlagChoiceLits). prefix is the command's method name, or the
// binary's name for a global flag.
func GoFlagEnum(flag spec.FlagItem, prefix string) (typeName string, choices []ChoiceEntry) {
	if len(flag.Choices) == 0 || (flag.Type != "string" && flag.Type != "") {
		return "", nil
	}
	typeName = prefix + naming.ToPascalCase(flag.Name)
	return typeName, goChoiceEntries(flag.Choices, typeName)
}

// NewGoFlagField builds the field of a command flag in the generated Flags struct; a variadic flag's
// field is a slice, of its enum when it has one.
func NewGoFlagField(flag spec.FlagItem, methodName string) fieldEntry {
	fe := fieldEntry{
		FieldName: naming.ToPascalCase(flag.Name),
		GoType:    ToGoType(flag.Type, flag.Variadic),
	}
	if typeName, choices := GoFlagEnum(flag, methodName); typeName != "" {
		fe.TypeName = typeName
		fe.GoType = typeName
		if flag.Variadic {
			fe.GoType = "[]" + typeName
			fe.IsVariadic = true
		}
		fe.Choices = choices
	}
	return fe
}

// goFlagScope is what the shared flag-checking partial needs: a list of flags and where their resolved
// values are read from. Flags holds the framework's own flag entries; the partial only reads the fields
// the two frameworks share.
type goFlagScope struct {
	Flags        any
	Var          string // the struct the resolved values are read from: cmdFlags or globalFlags
	SpecFuncName string // the command's spec function, for the usage shown with the error
}

// GoFlagChecks is the template function that builds a goFlagScope for the goFlagValueChecks partial.
func GoFlagChecks(flags any, resolvedVar, specFuncName string) goFlagScope {
	return goFlagScope{Flags: flags, Var: resolvedVar, SpecFuncName: specFuncName}
}

// HasVariadicBounds reports whether any argument has a bounds check, whose message uses strconv.
func HasVariadicBounds(args []GoArgEntry) bool {
	for _, a := range args {
		if a.IsVariadic && (a.MinItems > 1 || a.MaxItems > 0) {
			return true
		}
	}
	return false
}

// FlagBound returns an item bound for a variadic flag and 0 for any other.
func FlagBound(flag spec.FlagItem, n int) int {
	if flag.Variadic {
		return n
	}
	return 0
}

// HasBounds reports whether a bounds check (min above 1, or any max) is generated for a flag.
func HasBounds(minItems, maxItems int) bool { return minItems > 1 || maxItems > 0 }

// AnyBounds reports whether any flag entry has a generated bounds check.
func AnyBounds[E any](flags []E, bounds func(E) (int, int)) bool {
	for _, f := range flags {
		if HasBounds(bounds(f)) {
			return true
		}
	}
	return false
}
