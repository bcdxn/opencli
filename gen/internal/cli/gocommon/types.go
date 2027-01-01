package gocommon

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/bcdxn/opencli/gen/internal/cli/codegen"
	"github.com/bcdxn/opencli/gen/internal/naming"
	"github.com/bcdxn/opencli/spec"
)

// ToGoType maps an OpenCLI spec type string to a Go type.
func ToGoType(t string, variadic bool) string {
	base := map[string]string{
		"string":  "string",
		"integer": "int64",
		"boolean": "bool",
		"number":  "float64",
		// count flags are bound by the framework's own counting support, which uses a plain int
		"count": "int",
	}[t]
	if base == "" {
		base = "string"
	}
	if variadic {
		return "[]" + base
	}
	return base
}

// goArgIsTyped reports whether a positional argument is delivered as a typed value (int64, float64
// or bool) that generated code parses from the command line. String arguments and passthrough
// arguments (which are always strings) are not.
func goArgIsTyped(arg spec.ArgumentItem) bool {
	return !arg.Passthrough && (arg.Type == "integer" || arg.Type == "number" || arg.Type == "boolean")
}

// goArgIsEnum reports whether a positional argument is typed as a generated enum: it has choices and
// is a string, like a flag with choices. The values of an integer, number or boolean argument stay
// typed values, checked against their choices when parsed.
func goArgIsEnum(arg spec.ArgumentItem) bool {
	return len(arg.Choices) > 0 && !arg.Passthrough && (arg.Type == "string" || arg.Type == "")
}

// goArgGoType is the Go type of a positional argument as the action receives it: its declared type
// (string, int64, float64 or bool), or a slice of it for a variadic argument. A passthrough argument
// collects everything after the `--` terminator, so it is always a string slice.
func goArgGoType(arg spec.ArgumentItem) string {
	if arg.Passthrough {
		return "[]string"
	}
	return ToGoType(arg.Type, arg.Variadic)
}

// goArgFieldType is goArgGoType, but using the generated enum type (and a slice of it for variadic
// arguments) when the argument is an enum.
func goArgFieldType(arg spec.ArgumentItem, typeName string) string {
	if typeName == "" || arg.Passthrough {
		return goArgGoType(arg)
	}
	if arg.Variadic {
		return "[]" + typeName
	}
	return typeName
}

// goArgParse describes how generated code reads a typed positional argument from its text: the
// generated parse function (see args.tmpl), and the hint appended to the error for a bad value. Both
// are empty for an argument that is not typed.
func goArgParse(arg spec.ArgumentItem) (fn, expected string) {
	if !goArgIsTyped(arg) {
		return "", ""
	}
	switch arg.Type {
	case "integer":
		return "parseIntegerArg", " (expected an integer)"
	case "number":
		return "parseNumberArg", " (expected a number)"
	default:
		return "parseBooleanArg", " (expected true or false)"
	}
}

// goArgChoiceLits returns the Go literals of the choices of a typed (integer, number or boolean)
// argument, which generated code checks the parsed value against. It is nil for any other argument.
func goArgChoiceLits(arg spec.ArgumentItem) []string {
	if !goArgIsTyped(arg) {
		return nil
	}
	var lits []string
	for _, c := range arg.Choices {
		lits = append(lits, spec.ScalarString(c.Value))
	}
	return lits
}

// GoFlagChoiceLits returns the Go literals of the choices of an integer, number or boolean flag,
// which generated code checks the resolved value against. It is nil for a flag without choices and for
// a string flag, whose choices become a generated enum.
func GoFlagChoiceLits(flag spec.FlagItem) []string {
	if flag.Type == "string" || flag.Type == "" || flag.IsCount() {
		return nil
	}
	var lits []string
	for _, c := range flag.Choices {
		lits = append(lits, spec.ScalarString(c.Value))
	}
	return lits
}

// AnyChoiceLits reports whether any of the flag entries has choices that generated code checks as
// numbers or booleans. The lits function returns an entry's literals.
func AnyChoiceLits[E any](entries []E, lits func(E) []string) bool {
	for _, e := range entries {
		if len(lits(e)) > 0 {
			return true
		}
	}
	return false
}

// goArgDefaultLit returns the Go literal for an argument's default, or "" if it has none. It has the
// argument's own type: a quoted string, or a plain decimal number or boolean (see spec.ScalarString)
// that Go assigns to an int64, float64 or bool field. A generated enum wraps it in its own type.
func goArgDefaultLit(arg spec.ArgumentItem) string {
	if !codegen.ArgDefaultApplies(arg) {
		return ""
	}
	if goArgIsTyped(arg) {
		return spec.ScalarString(arg.Default)
	}
	return strconv.Quote(spec.ScalarString(arg.Default))
}

// GoDefaultLiteral renders a default value as the Go literal generated code embeds in a
// spec.ArgumentItem (whose Default field is an `any`), e.g. `"./pet.json"`, `3` or `true`. Numbers
// use plain decimal notation (see spec.ScalarString), never an exponent such as 1e+06.
func GoDefaultLiteral(v any) string {
	if s, ok := v.(string); ok {
		return strconv.Quote(s)
	}
	return spec.ScalarString(v)
}

// PositionalArgIndexes returns, for each argument, its index among the positional arguments (those
// that are not passthrough), or -1 for passthrough arguments, which are not positional.
func PositionalArgIndexes(args []spec.ArgumentItem) []int {
	out := make([]int, len(args))
	next := 0
	for i, arg := range args {
		if arg.Passthrough {
			out[i] = -1
			continue
		}
		out[i] = next
		next++
	}
	return out
}

// GoAltKind returns, as a quoted Go string literal, the schema type of a flag's base Go type
// (string, integer, number or boolean), looking through a slice for variadic flags.
func GoAltKind(goType string) string {
	switch strings.TrimPrefix(goType, "[]") {
	case "int64":
		return `"integer"`
	case "float64":
		return `"number"`
	case "bool":
		return `"boolean"`
	}
	return `"string"`
}

// RequiredFlagHint names the alternative sources of a required flag, for the "or set ..." hint in the
// error shown when it is missing, e.g. `or set $REPRO_TOKEN or config property $.auth.token`. It is
// empty for a flag without alternative sources.
func RequiredFlagHint(sources []spec.AlternativeSource) string {
	var hints []string
	for _, src := range sources {
		switch src.Type {
		case "$ENV":
			hints = append(hints, "$"+src.Property)
		case "$FILE":
			hints = append(hints, "config property "+src.Property)
		}
	}
	if len(hints) == 0 {
		return ""
	}
	return "or set " + strings.Join(hints, " or ")
}

// FormatSpecAltSources formats alternative sources as a Go composite literal of the spec package's
// type, for the spec.FlagItem values that generated help renders.
func FormatSpecAltSources(sources []spec.AlternativeSource) string {
	parts := make([]string, len(sources))
	for i, s := range sources {
		parts[i] = fmt.Sprintf("{Type: %q, Property: %q}", s.Type, s.Property)
	}
	return "[]spec.AlternativeSource{" + strings.Join(parts, ", ") + "}"
}

// goChoiceEntries returns the enum constants of a choice list for the Go frameworks (cobra and
// urfave/cli): one per choice, named after typeName plus the choice's canonical text.
func goChoiceEntries(choices []spec.Choice, typeName string) []ChoiceEntry {
	var entries []ChoiceEntry
	for _, c := range choices {
		valStr := spec.ScalarString(c.Value)
		entries = append(entries, ChoiceEntry{
			ConstName: typeName + naming.ToPascalCase(valStr),
			Value:     valStr,
		})
	}
	return entries
}
