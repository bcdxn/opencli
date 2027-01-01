package gen

import (
	"embed"
	"fmt"
	"text/template"

	"github.com/bcdxn/opencli/spec"
)

// This file holds what the two Go generators (cobra and urfave/cli) have in common: the way a command's
// arguments and flags are turned into Go, and the template partials that bind them. What each framework
// does differently (how a flag is declared and read, how the command line is split) stays in its own
// generator.

//go:embed templates/code/gocommon
var goCommonTemplateFiles embed.FS

// parseGoCommonTemplates adds the shared template partials (see templates/code/gocommon) to a Go
// framework's command template. The framework's functions must already be registered on t, because the
// partials use them (e.g. flagGiven, which spells how that framework asks whether a flag was given).
func parseGoCommonTemplates(t *template.Template) (*template.Template, error) {
	content, err := goCommonTemplateFiles.ReadFile("templates/code/gocommon/command.tmpl")
	if err != nil {
		return nil, fmt.Errorf("reading the shared command templates: %w", err)
	}
	return t.Parse(string(content))
}

// goArgEntry describes how to bind a positional argument in a Go command. Positional arguments are
// parsed from the same text in both frameworks, so one entry serves both.
type goArgEntry struct {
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

// newGoArgEntry builds the binding of one positional argument; position is its index among the
// positional arguments and methodName prefixes the name of its generated enum type.
func newGoArgEntry(arg spec.ArgumentItem, position int, methodName string) goArgEntry {
	entry := goArgEntry{
		Name:          arg.Name,
		FieldName:     toPascalCase(arg.Name),
		Position:      position,
		IsRequired:    arg.Required,
		IsVariadic:    arg.Variadic && !arg.Passthrough,
		IsPassthrough: arg.Passthrough,
		DefaultLit:    goArgDefaultLit(arg),
		ChoiceLits:    goArgChoiceLits(arg),
	}
	if goArgIsEnum(arg) {
		entry.TypeName = methodName + toPascalCase(arg.Name)
	}
	if entry.IsVariadic {
		entry.MinItems, entry.MaxItems = arg.MinItems, arg.MaxItems
	}
	entry.ParseFn, entry.Expected = goArgParse(arg)
	return entry
}

// newGoArgField builds the field of an argument in the generated Args struct, with its enum when it is
// a string with choices.
func newGoArgField(arg spec.ArgumentItem, methodName string) cliFieldEntry {
	fe := cliFieldEntry{
		FieldName: toPascalCase(arg.Name),
		GoType:    goArgGoType(arg),
	}
	if goArgIsEnum(arg) {
		fe.TypeName = methodName + toPascalCase(arg.Name)
		fe.GoType = goArgFieldType(arg, fe.TypeName)
		fe.Choices = goChoiceEntries(arg.Choices, fe.TypeName)
	}
	return fe
}

// goFlagEnum returns the name of the generated enum type of a flag and its members, or no name when
// the flag has none: only a string flag with choices gets an enum (the choices of an integer, number or
// boolean flag are checked as values, see goFlagChoiceLits). prefix is the command's method name, or the
// binary's name for a global flag.
func goFlagEnum(flag spec.FlagItem, prefix string) (typeName string, choices []cliChoiceEntry) {
	if len(flag.Choices) == 0 || (flag.Type != "string" && flag.Type != "") {
		return "", nil
	}
	typeName = prefix + toPascalCase(flag.Name)
	return typeName, goChoiceEntries(flag.Choices, typeName)
}

// newGoFlagField builds the field of a command flag in the generated Flags struct; a variadic flag's
// field is a slice, of its enum when it has one.
func newGoFlagField(flag spec.FlagItem, methodName string) cliFieldEntry {
	fe := cliFieldEntry{
		FieldName: toPascalCase(flag.Name),
		GoType:    toGoType(flag.Type, flag.Variadic),
	}
	if typeName, choices := goFlagEnum(flag, methodName); typeName != "" {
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

// goFlagChecks is the template function that builds a goFlagScope for the goFlagValueChecks partial.
func goFlagChecks(flags any, resolvedVar, specFuncName string) goFlagScope {
	return goFlagScope{Flags: flags, Var: resolvedVar, SpecFuncName: specFuncName}
}

// hasVariadicBounds reports whether any argument has a bounds check, whose message uses strconv.
func hasVariadicBounds(args []goArgEntry) bool {
	for _, a := range args {
		if a.IsVariadic && (a.MinItems > 1 || a.MaxItems > 0) {
			return true
		}
	}
	return false
}

// flagBound returns an item bound for a variadic flag and 0 for any other.
func flagBound(flag spec.FlagItem, n int) int {
	if flag.Variadic {
		return n
	}
	return 0
}

// hasBounds reports whether a bounds check (min above 1, or any max) is generated for a flag.
func hasBounds(minItems, maxItems int) bool { return minItems > 1 || maxItems > 0 }

// anyBounds reports whether any flag entry has a generated bounds check.
func anyBounds[E any](flags []E, bounds func(E) (int, int)) bool {
	for _, f := range flags {
		if hasBounds(bounds(f)) {
			return true
		}
	}
	return false
}
